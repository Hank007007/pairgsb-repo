// Package multipart implements a streaming multipart/form-data reader.
package multipart

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net/url"
	"strings"
)

// Errors reported by the reader.
var (
	ErrMalformedBody      = errors.New("multipart: malformed body")
	ErrTooManyParts       = errors.New("multipart: too many parts")
	ErrPartTooLarge       = errors.New("multipart: part too large")
	ErrTotalTooLarge      = errors.New("multipart: total upload size too large")
	ErrBoundaryNeeded     = errors.New("multipart: boundary is required")
	ErrUnsupportedCharset = errors.New("multipart: unsupported filename charset")
)

const headerBlockLimit = 64 << 10

// Limits are the resolved quota values for one request.
type Limits struct {
	MaxParts    int
	MaxPartSize int64
	MaxTotal    int64
}

// Part is one framed part of a multipart body.
type Part struct {
	Name        string
	FileName    string
	ContentType string
	Header      map[string]string

	body *bodyReader
}

// Read reads the decoded body bytes of the part.
func (p *Part) Read(b []byte) (int, error) {
	return p.body.Read(b)
}

// Size reports how many bytes of the part body have been read so far.
func (p *Part) Size() int64 {
	return p.body.size
}

// IsFile reports whether the part carried a filename parameter.
func (p *Part) IsFile() bool {
	return p.body.counts
}

// Reader frames a multipart/form-data stream.
type Reader struct {
	src      *bufio.Reader
	boundary string
	marker   []byte
	scratch  []byte
	limits   Limits

	started  bool
	finished bool
	closing  bool
	pending  []byte

	parts int
	total int64
	cur   *Part
}

// NewReader returns a reader for the given multipart stream.
func NewReader(r io.Reader, boundary string) (*Reader, error) {
	if boundary == "" {
		return nil, ErrBoundaryNeeded
	}
	return &Reader{
		src:      bufio.NewReaderSize(r, 64<<10),
		boundary: boundary,
		marker:   []byte("--" + boundary),
		scratch:  make([]byte, 32<<10),
	}, nil
}

// SetLimits supplies the quota values that apply to this stream. It must be
// called before the first part is read.
func (r *Reader) SetLimits(l Limits) {
	r.limits = l
}

func (r *Reader) allowPart() bool {
	if r.limits.MaxParts <= 0 {
		return true
	}
	return r.parts < r.limits.MaxParts
}

func (r *Reader) readByte() (byte, error) {
	if len(r.pending) > 0 {
		b := r.pending[0]
		r.pending = r.pending[1:]
		return b, nil
	}
	return r.src.ReadByte()
}

func (r *Reader) readSome(p []byte) (int, error) {
	if len(r.pending) > 0 {
		n := copy(p, r.pending)
		r.pending = r.pending[n:]
		return n, nil
	}
	return r.src.Read(p)
}

func (r *Reader) readLine(max int) ([]byte, error) {
	out := make([]byte, 0, 128)
	for {
		b, err := r.readByte()
		if err != nil {
			return out, err
		}
		if b == '\n' {
			if n := len(out); n > 0 && out[n-1] == '\r' {
				out = out[:n-1]
			}
			return out, nil
		}
		if len(out) >= max {
			return nil, ErrMalformedBody
		}
		out = append(out, b)
	}
}

func (r *Reader) skipPreamble() error {
	open := string(r.marker)
	close := open + "--"
	for {
		line, err := r.readLine(headerBlockLimit)
		if err != nil {
			return ErrMalformedBody
		}
		switch string(line) {
		case open:
			r.started = true
			return nil
		case close:
			r.started = true
			r.finished = true
			return io.EOF
		}
	}
}

