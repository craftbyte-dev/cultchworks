# cultchworks

Tools for a shellfish farm: oysters, mussels and clams from the hatchery tank to the
harvest, the water they grow in, the food safety rules a harvest has to pass, and a record
of every lot on the farm.

It is one command line program in Go, built on the standard library alone. Quantities are
read with their units, so a missing or wrong unit is caught at the door, and every result
can be written in metric or US units.

## Building

```
go build ./cmd/cultchworks
go test ./...
```

## What it does

| section | commands |
|---|---|
| the stock | `species`, `grow`, `grade`, `stock`, `spawning` |
| hatchery | `feed`, `spat` |
| the gear | `longline`, `mooring`, `crew` |
| the water | `water`, `compare`, `tide`, `windows`, `salinity`, `oxygen` |
| food safety | `classify`, `closure`, `toxins`, `bloom`, `sampling`, `monitoring`, `relay` |
| after harvest | `depurate`, `cycle`, `keep`, `chain` |
| the farm record | `new`, `info`, `lint`, `record`, `trace`, `inventory`, `plan`, `cost`, `report`, `schema` |
| help | `explain`, `convert`, `completion` |

`cultchworks help <command>` shows a command's options and an example, and
`cultchworks explain` gives the limits and rules each check is made against.

## A few examples

The files these read are in `examples/`.

Classing the harvesting areas from three years of E. coli results:

```
$ cultchworks classify examples/ecoli-results.csv --on 2025-02-28
  area     class  results  under 230  under 4600  worst
  Bay 3    A      36       94%        100%        400 on 2024-02-11
  Creek    B      36       36%        100%        2570 on 2023-01-07
  Outfall  C      36       8%         83%         44000 on 2022-06-09

Classed on the 3 years of results to 2025-02-28; E. coli in MPN a 100 g.
Check: Outfall is class C: relaid for two months in class A or B water.
```

Whether a depuration tank will purify a load, and when it comes out:

```
$ cultchworks depurate --species pacific --load 600kg --tank 2400L --trays 12m2 --flow 45l/min --temp 11C --salinity 31 --start "2025-04-07 08:00"
  check               have          need                   ok
  water temperature   11.0 C        8.0 C to 20.0 C        yes
  salinity            31.0          at least 20.5          yes
  load on the trays   50.0 kg/m2    at most 50.0 kg/m2     yes
  water to shellfish  4.0 l/kg      at least 3.0 l/kg      yes
  UV turnover         1.12 an hour  at least 1.00 an hour  yes
  cycle               42 h          at least 42 h          yes

600 kg of Pacific oyster in a tank that takes at most 600 kg of them.
In at 2025-04-07 08:00, out at 2025-04-09 02:00.
```

The daylight hours the trestles are out of the water:

```
$ cultchworks windows examples/bay3-tide.json --from 2025-03-01 --days 3 --below 1.4m --least 2h
  day         from   to     hours  lowest
  Sat 01 Mar  09:08  12:00  2.9    0.84 m
  Sun 02 Mar  09:53  12:38  2.8    0.90 m
  Mon 03 Mar  10:44  13:09  2.4    1.04 m

8.0 h of work with the water under 1.40 m at Bay 3 trestles, 06:00 to 18:00.
```

How long a harvest keeps out of the water:

```
$ cultchworks keep --species pacific --temp 5C --harvested "2025-03-10 06:00"
  kept at  days out of water
  2 C      14.4
  4 C      12.0
  6 C      10.0
  8 C      8.3
  10 C     6.9
  12 C     5.8

Pacific oyster keeps 10 days 22.8 h out of the water at 5.0 C.
Out of the water 2025-03-10 06:00: use by 2025-03-21 04:47.
```

When a year's water ripens the oysters and lets them spawn, which thins the meat:

```
$ cultchworks spawning examples/bay3-temps.csv --species pacific
  month    mean    degree days  by its end  spawning days
  2024-01  8.2 C   0            0           0
  2024-02  8.3 C   0            0           0
  2024-03  9.7 C   1            1           0
  2024-04  12.2 C  50           51          0
  2024-05  15.1 C  141          192         0
  2024-06  17.6 C  212          404         0
  2024-07  19.0 C  262          666         8
  2024-08  18.9 C  261          927         31
  2024-09  17.5 C  209          1136        7
  2024-10  14.8 C  113          1249        0
  2024-11  12.1 C  48           1297        0
  2024-12  9.6 C   0            1297        0

Pacific oyster ripens after 600 degree days above 10.5 C and spawns in 18 C or warmer, 3 days in a row.
Ripe on 2024-07-24.
Spawning water 2024-07-24 to 2024-09-07 (46 days).
5 days with no reading count no degree days and break a spell.
```

## Food safety and monitoring

