// Package mmsenc decodes MMS encapsulation PDUs (OMA-TS-MMS_ENC) far enough to
// render a retrieved message: the From/Subject/Date headers and the WSP
// multipart body parts.
package mmsenc

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/ianaindex"
)

// Message types (X-Mms-Message-Type values).
const (
	MessageTypeNotificationInd = 0x82
	MessageTypeRetrieveConf    = 0x84
)

// Well-known MMS header field codes (short-integer value without the 0x80 bit).
const (
	headerContentType     = 0x04
	headerDate            = 0x05
	headerFrom            = 0x09
	headerMessageType     = 0x0C
	headerSubject         = 0x16
	headerContentLocation = 0x03
)

// Well-known WSP part header codes.
const (
	partHeaderContentLocation = 0x0E
	partHeaderContentID       = 0x40
)

// Well-known content-type parameter codes.
const (
	paramCharset  = 0x01
	paramNameV11  = 0x05
	paramFilename = 0x06
	paramNameV14  = 0x17
	paramFileV14  = 0x18
)

const maxParts = 64

var errTruncated = errors.New("mmsenc: truncated pdu")

// Part is one body part of a multipart MMS.
type Part struct {
	ContentType string
	Charset     int
	Name        string
	ContentID   string
	Location    string
	Data        []byte
}

// IsText reports whether the part carries displayable text.
func (p Part) IsText() bool {
	return p.ContentType == "text/plain"
}

// IsImage reports whether the part is an image.
func (p Part) IsImage() bool {
	return strings.HasPrefix(p.ContentType, "image/")
}

// Text decodes a text part using its charset (UTF-8 when unknown).
func (p Part) Text() string {
	return decodeCharset(p.Data, p.Charset)
}

// Message is a decoded MMS PDU.
type Message struct {
	MessageType     int
	From            string
	Subject         string
	Date            time.Time
	ContentType     string
	ContentLocation string
	Parts           []Part
}

// Decode parses an MMS PDU. Body parts are decoded only for multipart
// content types; single-part bodies become one part.
func Decode(pdu []byte) (*Message, error) {
	r := &reader{b: pdu}
	msg := &Message{}
	for r.more() {
		b := r.peek()
		if b < 0x80 {
			// Application header: token-text name followed by a text value.
			if _, err := r.text(); err != nil {
				return nil, err
			}
			if _, err := r.text(); err != nil {
				return nil, err
			}
			continue
		}
		r.pos++
		code := int(b & 0x7F)
		switch code {
		case headerMessageType:
			v, err := r.byte()
			if err != nil {
				return nil, err
			}
			msg.MessageType = int(v)
		case headerFrom:
			from, err := r.fromValue()
			if err != nil {
				return nil, err
			}
			msg.From = from
		case headerSubject:
			s, err := r.encodedString()
			if err != nil {
				return nil, err
			}
			msg.Subject = s
		case headerDate:
			v, err := r.longInteger()
			if err != nil {
				return nil, err
			}
			msg.Date = time.Unix(int64(v), 0).UTC()
		case headerContentLocation:
			s, err := r.text()
			if err != nil {
				return nil, err
			}
			msg.ContentLocation = s
		case headerContentType:
			ct, err := r.contentType()
			if err != nil {
				return nil, err
			}
			msg.ContentType = ct.mediaType
			// Content-Type is the last header; the body follows.
			body := r.b[r.pos:]
			if strings.HasPrefix(ct.mediaType, "application/vnd.wap.multipart.") ||
				strings.HasPrefix(ct.mediaType, "multipart/") {
				parts, err := decodeMultipart(body)
				if err != nil {
					return nil, err
				}
				msg.Parts = parts
			} else if len(body) > 0 {
				msg.Parts = []Part{{ContentType: ct.mediaType, Charset: ct.charset, Name: ct.name, Data: append([]byte(nil), body...)}}
			}
			return msg, nil
		default:
			if err := r.skipValue(); err != nil {
				return nil, err
			}
		}
	}
	return msg, nil
}

