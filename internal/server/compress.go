package server

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"sync"
)

// The built page is about a megabyte of script and styles and the dashboard a
// long list of texts; compressed it is a third of that, which one notices over
// a VPN, on the phone and on weak Wi-Fi.

func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, q, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(name, "gzip") {
			return strings.ReplaceAll(q, " ", "") != "q=0"
		}
	}
	return false
}

// gzipAssets keeps the compressed files of the page (they never change while
// Heimdeck runs), made when first asked for.
type gzipAssets struct {
	files fs.FS
	done  sync.Map // name → []byte, nil = not worth it
}

// serve answers with the compressed file and reports whether it did.
func (g *gzipAssets) serve(w http.ResponseWriter, r *http.Request, name string) bool {
	switch path.Ext(name) {
	case ".js", ".css", ".svg", ".html", ".webmanifest", ".mjs":
	default:
		return false
	}
	w.Header().Add("Vary", "Accept-Encoding")
	if !acceptsGzip(r) || r.Header.Get("Range") != "" {
		return false
	}
	v, ok := g.done.Load(name)
	if !ok {
		raw, err := fs.ReadFile(g.files, name)
		if err != nil {
			return false
		}
		var small []byte
		var buf bytes.Buffer
		zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		zw.Write(raw)
		if zw.Close() == nil && buf.Len() < len(raw)*9/10 {
			small = buf.Bytes()
		}
		v, _ = g.done.LoadOrStore(name, small)
	}
	data := v.([]byte)
	if data == nil {
		return false
	}
	ct := mime.TypeByExtension(path.Ext(name))
	switch path.Ext(name) {
	case ".js", ".mjs":
		ct = "text/javascript; charset=utf-8" // Windows' registry may say otherwise
	case ".webmanifest":
		ct = "application/manifest+json"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Encoding", "gzip")
	if r.Method != http.MethodHead {
		w.Write(data)
	}
	return true
}

var gzipWriters = sync.Pool{New: func() any {
	zw, _ := gzip.NewWriterLevel(nil, gzip.BestSpeed)
	return zw
}}

// compressJSON compresses the longer JSON answers of the API. Everything else
// – camera pictures and streams, the AI's streamed answers – passes untouched.
func compressJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path, "/api/") || !acceptsGzip(r) {
			next.ServeHTTP(w, r)
			return
		}
		jw := &jsonWriter{ResponseWriter: w}
		defer jw.close()
		next.ServeHTTP(jw, r)
	})
}

// jsonWriter decides with the first bytes: writeJSON hands over the whole
// answer at once, so their number says whether compressing is worth it.
type jsonWriter struct {
	http.ResponseWriter
	status int
	begun  bool
	zw     *gzip.Writer
}

func (j *jsonWriter) Unwrap() http.ResponseWriter { return j.ResponseWriter }

func (j *jsonWriter) isJSON() bool {
	h := j.Header()
	return strings.HasPrefix(h.Get("Content-Type"), "application/json") && h.Get("Content-Encoding") == ""
}

func (j *jsonWriter) WriteHeader(status int) {
	if j.begun || j.status != 0 {
		return
	}
	if !j.isJSON() || status < 200 || status == http.StatusNoContent || status == http.StatusNotModified {
		j.begun = true
		j.ResponseWriter.WriteHeader(status)
		return
	}
	j.status = status // sent with the first bytes
}

func (j *jsonWriter) Write(p []byte) (int, error) {
	if !j.begun {
		j.begun = true
		if j.isJSON() {
			j.Header().Add("Vary", "Accept-Encoding")
			if len(p) >= 1400 {
				j.Header().Set("Content-Encoding", "gzip")
				j.Header().Del("Content-Length")
				j.zw = gzipWriters.Get().(*gzip.Writer)
				j.zw.Reset(j.ResponseWriter)
			}
		}
		if j.status != 0 {
			j.ResponseWriter.WriteHeader(j.status)
		}
	}
	if j.zw != nil {
		return j.zw.Write(p)
	}
	return j.ResponseWriter.Write(p)
}

func (j *jsonWriter) close() {
	if !j.begun && j.status != 0 {
		j.ResponseWriter.WriteHeader(j.status)
	}
	if j.zw != nil {
		j.zw.Close()
		j.zw.Reset(nil)
		gzipWriters.Put(j.zw)
	}
}
