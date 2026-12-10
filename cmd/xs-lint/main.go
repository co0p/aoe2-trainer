// Command xs-lint validates Age of Empires II XS scripts.
//
// XS (External Subroutines) is a custom programming language used in AoE2DE.
// This tool lexes and parses XS scripts, checking for syntax errors that the
// game's XS parser would reject.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/co0p/aoe2-trainer/internal/adapters/xslint"
)

func main() {
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: xs-lint <file.xs>")
		os.Exit(2)
	}
	if err := run(flag.Arg(0)); err != nil {
		fmt.Fprintln(os.Stderr, "xs-lint:", err)
		os.Exit(1)
	}
}

func run(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	errors := xslint.Check(string(data), path)
	if len(errors) == 0 {
		fmt.Println("ok")
		return nil
	}

	for _, e := range errors {
		fmt.Println(e)
	}
	return fmt.Errorf("%d error(s)", len(errors))
}
