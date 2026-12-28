package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// upgrade turns what upstream's OpenAPI 3.0 specification says the way 3.0 says it into what 3.1, which the openapi
// library reads, says instead, by rules, in place.
func upgrade(doc *node) error {
	doc.set("openapi", quoted("3.1.0"))

	if err := bearerOnly(doc); err != nil {
		return err
	}

	if err := inlinePathRefs(doc); err != nil {
		return err
	}

	dropWebSockets(doc)

	return doc.walk(func(obj *node) error {
		nullableRef(obj)
		emptyBody(obj)
		arrayRequired(obj)
		unionType(obj)
		nullable(obj)
		exclusiveBounds(obj)
		goPattern(obj)
		intFormat(obj)
		obj.del("minProperties") // the openapi library does not read it yet; no Go type holds it either

		return nil
	})
}

// emptyBody drops a request body whose content names no media type: it declares no body, and OpenAPI wants a
// declared one to name at least one.
func emptyBody(obj *node) {
	if body := obj.get("requestBody"); body != nil && body.get("content") != nil && len(body.get("content").members) == 0 {
		obj.del("requestBody")
	}
}

// arrayRequired drops "required" from an array, which only an object has: upstream lists "items" there, which the
// array's own items say already.
func arrayRequired(obj *node) {
	if t, _ := obj.get("type").str(); t == "array" {
		obj.del("required")
	}
}

// unionType drops "type": "object" beside a oneOf or anyOf whose variants say what they are, and no properties of its
// own: codegen reads it as an object with no fields, an empty struct, and not the union.
func unionType(obj *node) {
	if t, _ := obj.get("type").str(); t == "object" && obj.get("properties") == nil &&
		(obj.get("oneOf") != nil || obj.get("anyOf") != nil) {
		obj.del("type")
	}
}

// nullableRef turns 3.0's way to make a reference nullable, a "nullable" schema whose allOf is the reference alone,
// its type repeated beside it, into 3.1's: the reference or null. Where it is not nullable, the reference itself.
func nullableRef(obj *node) {
	all := obj.get("allOf")
	if all == nil || len(all.items) != 1 {
		return
	}

	if all.items[0].get("$ref") == nil {
		singleAllOf(obj, all.items[0])
		return
	}

	ref := all.items[0]
	isNullable, _ := obj.get("nullable").isBool()

	obj.del("type")
	obj.del("nullable")
	obj.del("allOf")

	if !isNullable {
		obj.set("$ref", ref.get("$ref"))
		return
	}

	null := &node{kind: '{', members: []member{{"type", quoted("null")}}}
	obj.set("anyOf", &node{kind: '[', items: []*node{ref, null}})
}

// annotations are the members of a schema that say nothing of the values it holds.
var annotations = map[string]bool{"description": true, "title": true, "example": true, "deprecated": true}

// singleAllOf merges the one inline schema of an allOf into the schema holding it, where that holds no more than
// annotations, its own winning, and a type the inline one repeats: a reference into #/paths, inlined, leaves such an
// allOf, which codegen reads as an object with no fields. A nullable one becomes the inline schema or null.
func singleAllOf(obj, inline *node) {
	for _, m := range obj.members {
		if m.key != "allOf" && m.key != "type" && m.key != "nullable" && !annotations[m.key] {
			return
		}
	}

	isNullable, _ := obj.get("nullable").isBool()

	obj.del("allOf")
	obj.del("type")
	obj.del("nullable")

	if isNullable {
		null := &node{kind: '{', members: []member{{"type", quoted("null")}}}
		obj.set("anyOf", &node{kind: '[', items: []*node{inline, null}})

		return
	}

	for _, m := range inline.members {
		if obj.get(m.key) == nil {
			obj.set(m.key, m.val)
		}
	}
}

// nullable turns 3.0's "nullable": true into 3.1's "null" among the types.
func nullable(obj *node) {
	v, ok := obj.get("nullable").isBool()
	if !ok {
		return
	}

	obj.del("nullable")

	if !v {
		return
	}

	if t, ok := obj.get("type").str(); ok {
		obj.set("type", &node{kind: '[', items: []*node{quoted(t), quoted("null")}})
	}
}

// exclusiveBounds turns 3.0's boolean "exclusiveMinimum" and "exclusiveMaximum", which make "minimum" and "maximum"
// exclusive, into 3.1's, which are the bounds themselves.
func exclusiveBounds(obj *node) {
	for _, b := range [...]struct{ exclusive, bound string }{
		{"exclusiveMinimum", "minimum"},
		{"exclusiveMaximum", "maximum"},
	} {
		v, ok := obj.get(b.exclusive).isBool()
		if !ok {
			continue
		}

		obj.del(b.exclusive)

		if bound := obj.get(b.bound); v && bound != nil {
			obj.set(b.exclusive, bound)
			obj.del(b.bound)
		}
	}
}

