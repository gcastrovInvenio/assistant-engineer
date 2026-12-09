// Command assistantengineer is the helper program of the assistantengineer
// plugin. It is compiled on the user's computer from this source.
package main

import (
	"os"

	"assistantengineer/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
