package main

import (
	"strings"
	"testing"
)

// upgraded is the specification upgrade makes of in, written compactly.
func upgraded(t *testing.T, in string) string {
	t.Helper()

	doc, err := parse([]byte(in))
	if err != nil {
		t.Fatal(err)
	}

	if err := upgrade(doc); err != nil {
		t.Fatal(err)
	}

	b, err := doc.marshal()
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimSuffix(string(b), "\n")
}

const (
	schemes = `"components":{"securitySchemes":{"CookieAuth":{"type":"apiKey","in":"cookie","name":"zenith"},` +
		`"BearerAuth":{"type":"http","scheme":"bearer"}}}`
	upgradedHead = `{"openapi":"3.1.0",` +
		`"components":{"securitySchemes":{"BearerAuth":{"type":"http","scheme":"bearer","name":"RENDER_API_KEY"}}},` +
		`"security":[{"BearerAuth":[]}]`
)

func TestUpgrade(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"bearer only", `{"openapi":"3.0.3",` + schemes + `,"security":[{"BearerAuth":[]},{"CookieAuth":[]}]}`, upgradedHead + `}`},
		{"nullable", `"a":{"type":"string","nullable":true},"b":{"type":"string","nullable":false}`, `"a":{"type":["string","null"]},"b":{"type":"string"}`},
		{
			"exclusive bounds",
			`"a":{"minimum":1,"exclusiveMinimum":true,"maximum":9,"exclusiveMaximum":false}`,
			`"a":{"maximum":9,"exclusiveMinimum":1}`,
		},
		{"pattern Go cannot compile", `"a":{"pattern":"^(a{1,60}(,a{1,60}){0,99})?$"},"b":{"pattern":"^a{1,60}$"}`, `"a":{},"b":{"pattern":"^a{1,60}$"}`},
		{"int format", `"a":{"type":"integer","format":"int"},"b":{"type":"integer","format":"int64"}`, `"a":{"type":"integer"},"b":{"type":"integer","format":"int64"}`},
		{
			"nullable reference",
			`"a":{"type":"string","allOf":[{"$ref":"#/x"}],"nullable":true,"description":"d"},"b":{"allOf":[{"$ref":"#/x"}],"type":"object"},` +
				`"c":{"allOf":[{"$ref":"#/x"},{"$ref":"#/y"}]}`,
			`"a":{"description":"d","anyOf":[{"$ref":"#/x"},{"type":"null"}]},"b":{"$ref":"#/x"},"c":{"allOf":[{"$ref":"#/x"},{"$ref":"#/y"}]}`,
		},
		{
			"empty request body",
			`"a":{"requestBody":{"required":false,"content":{}}},"b":{"requestBody":{"content":{"application/json":{}}}}`,
			`"a":{},"b":{"requestBody":{"content":{"application/json":{}}}}`,
		},
		{"array required", `"a":{"type":"array","required":["items"]},"b":{"type":"object","required":["x"]}`, `"a":{"type":"array"},"b":{"type":"object","required":["x"]}`},
		{
			"web socket",
			`"paths":{"/a":{"parameters":[],"get":{"responses":{"101":{}}}},"/b":{"get":{"responses":{"101":{}}},"post":{"responses":{"200":{}}}}}`,
			`"paths":{"/b":{"post":{"responses":{"200":{}}}}}`,
		},
		{
			"union type",
			`"a":{"type":"object","oneOf":[{}]},"b":{"type":"object","anyOf":[{}]},"c":{"type":"object","oneOf":[{}],"properties":{}}`,
			`"a":{"oneOf":[{}]},"b":{"anyOf":[{}]},"c":{"type":"object","oneOf":[{}],"properties":{}}`,
		},
		{
			"single inline allOf",
			`"a":{"allOf":[{"type":"string","description":"inner","pattern":"^x$"}],"description":"outer"},` +
				`"b":{"allOf":[{"type":"string"}],"nullable":true},"c":{"allOf":[{"type":"string"}],"properties":{}}`,
			`"a":{"description":"outer","type":"string","pattern":"^x$"},"b":{"anyOf":[{"type":"string"},{"type":"null"}]},` +
				`"c":{"allOf":[{"type":"string"}],"properties":{}}`,
		},
		{"minProperties", `"a":{"type":"object","minProperties":1}`, `"a":{"type":"object"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, want := tc.in, tc.want
			if !strings.HasPrefix(in, `{`) {
				in = `{"openapi":"3.0.3",` + schemes + `,"security":[],` + in + `}`
				want = upgradedHead + `,` + want + `}`
			}

			if got := upgraded(t, in); got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}

func TestUpgrade_NoBearerScheme(t *testing.T) {
	doc, err := parse([]byte(`{"components":{"securitySchemes":{"CookieAuth":{"type":"apiKey"}}}}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := upgrade(doc); err == nil || !strings.Contains(err.Error(), bearerScheme) {
		t.Fatalf("got %v, want an error naming %s", err, bearerScheme)
	}
}

func TestUpgrade_InlinePathRefs(t *testing.T) {
	in := `{"openapi":"3.0.3",` + schemes[:len(schemes)-1] + `,"schemas":{"Y":{"properties":{"p":{"type":"integer"}}}}},"security":[],"paths":{` +
		`"/a":{"get":{"parameters":[{"name":"id","in":"path","schema":{"type":"string","description":"inner"}}]}},` +
		`"/b":{"get":{"parameters":[{"$ref":"#/paths/~1a/get/parameters/0"}],` +
		`"x":{"$ref":"#/paths/~1b/get/y"},"y":{"items":{"$ref":"#/paths/~1a/get/parameters/0/schema"}}}}},` +
		`"z":{"$ref":"#/components/schemas/Z"},"w":{"$ref":"#/components/schemas/Y/properties/p"}}`
	want := strings.Replace(upgradedHead, `"name":"RENDER_API_KEY"}}`, `"name":"RENDER_API_KEY"}},"schemas":{"Y":{"properties":{"p":{"type":"integer"}}}}`, 1) + `,"paths":{` +
		`"/a":{"get":{"parameters":[{"name":"id","in":"path","schema":{"type":"string","description":"inner"}}]}},` +
		`"/b":{"get":{"parameters":[{"name":"id","in":"path","schema":{"type":"string","description":"inner"}}],` +
		`"x":{"items":{"type":"string","description":"inner"}},"y":{"items":{"type":"string","description":"inner"}}}}},` +
		`"z":{"$ref":"#/components/schemas/Z"},"w":{"type":"integer"}}`

	if got := upgraded(t, in); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestUpgrade_InlinePathRefs_Fails(t *testing.T) {
	for name, paths := range map[string]string{
		"nothing there":    `{"/a":{"get":{"x":{"$ref":"#/paths/~1a/get/nothing"}}}}`,
		"no such item":     `{"/a":{"get":{"p":[],"x":{"$ref":"#/paths/~1a/get/p/3"}}}}`,
		"no object":        `{"/a":{"get":{"s":"text","x":{"$ref":"#/paths/~1a/get/s"}}}}`,
		"refers to itself": `{"/a":{"get":{"x":{"y":{"$ref":"#/paths/~1a/get/x"}}}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			doc, err := parse([]byte(`{` + schemes + `,"paths":` + paths + `}`))
			if err != nil {
				t.Fatal(err)
			}

			if err := upgrade(doc); err == nil {
				t.Fatal("no error")
			}
		})
	}
}
