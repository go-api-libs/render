package main

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"io"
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

	eg.Go(func() error {
		b, err := fetch(ctx, originalURL)
		if err != nil {
			return err
		}

		v := jsontext.Value(b)
		if err := v.Indent(jsontext.WithIndent("  ")); err != nil {
			return fmt.Errorf("%s: %w", originalURL, err)
		}

		return os.WriteFile(originalPath, append(v, '\n'), 0o644)
	})

	eg.Go(func() error {
		b, err := fetch(ctx, referenceURL)
		if err != nil {
			return err
		}

		return os.WriteFile(referencePath, b, 0o644)
	})

	return eg.Wait()
}

func fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	rsp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, rsp.Status)
	}

	return io.ReadAll(rsp.Body)
}