`classify`, `closure`, `toxins` and `bloom` read the results the food authorities act
on; `classify --since` classes each area at every month's end and finds each time a class
fell. `sampling` plans the E. coli, biotoxin and algae samples each area needs on working
days with a low tide, and `monitoring` checks the samples taken against that plan, so a
week an area went without is found before an inspector finds it.

## Charts

`tide`, `grow` and `water` take `--svg FILE` and draw what they give as a chart, in the
units asked for: the tide curve with its high and low waters, a lot's shell length with
the day it reaches size, and a year of daily sea temperatures against the temperatures a
species grows and spawns at.

## The farm record

A farm is kept in one JSON file: its areas, with their class and trestles, and its lots,
each with the events since it went down: grading, moves, losses and harvests.
`cultchworks new` starts one, `cultchworks record` adds to it and refuses a change that
would leave it inconsistent, and `cultchworks schema` writes a JSON Schema for editors.

```
$ cultchworks info examples/saltings.json --on 2025-01-31
  lot     species  area        placed      alive   size   survival  harvested
  B23-05  pacific  Bay 3       2023-05-02  1300    78 mm  77%       68000, 5.38 t
  C23-06  pacific  Creek       2023-06-08  10000   76 mm  73%       34000, 2.48 t
  B24-04  pacific  Bay 3       2024-04-10  96300   55 mm  80%       none
  B24-07  pacific  Bay 3       2024-07-15  122900  26 mm  82%       none
  O24-05  pacific  Creek       2024-05-06  35600   40 mm  89%       none
  N23-09  native   Bay 3       2023-09-04  9600    66 mm  78%       6000, 0.28 t
  M24-03  mussel   Longline 1  2024-03-18  127600  46 mm  73%       90000, 0.74 t
  K24-06  manila   Creek       2024-06-03  64000   18 mm  80%       none

Saltings Oysters on 2025-01-31.
Bay 3, class A: 230100 alive in 4 lots, 1181 of its 1260 bags.
Creek, class B: 109600 alive in 3 lots, 193 of its 480 bags.
Outfall, class C: 0 alive in 0 lots, 0 of its 200 bags.
Longline 1, class A: 127600 alive in 1 lot.
```

`lint` checks a record, `trace` writes a movement document for a harvest or every
harvest from an area for a recall, `inventory` and `plan` count the stock and look a
year ahead, `cost` prices each lot to date against a farm's own prices, and `report`
writes all of it as one Markdown page, with what each lot has cost when given `--prices`
and the year's sampling against the plan when given the results.

## The example files

| file | what it holds | read by |
|---|---|---|
| `examples/saltings.json` | a farm record: four areas and eight lots | `info`, `lint`, `record`, `trace`, `inventory`, `plan`, `report` |
| `examples/bay3-temps.csv` | 2024's sea temperatures every three hours | `water`, `grow`, `spawning`, `compare`, `plan`, `report` |
| `examples/creek-temps.csv` | the creek's temperatures every two hours in 2024, in Fahrenheit | `water`, `compare` |
| `examples/bay3-tide.json` | a tide site's harmonic constituents | `tide`, `windows`, `crew` |
| `examples/b24-07-grading.csv` | a grading sheet for one batch | `grade` |
| `examples/ecoli-results.csv` | three areas' E. coli results since July 2021 | `classify`, `monitoring`, `report` |
| `examples/creek-rain.csv` | two months of hourly rain for a closure rule | `closure`, `trace` |
| `examples/toxin-results.csv` | biotoxin results by area | `toxins`, `bloom`, `trace`, `monitoring`, `report` |
| `examples/phyto-counts.csv` | harmful algae counts by area | `bloom`, `monitoring`, `report` |
| `examples/tank-log.csv` | a depuration tank's temperature and salinity | `cycle` |
| `examples/tank-probe.csv` | the same tank's probe, in conductivity | `salinity` |
| `examples/consignment.csv` | a temperature logger that rode with a harvest | `chain` |
| `examples/costs.json` | a farm's prices: seed, bags, lease, labour, grading and purifying | `cost`, `report` |

## Output and exit codes

Every command writes a table with notes under it. `--format` writes it as text, csv,
markdown or json, and `--units us` writes feet, pounds, gallons and Fahrenheit. A command
with nothing to convert, such as `classify` or `cost`, does not take `--units`.

A command exits 0 when everything is in order and 3 when it has a finding, a note
starting `Check:`. It exits 2 when the command line cannot be used, and 1 when a file
cannot be read or written.

## Shell completion

```
cultchworks completion bash > /etc/bash_completion.d/cultchworks
cultchworks completion zsh > "${fpath[1]}/_cultchworks"
cultchworks completion fish > ~/.config/fish/completions/cultchworks.fish
```
