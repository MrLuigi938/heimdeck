// Package extras holds what ships with Heimdeck besides the server: the
// Chrome extension that opens Heimdeck as the new tab (chrome-newtab).
package extras

import (
	"archive/zip"
	"embed"
	"io"
	"io/fs"
)

// all: keeps _locales (names starting with _ are left out otherwise).
//
//go:embed all:chrome-newtab
var files embed.FS

// ChromeZip writes the Chrome extension as a zip, its files at the top, so
// it can be unpacked and loaded with "Load unpacked".
func ChromeZip(w io.Writer) error {
	z := zip.NewWriter(w)
	root, err := fs.Sub(files, "chrome-newtab")
	if err != nil {
		return err
	}
	if err := z.AddFS(root); err != nil {
		return err
	}
	return z.Close()
}
