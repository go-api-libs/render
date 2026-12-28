package main

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
	"io"
)

// node is a JSON value whose objects keep their members in order, for rules that edit upstream's specification
// before the openapi library reads it.
type node struct {
	members []member       // an object's, in order
	items   []*node        // an array's
	raw     jsontext.Value // a string, number, boolean or null
	kind    jsontext.Kind
}

type member struct {
	key string
	val *node
}

// get is the value of key in an object, nil where there is none or n is nil.
func (n *node) get(key string) *node {
	if n == nil {
		return nil
	}

	for _, m := range n.members {
		if m.key == key {
			return m.val
		}
	}

	return nil
}

// set sets key to v in an object, in its place where it has it, else last.
func (n *node) set(key string, v *node) {
	for i, m := range n.members {
		if m.key == key {
			n.members[i].val = v
			return
		}
	}

	n.members = append(n.members, member{key, v})
}

// del removes key from an object.
func (n *node) del(key string) {
	for i, m := range n.members {
		if m.key == key {
			n.members = append(n.members[:i], n.members[i+1:]...)
			return
		}
	}
}

// str is a string's value, and whether n is one.
func (n *node) str() (string, bool) {
	if n == nil || n.kind != '"' {
		return "", false
	}

	s, err := jsontext.AppendUnquote(nil, n.raw)

	return string(s), err == nil
}

// isBool reports whether n is a boolean, and which.
func (n *node) isBool() (v, ok bool) {
	if n == nil {
		return false, false
	}

	switch n.kind {
	case 't':
		return true, true
	case 'f':
		return false, true
	default:
		return false, false
	}
}

func scalar(raw string) *node {
	v := jsontext.Value(raw)
	return &node{raw: v, kind: v.Kind()}
}

func quoted(s string) *node {
	b, err := jsontext.AppendQuote(nil, s)
	if err != nil {
		panic(err)
	}

	return scalar(string(b))
}

func parse(b []byte) (*node, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(b))

	n, err := decode(dec)
	if err != nil {
		return nil, err
	}

	if _, err := dec.ReadToken(); err != io.EOF {
		return nil, fmt.Errorf("data after the value: %w", err)
	}

	return n, nil
}

func decode(dec *jsontext.Decoder) (*node, error) {
	switch dec.PeekKind() {
	case '{':
		if _, err := dec.ReadToken(); err != nil {
			return nil, err
		}

		n := &node{kind: '{'}
		for dec.PeekKind() != '}' {
			k, err := dec.ReadToken()
			if err != nil {
				return nil, err
			}

			key := k.String() // before the decoder moves on, which voids k

			v, err := decode(dec)
			if err != nil {
				return nil, err
			}

			n.members = append(n.members, member{key, v})
		}

		_, err := dec.ReadToken()

		return n, err
	case '[':
		if _, err := dec.ReadToken(); err != nil {
			return nil, err
		}

		n := &node{kind: '['}
		for dec.PeekKind() != ']' {
			v, err := decode(dec)
			if err != nil {
				return nil, err
			}

			n.items = append(n.items, v)
		}

		_, err := dec.ReadToken()

		return n, err
	default:
		v, err := dec.ReadValue()
		if err != nil {
			return nil, err
		}

		return &node{raw: bytes.Clone(v), kind: v.Kind()}, nil
	}
}

func (n *node) marshal() ([]byte, error) {
	var buf bytes.Buffer

	enc := jsontext.NewEncoder(&buf)
	if err := n.encode(enc); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func (n *node) encode(enc *jsontext.Encoder) error {
	switch n.kind {
	case '{':
		if err := enc.WriteToken(jsontext.BeginObject); err != nil {
			return err
		}

		for _, m := range n.members {
			if err := enc.WriteToken(jsontext.String(m.key)); err != nil {
				return err
			}

			if err := m.val.encode(enc); err != nil {
				return err
			}
		}

		return enc.WriteToken(jsontext.EndObject)
	case '[':
		if err := enc.WriteToken(jsontext.BeginArray); err != nil {
			return err
		}

		for _, v := range n.items {
			if err := v.encode(enc); err != nil {
				return err
			}
		}

		return enc.WriteToken(jsontext.EndArray)
	default:
		return enc.WriteValue(n.raw)
	}
}

// walk calls f on every object in n, its own members before theirs.
func (n *node) walk(f func(obj *node) error) error {
	if n.kind == '{' {
		if err := f(n); err != nil {
			return err
		}
	}

	for _, m := range n.members {
		if err := m.val.walk(f); err != nil {
			return err
		}
	}

	for _, v := range n.items {
		if err := v.walk(f); err != nil {
			return err
		}
	}

	return nil
}