func decodeMultipart(body []byte) ([]Part, error) {
	r := &reader{b: body}
	count, err := r.uintvar()
	if err != nil {
		return nil, err
	}
	if count > maxParts {
		return nil, fmt.Errorf("mmsenc: too many parts (%d)", count)
	}
	parts := make([]Part, 0, count)
	for i := uint64(0); i < count; i++ {
		headersLen, err := r.uintvar()
		if err != nil {
			return nil, err
		}
		dataLen, err := r.uintvar()
		if err != nil {
			return nil, err
		}
		headers, err := r.take(headersLen)
		if err != nil {
			return nil, err
		}
		data, err := r.take(dataLen)
		if err != nil {
			return nil, err
		}
		part, err := decodePartHeaders(headers)
		if err != nil {
			return nil, err
		}
		part.Data = append([]byte(nil), data...)
		parts = append(parts, part)
	}
	return parts, nil
}

func decodePartHeaders(headers []byte) (Part, error) {
	r := &reader{b: headers}
	ct, err := r.contentType()
	if err != nil {
		return Part{}, err
	}
	part := Part{ContentType: ct.mediaType, Charset: ct.charset, Name: ct.name}
	for r.more() {
		b := r.peek()
		if b < 0x80 {
			name, err := r.text()
			if err != nil {
				return part, err
			}
			value, err := r.text()
			if err != nil {
				return part, err
			}
			switch strings.ToLower(name) {
			case "content-id":
				part.ContentID = strings.Trim(value, "<>\"")
			case "content-location":
				part.Location = value
			}
			continue
		}
		r.pos++
		switch int(b & 0x7F) {
		case partHeaderContentLocation:
			s, err := r.text()
			if err != nil {
				return part, err
			}
			part.Location = s
		case partHeaderContentID:
			s, err := r.text()
			if err != nil {
				return part, err
			}
			part.ContentID = strings.Trim(s, "<>\"")
		default:
			if err := r.skipValue(); err != nil {
				return part, err
			}
		}
	}
	if part.Name == "" {
		part.Name = part.Location
	}
	return part, nil
}

type contentType struct {
	mediaType string
	charset   int
	name      string
}

type reader struct {
	b   []byte
	pos int
}

func (r *reader) more() bool { return r.pos < len(r.b) }
func (r *reader) peek() byte { return r.b[r.pos] }

func (r *reader) byte() (byte, error) {
	if !r.more() {
		return 0, errTruncated
	}
	b := r.b[r.pos]
	r.pos++
	return b, nil
}

func (r *reader) take(n uint64) ([]byte, error) {
	if n > uint64(len(r.b)-r.pos) {
		return nil, errTruncated
	}
	out := r.b[r.pos : r.pos+int(n)]
	r.pos += int(n)
	return out, nil
}

func (r *reader) uintvar() (uint64, error) {
	var v uint64
	for i := 0; i < 5; i++ {
		b, err := r.byte()
		if err != nil {
			return 0, err
		}
		v = v<<7 | uint64(b&0x7F)
		if b&0x80 == 0 {
			return v, nil
		}
	}
	return 0, errors.New("mmsenc: uintvar too long")
}

// valueLength reads a WSP Value-length (short length or 31 + uintvar).
func (r *reader) valueLength() (uint64, error) {
	b, err := r.byte()
	if err != nil {
		return 0, err
	}
	switch {
	case b < 31:
		return uint64(b), nil
	case b == 31:
		return r.uintvar()
	}
	return 0, fmt.Errorf("mmsenc: invalid value-length 0x%02x", b)
}

// text reads a null-terminated text string, dropping a leading quote octet.
func (r *reader) text() (string, error) {
	end := bytes.IndexByte(r.b[r.pos:], 0)
	if end < 0 {
		return "", errTruncated
	}
	s := r.b[r.pos : r.pos+end]
	r.pos += end + 1
	if len(s) > 0 && (s[0] == 0x7F || s[0] == '"') {
		s = s[1:]
	}
	return string(s), nil
}

