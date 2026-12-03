package multipart

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

const testBoundary = "aZ09"

func buildBody(boundary string, parts ...string) string {
	var sb strings.Builder
	for _, p := range parts {
		sb.WriteString("--" + boundary + "\r\n")
		sb.WriteString(p)
	}
	sb.WriteString("--" + boundary + "--\r\n")
	return sb.String()
}

func readAll(t *testing.T, r *Reader) (map[string]string, error) {
	t.Helper()
	got := make(map[string]string)
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			return got, nil
		}
		if err != nil {
			return got, err
		}
		data, err := io.ReadAll(p)
		if err != nil {
			return got, err
		}
		got[p.FileName] = string(data)
	}
}

func TestReaderSinglePart(t *testing.T) {
	body := buildBody(testBoundary,
		"Content-Disposition: form-data; name=\"file\"; filename=\"a.txt\"\r\n"+
			"Content-Type: text/plain\r\n\r\n"+
			"hello world\r\n")
	r, err := NewReader(strings.NewReader(body), testBoundary)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readAll(t, r)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got["a.txt"] != "hello world" {
		t.Fatalf("body = %q", got["a.txt"])
	}
}

func TestReaderMultipleParts(t *testing.T) {
	body := buildBody(testBoundary,
		"Content-Disposition: form-data; name=\"file\"; filename=\"a.txt\"\r\n\r\n"+"alpha\r\n",
		"Content-Disposition: form-data; name=\"file\"; filename=\"b.txt\"\r\n\r\n"+"beta\r\n")
	r, err := NewReader(strings.NewReader(body), testBoundary)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readAll(t, r)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got["a.txt"] != "alpha" || got["b.txt"] != "beta" {
		t.Fatalf("parts = %#v", got)
	}
}

func TestReaderFormField(t *testing.T) {
	body := buildBody(testBoundary,
		"Content-Disposition: form-data; name=\"note\"\r\n\r\n"+"hi\r\n")
	r, err := NewReader(strings.NewReader(body), testBoundary)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, p.Name)
		if _, err := io.ReadAll(p); err != nil {
			t.Fatal(err)
		}
	}
	if len(names) != 1 || names[0] != "note" {
		t.Fatalf("names = %v", names)
	}
}

func TestReaderBinaryBody(t *testing.T) {
	payload := "\x00\x01\x02\x03binary\xff\xfe"
	body := buildBody(testBoundary,
		"Content-Disposition: form-data; name=\"file\"; filename=\"bin.dat\"\r\n\r\n"+payload+"\r\n")
	r, err := NewReader(strings.NewReader(body), testBoundary)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readAll(t, r)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got["bin.dat"] != payload {
		t.Fatalf("body = %q", got["bin.dat"])
	}
}

func TestReaderQuotedFilenameEscape(t *testing.T) {
	body := buildBody(testBoundary,
		"Content-Disposition: form-data; name=\"file\"; filename=\"a \\\"quoted\\\" name.txt\"\r\n\r\n"+"x\r\n")
	r, err := NewReader(strings.NewReader(body), testBoundary)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readAll(t, r)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if _, ok := got[`a "quoted" name.txt`]; !ok {
		t.Fatalf("parts = %#v", got)
	}
}

func TestReaderLargePartStreams(t *testing.T) {
	payload := bytes.Repeat([]byte("0123456789abcdef"), 1<<16)
	body := buildBody(testBoundary,
		"Content-Disposition: form-data; name=\"file\"; filename=\"big.bin\"\r\n\r\n"+
			string(payload)+"\r\n")
	r, err := NewReader(strings.NewReader(body), testBoundary)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readAll(t, r)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(got["big.bin"]) != len(payload) {
		t.Fatalf("size = %d, want %d", len(got["big.bin"]), len(payload))
	}
}
