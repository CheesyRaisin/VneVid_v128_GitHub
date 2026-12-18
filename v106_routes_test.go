package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestV128EmbeddedRoutes(t *testing.T) {
	h := server()
	for _, part := range []string{"index.html", "runtime.v128.js", "runtime.v128.css"} {
		url := "/" + part
		if part == "index.html" {
			url = "/"
		}
		req := httptest.NewRequest("GET", url, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("%s: %d", url, w.Code)
		}
		raw, e := os.ReadFile("web/" + part)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(raw, w.Body.Bytes()) {
			t.Fatalf("%s embedded resource differs", part)
		}
		if part == "index.html" && !strings.Contains(string(raw), "runtime.v128.js") {
			t.Fatal("wrong manifest")
		}
	}
}