func (r *reader) longInteger() (uint64, error) {
	n, err := r.byte()
	if err != nil {
		return 0, err
	}
	if n > 30 || n == 0 {
		return 0, fmt.Errorf("mmsenc: invalid long-integer length %d", n)
	}
	raw, err := r.take(uint64(n))
	if err != nil {
		return 0, err
	}
	var v uint64
	for _, b := range raw {
		v = v<<8 | uint64(b)
	}
	return v, nil
}

// integer reads an Integer-value (short or long integer).
func (r *reader) integer() (uint64, error) {
	if !r.more() {
		return 0, errTruncated
	}
	if b := r.peek(); b >= 0x80 {
		r.pos++
		return uint64(b & 0x7F), nil
	}
	return r.longInteger()
}

// encodedString reads an Encoded-string-value.
func (r *reader) encodedString() (string, error) {
	if !r.more() {
		return "", errTruncated
	}
	if b := r.peek(); b >= 32 || b == 0 {
		return r.text()
	}
	n, err := r.valueLength()
	if err != nil {
		return "", err
	}
	raw, err := r.take(n)
	if err != nil {
		return "", err
	}
	sub := &reader{b: raw}
	charset, err := sub.integer()
	if err != nil {
		return "", err
	}
	text, err := sub.text()
	if err != nil {
		text = string(sub.b[sub.pos:])
	}
	return decodeCharset([]byte(text), int(charset)), nil
}

func (r *reader) fromValue() (string, error) {
	n, err := r.valueLength()
	if err != nil {
		return "", err
	}
	raw, err := r.take(n)
	if err != nil {
		return "", err
	}
	if len(raw) == 0 || raw[0] != 0x80 {
		return "", nil // insert-address-token: sender hidden
	}
	sub := &reader{b: raw[1:]}
	addr, err := sub.encodedString()
	if err != nil {
		return "", err
	}
	if i := strings.Index(addr, "/TYPE="); i >= 0 {
		addr = addr[:i]
	}
	return addr, nil
}

// skipValue skips one WSP header value using its first octet.
func (r *reader) skipValue() error {
	if !r.more() {
		return errTruncated
	}
	b := r.peek()
	switch {
	case b < 31:
		r.pos++
		_, err := r.take(uint64(b))
		return err
	case b == 31:
		n, err := r.valueLength()
		if err != nil {
			return err
		}
		_, err = r.take(n)
		return err
	case b < 0x80:
		_, err := r.text()
		return err
	}
	r.pos++
	return nil
}

func (r *reader) contentType() (contentType, error) {
	var ct contentType
	if !r.more() {
		return ct, errTruncated
	}
	b := r.peek()
	if b >= 0x80 {
		r.pos++
		ct.mediaType = wellKnownContentType(int(b & 0x7F))
		return ct, nil
	}
	if b >= 32 {
		s, err := r.text()
		ct.mediaType = strings.ToLower(s)
		return ct, err
	}
	n, err := r.valueLength()
	if err != nil {
		return ct, err
	}
	raw, err := r.take(n)
	if err != nil {
		return ct, err
	}
	sub := &reader{b: raw}
	if !sub.more() {
		return ct, errTruncated
	}
	if mb := sub.peek(); mb >= 0x80 {
		sub.pos++
		ct.mediaType = wellKnownContentType(int(mb & 0x7F))
	} else if mb >= 32 {
		s, err := sub.text()
		if err != nil {
			return ct, err
		}
		ct.mediaType = strings.ToLower(s)
	} else {
		// Extension media (integer) form.
		v, err := sub.longInteger()
		if err != nil {
			return ct, err
		}
		ct.mediaType = wellKnownContentType(int(v))
	}
	sub.parameters(&ct)
	return ct, nil
}

