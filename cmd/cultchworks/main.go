// Command cultchworks runs the shellfish farm tools; see cultchworks help.
package main

import (
	"os"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
