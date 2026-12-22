// Package unpack decodes the embedded base64 + gzip strings (markov source text, banner).
package unpack

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"errors"
	"io"
)

// Str decodes a base64 string, then gunzips the result.
func Str(encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	if len(raw) == 0 {
		return "", errors.New("empty base64 decoding result")
	}
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	defer gz.Close()
	out, err := io.ReadAll(gz) // #nosec G110 -- input is a constant embedded in the binary, never user data
	if err != nil {
		return "", err
	}
	return string(out), nil
}
