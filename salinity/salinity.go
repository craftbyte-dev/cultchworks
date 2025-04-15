// Package salinity works practical salinity out of the conductivity a probe reads, by the
// Practical Salinity Scale of 1978 (PSS-78). A probe reads how well the water carries a
// current, which rises with salt and with warmth; the scale takes the temperature and
// pressure out and gives salinity as the ratio to a standard seawater at 15 C.
package salinity

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Standard is the conductivity of seawater of salinity 35 at 15 C and the surface, mS/cm.
const Standard = 42.914

var (
	a  = [6]float64{0.0080, -0.1692, 25.3851, 14.0941, -7.0261, 2.7081}
	b  = [6]float64{0.0005, -0.0056, -0.0066, -0.0375, 0.0636, -0.0144}
	k  = 0.0162
	c  = [5]float64{0.6766097, 2.00564e-2, 1.104259e-4, -6.9698e-7, 1.0031e-9}
	d  = [4]float64{3.426e-2, 4.464e-4, 4.215e-1, -3.107e-3}
	e  = [3]float64{2.070e-5, -6.370e-10, 3.989e-15}
	t8 = 1.00024 // ITS-90 temperatures to the IPTS-68 the scale was fitted in
)

// The range the scale holds over.
const (
	Lowest, Highest  = 2.0, 42.0
	Coldest, Warmest = -2.0, 35.0
)

// FromRatio is the salinity at a conductivity ratio to Standard, a temperature in degrees C
// (ITS-90) and a pressure in decibars above the air's.
func FromRatio(r, temp, dbar float64) float64 {
	t := temp * t8
	rt := c[0] + t*(c[1]+t*(c[2]+t*(c[3]+t*c[4])))
	rp := 1 + dbar*(e[0]+dbar*(e[1]+dbar*e[2]))/(1+d[0]*t+d[1]*t*t+(d[2]+d[3]*t)*r)
	q := math.Sqrt(r / (rp * rt))
	sa, sb := 0.0, 0.0
	for i := 5; i >= 0; i-- {
		sa = sa*q + a[i]
		sb = sb*q + b[i]
	}
	return sa + (t-15)/(1+k*(t-15))*sb
}

// From is the salinity at a conductivity in mS/cm.
func From(ms, temp, dbar float64) float64 { return FromRatio(ms/Standard, temp, dbar) }

// Conductivity is the conductivity in mS/cm a probe reads in water of a salinity: the
// scale run backwards, by bisection, since salinity rises with conductivity.
func Conductivity(s, temp, dbar float64) float64 {
	lo, hi := 0.0, 3.0
	for range 100 {
		mid := (lo + hi) / 2
		if FromRatio(mid, temp, dbar) < s {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2 * Standard
}

// Check says why a reading lies outside the range the scale holds over, or nil.
func Check(s, temp float64) error {
	switch {
	case !(temp >= Coldest && temp <= Warmest):
		return fmt.Errorf("the scale holds from %g C to %g C, not %.1f C", Coldest, Warmest, temp)
	case !(s >= Lowest && s <= Highest):
		return fmt.Errorf("the scale holds from salinity %g to %g, not %.2f", Lowest, Highest, s)
	}
	return nil
}

// ParseConductivity reads a conductivity such as 45.2, 45.2mS/cm, 45200uS/cm or 4.52S/m,
// in mS/cm; a bare number is mS/cm.
func ParseConductivity(text string) (float64, error) {
	t := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(text), " ", ""))
	t = strings.ReplaceAll(t, "µ", "u")
	scale := 1.0
	for _, u := range []struct {
		suffix string
		scale  float64
	}{{"ms/cm", 1}, {"us/cm", 0.001}, {"ms/m", 0.01}, {"s/m", 10}} {
		if strings.HasSuffix(t, u.suffix) {
			t, scale = strings.TrimSuffix(t, u.suffix), u.scale
			break
		}
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%q is not a conductivity like 45.2mS/cm", text)
	}
	if !(v > 0) {
		return 0, errors.New("a conductivity must be above zero")
	}
	return v * scale, nil
}
