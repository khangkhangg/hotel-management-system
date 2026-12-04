package httpx

import (
	"bytes"
	"log"
	"net/http"
	"runtime/debug"
)

// failureWriter keeps the first bytes of a 5xx body so the log shows the error code the route sent.
type failureWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (f *failureWriter) WriteHeader(s int) { f.status = s; f.ResponseWriter.WriteHeader(s) }

func (f *failureWriter) Write(b []byte) (int, error) {
	if f.status == 0 {
		f.status = http.StatusOK
	}
	if f.status >= 500 && f.body.Len() < 300 {
		f.body.Write(b)
	}
	return f.ResponseWriter.Write(b)
}

// LogFailures prints method, path, status and error of every 5xx, and answers 500 for a panic, so a live failure shows in journalctl.
func LogFailures(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fw := &failureWriter{ResponseWriter: w}
		defer func() {
			if p := recover(); p != nil {
				log.Printf("panic %s %s trace=%s: %v\n%s", r.Method, r.URL.Path, TraceID(r.Context()), p, debug.Stack())
				if fw.status == 0 {
					Error(fw, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
				}
				return
			}
			if fw.status >= 500 {
				log.Printf("%d %s %s trace=%s: %s", fw.status, r.Method, r.URL.Path, TraceID(r.Context()), fw.body.String())
			}
		}()
		next.ServeHTTP(fw, r)
	})
}

// Flush keeps live streams (notes, notifications) working through the logger.
func (f *failureWriter) Flush() {
	if fl, ok := f.ResponseWriter.(http.Flusher); ok {
		fl.Flush()
	}
}

// Unwrap lets http.ResponseController reach the real writer.
func (f *failureWriter) Unwrap() http.ResponseWriter { return f.ResponseWriter }