func (r *Reader) readHeaders() (map[string]string, error) {
	headers := make(map[string]string)
	seen := 0
	for {
		line, err := r.readLine(headerBlockLimit)
		if err != nil {
			return nil, ErrMalformedBody
		}
		if len(line) == 0 {
			return headers, nil
		}
		seen += len(line)
		if seen > headerBlockLimit {
			return nil, ErrMalformedBody
		}
		colon := bytes.IndexByte(line, ':')
		if colon <= 0 {
			return nil, ErrMalformedBody
		}
		key := strings.ToLower(strings.TrimSpace(string(line[:colon])))
		value := strings.TrimSpace(string(line[colon+1:]))
		if _, dup := headers[key]; dup {
			return nil, ErrMalformedBody
		}
		headers[key] = value
	}
}

// parseDisposition parses a Content-Disposition header value into its
// parameters. Values are returned as written; extended parameters keep
// their encoding.
func parseDisposition(raw string) (map[string]string, error) {
	params := make(map[string]string)
	semi := strings.IndexByte(raw, ';')
	var kind string
	if semi < 0 {
		kind = strings.TrimSpace(raw)
		raw = ""
	} else {
		kind = strings.TrimSpace(raw[:semi])
		raw = raw[semi+1:]
	}
	if !strings.EqualFold(kind, "form-data") {
		return nil, ErrMalformedBody
	}
	for {
		raw = strings.TrimLeft(raw, " \t;")
		if raw == "" {
			return params, nil
		}
		eq := strings.IndexByte(raw, '=')
		if eq <= 0 {
			return nil, ErrMalformedBody
		}
		key := strings.ToLower(strings.TrimSpace(raw[:eq]))
		raw = strings.TrimLeft(raw[eq+1:], " \t")
		var value string
		if strings.HasPrefix(raw, "\"") {
			var sb strings.Builder
			i := 1
			closed := false
			for i < len(raw) {
				c := raw[i]
				if c == '\\' && i+1 < len(raw) {
					sb.WriteByte(raw[i+1])
					i += 2
					continue
				}
				if c == '"' {
					i++
					closed = true
					break
				}
				sb.WriteByte(c)
				i++
			}
			if !closed {
				return nil, ErrMalformedBody
			}
			value = sb.String()
			raw = strings.TrimLeft(raw[i:], " \t")
			if strings.HasPrefix(raw, ";") {
				raw = raw[1:]
			}
		} else {
			next := strings.IndexByte(raw, ';')
			if next < 0 {
				value = strings.TrimSpace(raw)
				raw = ""
			} else {
				value = strings.TrimSpace(raw[:next])
				raw = raw[next+1:]
			}
		}
		if key == "" {
			return nil, ErrMalformedBody
		}
		if _, dup := params[key]; dup {
			return nil, ErrMalformedBody
		}
		params[key] = value
	}
}

// NextPart returns the next part in the stream.
func (r *Reader) NextPart() (*Part, error) {
	if r.finished {
		return nil, io.EOF
	}
	if !r.started {
		if err := r.skipPreamble(); err != nil {
			return nil, err
		}
		if r.finished {
			return nil, io.EOF
		}
	} else {
		if r.cur != nil {
			if _, err := io.Copy(io.Discard, r.cur); err != nil {
				return nil, err
			}
		}
		if r.closing {
			r.finished = true
			return nil, io.EOF
		}
	}

	if !r.allowPart() {
		return nil, ErrTooManyParts
	}
	r.parts++

	headers, err := r.readHeaders()
	if err != nil {
		return nil, err
	}
	disp, ok := headers["content-disposition"]
	if !ok {
		return nil, ErrMalformedBody
	}
	params, err := parseDisposition(disp)
	if err != nil {
		return nil, err
	}
	filename := params["filename"]
	if ext, ok := params["filename*"]; ok {
		decoded, err := decodeExtendedForm(ext)
		if err != nil {
			return nil, err
		}
		filename = decoded
	}
	part := &Part{
		Name:        params["name"],
		FileName:    filename,
		ContentType: headers["content-type"],
		Header:      headers,
	}
	part.body = &bodyReader{
		r:      r,
		counts: filename != "",
		limit:  r.limits.MaxPartSize,
	}
	r.cur = part
	return part, nil
}