// goPattern drops a pattern Go's regexp package cannot compile, such as one repeating a group more than a thousand
// times in all: the library could not check a value against it.
func goPattern(obj *node) {
	p, ok := obj.get("pattern").str()
	if !ok {
		return
	}

	if _, err := regexp.Compile(p); err != nil {
		obj.del("pattern")
	}
}

// intFormat drops the format "int", which OpenAPI does not define, from an integer: without a format it is a Go int,
// which is what upstream means by it.
func intFormat(obj *node) {
	if f, _ := obj.get("format").str(); f == "int" {
		obj.del("format")
	}
}

// bearerScheme is the security scheme of Render's API keys, the one way to call the API
// upstream declares, kept alone should upstream add others.
const bearerScheme = "BearerAuth"

// bearerOnly keeps bearerScheme alone, required by every operation, and names the variable the client reads the key
// from RENDER_API_KEY, as Render's documentation does.
func bearerOnly(doc *node) error {
	schemes := doc.get("components").get("securitySchemes")

	bearer := schemes.get(bearerScheme)
	if bearer == nil {
		return errors.New("components.securitySchemes: no " + bearerScheme + ": update bearerScheme")
	}

	bearer.set("name", quoted("RENDER_API_KEY"))
	schemes.members = []member{{bearerScheme, bearer}}

	doc.set("security", &node{kind: '[', items: []*node{{
		kind: '{', members: []member{{bearerScheme, &node{kind: '['}}},
	}}})

	return nil
}

// inlinePathRefs replaces each reference into #/paths, to a schema or parameter upstream declares inline in one
// operation and uses again in another, and each into the inside of a component, as to one of its properties, with a
// copy of what it refers to: codegen names a referenced schema after the last segment of its reference, which here is
// "schema" or "0", and the openapi library resolves no reference into a component's inside. Inline, flatten and
// compress name and share it as they do any other.
func inlinePathRefs(doc *node) error {
	original, err := clone(doc)
	if err != nil {
		return err
	}

	return doc.walk(func(obj *node) error {
		ref, _ := obj.get("$ref").str()
		if !isDeepRef(ref) {
			return nil
		}

		target, err := resolvePathRef(original, ref, map[string]bool{})
		if err != nil {
			return err
		}

		obj.members = target.members

		return nil
	})
}

// isDeepRef reports whether ref points into #/paths or into the inside of a component, deeper than
// #/components/KIND/NAME.
func isDeepRef(ref string) bool {
	if strings.HasPrefix(ref, "#/paths/") {
		return true
	}

	rest, ok := strings.CutPrefix(ref, "#/components/")

	return ok && strings.Count(rest, "/") > 1
}

// resolvePathRef is a copy of what ref points at in doc, its own references into #/paths resolved as well.
func resolvePathRef(doc *node, ref string, seen map[string]bool) (*node, error) {
	if seen[ref] {
		return nil, fmt.Errorf("%s: refers to itself", ref)
	}

	seen[ref] = true
	defer delete(seen, ref)

	n := doc
	for tok := range strings.SplitSeq(strings.TrimPrefix(ref, "#/"), "/") {
		tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")

		switch n.kind {
		case '{':
			n = n.get(tok)
		case '[':
			i, err := strconv.Atoi(tok)
			if err != nil || i < 0 || i >= len(n.items) {
				return nil, fmt.Errorf("%s: no item %q", ref, tok)
			}

			n = n.items[i]
		default:
			n = nil
		}

		if n == nil {
			return nil, fmt.Errorf("%s: nothing at %q", ref, tok)
		}
	}

	c, err := clone(n)
	if err != nil {
		return nil, err
	}

	err = c.walk(func(obj *node) error {
		inner, _ := obj.get("$ref").str()
		if !isDeepRef(inner) {
			return nil
		}

		target, err := resolvePathRef(doc, inner, seen)
		if err != nil {
			return err
		}

		obj.members = target.members

		return nil
	})
	if err != nil {
		return nil, err
	}

	if c.kind != '{' {
		return nil, fmt.Errorf("%s: refers to no object", ref)
	}

	return c, nil
}

// clone is a deep copy of n.
func clone(n *node) (*node, error) {
	b, err := n.marshal()
	if err != nil {
		return nil, err
	}

	return parse(b)
}

// dropWebSockets leaves out each operation that answers by switching protocols, as /logs/subscribe upgrades to a
// WebSocket, which an HTTP client cannot speak, and a path left with no operation.
func dropWebSockets(doc *node) {
	paths := doc.get("paths")
	if paths == nil {
		return
	}

	kept := paths.members[:0]

	for _, path := range paths.members {
		ops := path.val.members[:0]
		for _, m := range path.val.members {
			if m.key != "parameters" && m.val.get("responses").get("101") != nil {
				continue
			}

			ops = append(ops, m)
		}

		path.val.members = ops

		if len(ops) > 0 && (len(ops) != 1 || ops[0].key != "parameters") {
			kept = append(kept, path)
		}
	}

	paths.members = kept
}