// parameters reads content-type parameters, keeping charset and name. It
// stops quietly at malformed input: the media type is already known.
func (r *reader) parameters(ct *contentType) {
	for r.more() {
		b := r.peek()
		if b >= 0x80 {
			r.pos++
			switch int(b & 0x7F) {
			case paramCharset:
				if r.more() && r.peek() == 0x80 { // Any-charset
					r.pos++
					continue
				}
				v, err := r.integer()
				if err != nil {
					return
				}
				ct.charset = int(v)
			case paramNameV11, paramFilename, paramNameV14, paramFileV14:
				s, err := r.text()
				if err != nil {
					return
				}
				if ct.name == "" {
					ct.name = s
				}
			default:
				if err := r.skipParamValue(); err != nil {
					return
				}
			}
			continue
		}
		if b < 32 {
			// Typed parameter with a long-integer name: skip name and value.
			if _, err := r.longInteger(); err != nil {
				return
			}
			if err := r.skipParamValue(); err != nil {
				return
			}
			continue
		}
		name, err := r.text()
		if err != nil {
			return
		}
		if r.more() && r.peek() >= 32 && r.peek() < 0x80 || r.more() && r.peek() == 0 {
			value, err := r.text()
			if err != nil {
				return
			}
			switch strings.ToLower(name) {
			case "name", "filename":
				if ct.name == "" {
					ct.name = value
				}
			}
			continue
		}
		if err := r.skipParamValue(); err != nil {
			return
		}
	}
}

func (r *reader) skipParamValue() error {
	if !r.more() {
		return errTruncated
	}
	b := r.peek()
	switch {
	case b == 0:
		r.pos++
		return nil
	case b <= 30:
		_, err := r.longInteger()
		return err
	case b == 31:
		n, err := r.valueLength()
		if err != nil {
			return err
		}
		_, err = r.take(n)
		return err
	case b < 0x80:
		_, err := r.text()
		return err
	}
	r.pos++
	return nil
}

// decodeCharset converts text in the given IANA MIBenum charset to UTF-8.
func decodeCharset(data []byte, mib int) string {
	switch mib {
	case 0, 3, 106: // unknown, us-ascii, utf-8
		if utf8.Valid(data) {
			return string(data)
		}
	}
	if enc := charsetEncoding(mib); enc != nil {
		if out, err := io.ReadAll(enc.NewDecoder().Reader(bytes.NewReader(data))); err == nil {
			return string(out)
		}
	}
	return strings.ToValidUTF8(string(data), "\uFFFD")
}

func charsetEncoding(mib int) encoding.Encoding {
	name, ok := mibCharsetNames[mib]
	if !ok {
		return nil
	}
	enc, err := ianaindex.IANA.Encoding(name)
	if err != nil {
		return nil
	}
	return enc
}

// mibCharsetNames maps the IANA MIBenum values MMS clients use to charset names.
var mibCharsetNames = map[int]string{
	3: "US-ASCII", 4: "ISO-8859-1", 17: "Shift_JIS", 18: "EUC-JP",
	36: "KS_C_5601-1987", 38: "EUC-KR", 106: "UTF-8", 113: "GBK",
	1000: "ISO-10646-UCS-2", 1013: "UTF-16BE", 1014: "UTF-16LE", 1015: "UTF-16",
	2025: "GB2312", 2026: "Big5",
}

var wellKnownContentTypes = map[int]string{
	0x00: "*/*", 0x01: "text/*", 0x02: "text/html", 0x03: "text/plain",
	0x07: "text/x-vcard", 0x08: "text/vnd.wap.wml",
	0x0B: "multipart/*", 0x0C: "multipart/mixed", 0x0F: "multipart/alternative",
	0x10: "application/*", 0x1C: "image/*", 0x1D: "image/gif", 0x1E: "image/jpeg",
	0x1F: "image/tiff", 0x20: "image/png", 0x21: "image/vnd.wap.wbmp",
	0x22: "application/vnd.wap.multipart.*", 0x23: "application/vnd.wap.multipart.mixed",
	0x26: "application/vnd.wap.multipart.alternative", 0x27: "application/xml",
	0x28: "text/xml", 0x33: "application/vnd.wap.multipart.related",
	0x3E: "application/vnd.wap.mms-message",
}

func wellKnownContentType(code int) string {
	if ct, ok := wellKnownContentTypes[code]; ok {
		return ct
	}
	return "application/octet-stream"
}
