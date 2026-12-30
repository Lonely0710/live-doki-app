//go:build ignore

// Export the site's small monochrome symbols from the same Kubai package as the app.
// Run from the project root with go run scripts/render-badge-icons.go.
package main

import (
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"
)

func main() {
	const dir = "docs/badges"
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatal(err)
	}
	symbols := map[string]*line.Icon{
		"tag": line.Tag(), "license": line.Scale(), "commit": line.GitCommit(),
		"language": line.ChartPie(), "robots": line.Bot(), "pr": line.GitPullRequest(),
	}
	for name, icon := range symbols {
		svg := icon.SVG(line.Options{Size: 24, Color: ui.Hex("#FFFFFF"), StrokeWidth: 2.25}, false)
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, svg.Image(56, 56, color.White)); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}
}
