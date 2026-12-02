package unpack

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"testing"
)

func TestStrRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, _ = gz.Write([]byte("hello hell"))
	_ = gz.Close()

	got, err := Str(base64.StdEncoding.EncodeToString(buf.Bytes()))
	if err != nil || got != "hello hell" {
		t.Fatalf("Str() = %q, %v", got, err)
	}
	if _, err = Str(""); err == nil {
		t.Fatal("empty input must fail")
	}
	if _, err = Str("not base64!"); err == nil {
		t.Fatal("bad base64 must fail")
	}
}
