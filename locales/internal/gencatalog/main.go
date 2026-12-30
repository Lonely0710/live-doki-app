// Command gencatalog merges locales/catalog/*.yaml into locales/<tag>.json
// for MyGo's i18n catalog generator.
package main

import (
	"fmt"
	"os"

	"livedoki/locales/internal/catalogsrc"
)

func main() {
	cat, err := catalogsrc.Load("catalog")
	if err != nil {
		fmt.Fprintf(os.Stderr, "gencatalog: %v\n", err)
		os.Exit(1)
	}
	files, err := cat.RenderJSON()
	if err != nil {
		fmt.Fprintf(os.Stderr, "gencatalog: %v\n", err)
		os.Exit(1)
	}
	for _, loc := range cat.Meta.Locales {
		target := loc + ".json"
		if err := os.WriteFile(target, files[loc], 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "gencatalog: write %s: %v\n", target, err)
			os.Exit(1)
		}
	}
}
