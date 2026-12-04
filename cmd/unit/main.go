// Command unit は単位変換を行う。
package main

import (
	"os"

	"github.com/mame7743/unit/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
