package server

import (
	"bytes"
	"net/http"

	"github.com/heimdeck/heimdeck/extras"
)

// handleChromeExtension hands out the Chrome extension that opens Heimdeck as
// the new tab (extras/chrome-newtab), as a zip to unpack and load.
func handleChromeExtension(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer
	if err := extras.ChromeZip(&buf); err != nil {
		writeErr(w, 500, err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="heimdeck-chrome.zip"`)
	w.Write(buf.Bytes())
}
