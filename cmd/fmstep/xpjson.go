package main

// xpjson.go (0.20.1): JSON that keeps its keys in the order they came, for
// the stock MPC project (xpj.go). The MPC writes its projects with cereal; the
// export edits a project the MPC saved and changes nothing it doesn't need to,
// so the keys keep their order and the numbers their exact text.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type jv struct {
	kind byte // 'o' object, 'a' array, 's' string, 'r' a number, true, false or null as written
	s    string
	keys []string
	vals []*jv // an object's values (by keys) or an array's items
}

func jparse(b []byte) (*jv, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	return jread(d)
}

func jread(d *json.Decoder) (*jv, error) {
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch x := t.(type) {
	case json.Delim:
		switch x {
		case '{':
			o := &jv{kind: 'o'}
			for d.More() {
				k, err := d.Token()
				if err != nil {
					return nil, err
				}
				v, err := jread(d)
				if err != nil {
					return nil, err
				}
				o.keys, o.vals = append(o.keys, k.(string)), append(o.vals, v)
			}
			_, err = d.Token()
			return o, err
		case '[':
			a := &jv{kind: 'a'}
			for d.More() {
				v, err := jread(d)
				if err != nil {
					return nil, err
				}
				a.vals = append(a.vals, v)
			}
			_, err = d.Token()
			return a, err
		}
	case string:
		return &jv{kind: 's', s: x}, nil
	case json.Number:
		return &jv{kind: 'r', s: string(x)}, nil
	case bool:
		return &jv{kind: 'r', s: strconv.FormatBool(x)}, nil
	case nil:
		return &jv{kind: 'r', s: "null"}, nil
	}
	return nil, fmt.Errorf("json: unexpected %v", t)
}

// get: an object's value for k (nil if it has none)
func (o *jv) get(k string) *jv {
	if o == nil {
		return nil
	}
	for i, x := range o.keys {
		if x == k {
			return o.vals[i]
		}
	}
	return nil
}

// at: a path of keys and array indexes
func (o *jv) at(path ...any) *jv {
	for _, p := range path {
		if o == nil {
			return nil
		}
		switch x := p.(type) {
		case string:
			o = o.get(x)
		case int:
			if x < 0 || x >= len(o.vals) || o.kind != 'a' {
				return nil
			}
			o = o.vals[x]
		}
	}
	return o
}

// set: k's value (added at the end if the object has none)
func (o *jv) set(k string, v *jv) {
	for i, x := range o.keys {
		if x == k {
			o.vals[i] = v
			return
		}
	}
	o.keys, o.vals = append(o.keys, k), append(o.vals, v)
}

func (o *jv) setNum(k string, f float64) { o.set(k, jnum(f)) }
func (o *jv) setInt(k string, n int)     { o.set(k, jint(n)) }
func (o *jv) setStr(k, s string)         { o.set(k, &jv{kind: 's', s: s}) }
func (o *jv) setBool(k string, b bool)   { o.set(k, &jv{kind: 'r', s: strconv.FormatBool(b)}) }

// jnum: a float as the MPC writes one, always with a point (93.0, not 93)
func jnum(f float64) *jv {
	s := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eEn") {
		s += ".0"
	}
	return &jv{kind: 'r', s: s}
}
func jint(n int) *jv    { return &jv{kind: 'r', s: strconv.Itoa(n)} }
func jstr(s string) *jv { return &jv{kind: 's', s: s} }

func (o *jv) str() string { return o.s }

func (o *jv) num() float64 {
	if o == nil {
		return 0
	}
	f, _ := strconv.ParseFloat(o.s, 64)
	return f
}

func (o *jv) clone() *jv {
	if o == nil {
		return nil
	}
	c := &jv{kind: o.kind, s: o.s}
	if o.keys != nil {
		c.keys = append([]string(nil), o.keys...)
	}
	if o.vals != nil {
		c.vals = make([]*jv, len(o.vals))
		for i, v := range o.vals {
			c.vals[i] = v.clone()
		}
	}
	return c
}

// write: compact JSON
func (o *jv) write(w io.Writer) error {
	var b bytes.Buffer
	o.enc(&b)
	_, err := w.Write(b.Bytes())
	return err
}

func (o *jv) enc(b *bytes.Buffer) {
	switch o.kind {
	case 'o':
		b.WriteByte('{')
		for i, k := range o.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			jquote(b, k)
			b.WriteByte(':')
			o.vals[i].enc(b)
		}
		b.WriteByte('}')
	case 'a':
		b.WriteByte('[')
		for i, v := range o.vals {
			if i > 0 {
				b.WriteByte(',')
			}
			v.enc(b)
		}
		b.WriteByte(']')
	case 's':
		jquote(b, o.s)
	default:
		b.WriteString(o.s)
	}
}

func jquote(b *bytes.Buffer, s string) {
	e := json.NewEncoder(b)
	e.SetEscapeHTML(false)
	e.Encode(s)
	b.Truncate(b.Len() - 1) // Encode ends with a newline
}
