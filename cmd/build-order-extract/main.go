// Command build-order-extract fetches a build order page and writes it as JSON.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/juliangodesa/aoe2-trainer/internal/aoebuddy"
	"github.com/juliangodesa/aoe2-trainer/internal/buildorder"
)

func main() {
	outDir := flag.String("out", "build-orders", "directory to write the build order JSON to")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: build-order-extract [flags] <url>\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	order, err := aoebuddy.Extract(context.Background(), strings.TrimSpace(flag.Arg(0)))
	if err != nil {
		fmt.Fprintln(os.Stderr, "extract:", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "create output directory:", err)
		os.Exit(1)
	}

	path := filepath.Join(*outDir, order.ID+".json")
	if err := buildorder.WriteFile(path, order); err != nil {
		fmt.Fprintln(os.Stderr, "write build order:", err)
		os.Exit(1)
	}

	fmt.Println(path)
}
