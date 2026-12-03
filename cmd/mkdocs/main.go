// Command mkdocs regenerates the rp9ux manual in docs/ from the tutorial app.
//
//	go run ./cmd/mkdocs          # write docs/
//	go run ./cmd/mkdocs -check   # fail if docs/ is stale
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/akhenakh/rp9ux/internal/mkdocs"
)

func main() {
	out := flag.String("out", "docs", "output directory")
	check := flag.Bool("check", false, "verify the manual is up to date")
	flag.Parse()

	if *check {
		stale, err := mkdocs.Check(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, "mkdocs:", err)
			os.Exit(1)
		}
		if len(stale) > 0 {
			fmt.Fprintln(os.Stderr, "docs are stale, run `task docs`:")
			for _, f := range stale {
				fmt.Fprintln(os.Stderr, "  ", filepath.Join(*out, f))
			}
			os.Exit(1)
		}
		fmt.Println("docs are up to date")
		return
	}

	if err := mkdocs.Generate(*out); err != nil {
		fmt.Fprintln(os.Stderr, "mkdocs:", err)
		os.Exit(1)
	}
	fmt.Println("wrote the manual to", *out)
}
