package common

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read error") }
func (errReader) Close() error             { return nil }

func TestCaptureResponseBody(t *testing.T) {
	var raw string
	resp := &http.Response{Body: io.NopCloser(strings.NewReader("provider body"))}
	got, err := CaptureResponseBody(resp, &raw)
	if err != nil || got != resp || raw != "provider body" {
		t.Fatalf("CaptureResponseBody() = %#v, %v raw=%q", got, err, raw)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "provider body" {
		t.Fatalf("body was not restored: %q", body)
	}
	if got, err := CaptureResponseBody(nil, &raw); got != nil || err != nil {
		t.Fatalf("nil response = %#v, %v", got, err)
	}
	if _, err := CaptureResponseBody(&http.Response{Body: errReader{}}, &raw); err == nil {
		t.Fatal("expected read error")
	}
}
