// Package credits embeds the local brand icons shown in Settings -> Credits.
package credits

import "embed"

// Only include the marks used by the desktop credits. Web-only marks stay out.
//
//go:embed awesome-mygo.png dataofjapan.png deezer.png fan-pages.png gsi.png jelly.png kubai.png mygo.png sony-mark.png
//go:embed github.svg go.svg x.svg zutomayo.jpg
var files embed.FS

// File returns the raw bytes of an embedded credit icon by filename.
func File(name string) []byte {
	b, _ := files.ReadFile(name)
	return b
}
