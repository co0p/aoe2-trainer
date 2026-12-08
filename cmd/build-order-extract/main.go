// Command build-order-extract fetches a build order page and writes it as JSON.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/co0p/aoe2-trainer/internal/extractor"
	"github.com/co0p/aoe2-trainer/internal/jsonfile"
	"github.com/co0p/aoe2-trainer/internal/pagefetch"
	"github.com/co0p/aoe2-trainer/internal/parser"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: build-order-extract <url>")
		os.Exit(2)
	}

	extract := extractor.New(pagefetch.NewClient(), parser.New(), jsonfile.NewWriter("."))

	path, err := extract.Extract(context.Background(), strings.TrimSpace(os.Args[1]))
	if err != nil {
		fmt.Fprintln(os.Stderr, "extract:", err)
		os.Exit(1)
	}

	fmt.Println(path)
}
