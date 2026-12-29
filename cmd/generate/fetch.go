package main

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"golang.org/x/sync/errgroup"
)

const (
	originalURL   = "https://api-docs.render.com/openapi/render-public-api-1.json"
	referenceURL  = "https://api-docs.render.com/llms.txt"
	referencePath = "api/llms.txt"
)

// offline is set in a Claude Code session or in CI: a sandbox may not reach Render's docs, and make verify must not fail a
// change for what changed upstream, so the copies in api/ are used as they are.
var offline = os.Getenv("CLAUDECODE") != "" || os.Getenv("CI") != ""

// fetchUpstream replaces the copies of Render's specification and of its API reference, the index of its endpoints that
// an agent reads, in api/ with their newest versions. The specification is indented, so that a diff of it shows what
// changed upstream.
func fetchUpstream(ctx context.Context) error {
	if offline {
		return nil
	}

	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() error { return fetch(ctx, originalURL, originalPath, indent) })
	eg.Go(func() error { return fetch(ctx, referenceURL, referencePath, verbatim) })

	return eg.Wait()
}

// fetch replaces the copy at path with what url serves, as conv turns it. Where the server refuses the request, as the
// Cloudflare in front of Render's docs refuses some servers, it keeps the copy and logs that it did; any other answer
// but 200 fails.
func fetch(ctx context.Context, url, path string, conv func([]byte) ([]byte, error)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	rsp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer rsp.Body.Close()

	switch rsp.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden:
		log.Printf("%s: %s, so %s stays as it is", url, rsp.Status, path)
		return nil
	default:
		return fmt.Errorf("%s: %s", url, rsp.Status)
	}

	b, err := io.ReadAll(rsp.Body)
	if err != nil {
		return err
	}

	if b, err = conv(b); err != nil {
		return fmt.Errorf("%s: %w", url, err)
	}

	return os.WriteFile(path, b, 0o644)
}

// indent indents a JSON document and ends it with a newline.
func indent(b []byte) ([]byte, error) {
	v := jsontext.Value(b)
	if err := v.Indent(jsontext.WithIndent("  ")); err != nil {
		return nil, err
	}

	return append(v, '\n'), nil
}

// verbatim returns b as it is.
func verbatim(b []byte) ([]byte, error) { return b, nil }
