package main

import (
	"net/http"
	"os"
	"testing"
)

func TestV107QAServer(t *testing.T) {
	p := os.Getenv("QA_SERVER_PORT")
	if p == "" {
		t.Skip("QA_SERVER_PORT not set")
	}
	t.Fatal(http.ListenAndServe("127.0.0.1:"+p, server()))
}