// decodeExtendedForm decodes an RFC 2231 extended parameter value of the
// form charset'language'percent-encoded-value.
func decodeExtendedForm(raw string) (string, error) {
	first := strings.IndexByte(raw, '\'')
	if first < 0 {
		return "", ErrMalformedBody
	}
	rest := raw[first+1:]
	second := strings.IndexByte(rest, '\'')
	if second < 0 {
		return "", ErrMalformedBody
	}
	charset := raw[:first]
	value := rest[second+1:]
	if !strings.EqualFold(charset, "utf-8") && !strings.EqualFold(charset, "us-ascii") {
		return "", ErrUnsupportedCharset
	}
	decoded, err := url.PathUnescape(value)
	if err != nil {
		return "", ErrMalformedBody
	}
	return decoded, nil
}

// bodyReader decodes the framed bytes of one part.
type bodyReader struct {
	r      *Reader
	tail   []byte
	buf    []byte
	done   bool
	err    error
	size   int64
	counts bool
	limit  int64
}

func (b *bodyReader) Read(p []byte) (int, error) {
	for len(b.buf) == 0 {
		if b.err != nil {
			return 0, b.err
		}
		if b.done {
			return 0, io.EOF
		}
		if len(p) == 0 {
			return 0, nil
		}
		b.fill()
	}
	n := copy(p, b.buf)
	b.buf = b.buf[n:]
	b.size += int64(n)
	if b.limit > 0 && b.size > b.limit {
		return n, ErrPartTooLarge
	}
	if b.counts {
		b.r.total += int64(n)
		if b.r.limits.MaxTotal > 0 && b.r.total > b.r.limits.MaxTotal {
			return n, ErrTotalTooLarge
		}
	}
	return n, nil
}

func (b *bodyReader) fill() {
	n, err := b.r.readSome(b.r.scratch)
	if n > 0 {
		b.tail = append(b.tail, b.r.scratch[:n]...)
	}
	if idx := b.r.findDelimiter(b.tail); idx >= 0 {
		data := b.tail[:idx]
		after := b.tail[idx+2+len(b.r.marker):]
		b.buf = append(b.buf, data...)
		b.tail = nil
		if after[0] == '-' {
			b.r.closing = true
		}
		b.r.pending = append([]byte(nil), after[2:]...)
		b.done = true
		return
	}
	if err != nil {
		if err != io.EOF {
			b.err = err
			return
		}
		if len(b.tail) > 0 {
			b.buf = append(b.buf, b.tail...)
			b.tail = nil
		}
		b.err = ErrMalformedBody
		return
	}
	keep := len(b.r.marker) + 3
	if len(b.tail) > keep {
		cut := len(b.tail) - keep
		b.buf = append(b.buf, b.tail[:cut]...)
		b.tail = append([]byte(nil), b.tail[cut:]...)
	}
}

// findDelimiter locates the next delimiter line in buf: CRLF + "--" +
// boundary, followed by either CRLF (another part) or "--" (the closing
// delimiter). It returns the index of the CR that opens the delimiter, or
// -1 when buf contains no complete delimiter. A boundary token that is
// merely a prefix of a longer token, or that is not preceded by CRLF, is
// ordinary part data.
func (r *Reader) findDelimiter(buf []byte) int {
	from := 0
	for {
		i := bytes.Index(buf[from:], r.marker)
		if i < 0 {
			return -1
		}
		idx := from + i
		if idx < 2 || buf[idx-2] != '\r' || buf[idx-1] != '\n' {
			from = idx + 1
			continue
		}
		after := idx + len(r.marker)
		if len(buf)-after < 2 {
			return -1
		}
		if (buf[after] == '\r' && buf[after+1] == '\n') ||
			(buf[after] == '-' && buf[after+1] == '-') {
			return idx - 2
		}
		from = idx + 1
	}
}
