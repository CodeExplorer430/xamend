// Command xamend is a read-only diagnostic prototype for XAMPP.
package main

import (
	"os"

	"github.com/CodeExplorer430/xamend/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
