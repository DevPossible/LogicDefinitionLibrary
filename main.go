// Command ldl checks and translates local single-operation LDL drafts.
package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/DevPossible/LogicDefinitionLibrary/src/cli"
)

//go:embed skills/ldl-publish skills/ldl-extract skills/ldl-consume
var skills embed.FS

var version = "dev"

func main() {
	if err := cli.Run(os.Args[1:], os.Stdout, skills, version); err != nil {
		fmt.Fprintln(os.Stderr, "ldl:", err)
		os.Exit(1)
	}
}
