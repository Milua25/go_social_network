package middlewares

import (
	"compress/gzip"
	"net/http"
	"strings"
)

func CompressionMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// check for Accept-Encoding header to see if the client supports compression
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		// create a gzip write
		gzipWriter := gzip.NewWriter(w)
		defer gzipWriter.Close()

		// set the appropriate response headers
		w.Header().Set("Content-Encoding", "gzip")

		// wrap the response writer with the gzip writer
		wrappedGzipWriter := &gzipResponseWriter{
			ResponseWriter: w,
			gzipWriter:     gzipWriter,
		}

		next.ServeHTTP(wrappedGzipWriter, r)
	})
}

type gzipResponseWriter struct {
	http.ResponseWriter
	gzipWriter *gzip.Writer
}

func (w *gzipResponseWriter) Write(b []byte) (int, error) {
	return w.gzipWriter.Write(b) // write the compressed data to the gzip writer
}
