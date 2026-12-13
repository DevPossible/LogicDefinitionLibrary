// Command ldl checks and translates local single-operation LDL drafts.
package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/DevPossible/LogicDefinitionLibrary/src/cli"
)

//go:embed README.md docs skills/ldl-extract src/ldl.ps1 scripts/reviews.skill.in
var examples embed.FS

var version = "dev"

func main() {
	if err := cli.Run(os.Args[1:], os.Stdout, examples, version); err != nil {
		fmt.Fprintln(os.Stderr, "ldl:", err)
		os.Exit(1)
	}
}
