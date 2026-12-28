// This file is written by hand, not by the generator.

package render

import (
	"encoding/json/v2"
	"net/http"
	"strings"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/go-api-libs/api/apitest"
)

// sandbox names what every list TestRecord makes is filtered to: no resource of the workspace has it, so no list
// answers with one, and the recordings name nothing of the workspace's own. The key at hand reads only, so TestRecord
// makes nothing.
const sandbox = "go-api-libs-record"

func TestRecord(t *testing.T) {
	// skips unless run by itself, as make record runs it; then wants the key
	recordings, cli := apitest.Recording(t, "RENDER_API_KEY")

	// masks the file the run records into, before it takes api/interactions.json's place
	t.Cleanup(func() { maskAccount(t, recordings) })

	c, err := NewClient(WithRecording, WithDebugFile(recordings), WithHTTPClient(cli))
	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()

	if _, err := c.GetUser(ctx); err != nil {
		t.Errorf("GetUser: %v", err)
	}

	owners, err := c.ListOwners(ctx, &ListOwnersParams{Limit: 1})
	if err != nil {
		t.Fatalf("ListOwners: %v", err)
	}

	if len(owners) == 0 {
		t.Fatal("no workspace")
	}

	ownerID := owners[0].Owner.ID
	byOwner := []string{ownerID}
	byName := []string{sandbox}

	if _, err := c.RetrieveOwner(ctx, ownerID); err != nil {
		t.Errorf("RetrieveOwner: %v", err)
	}

	if _, err := c.RetrieveOwnerNotificationSettings(ctx, ownerID); err != nil {
		t.Errorf("RetrieveOwnerNotificationSettings: %v", err)
	}

	// unknown resources, so that the errors the API answers are recorded
	if _, err := c.RetrieveService(ctx, "srv-d000000000000000000g"); err == nil {
		t.Error("RetrieveService of an unknown service: no error")
	}

	if _, err := c.RetrievePostgres(ctx, "dpg-d000000000000000000g-a"); err == nil {
		t.Error("RetrievePostgres of an unknown instance: no error")
	}

	// lists filtered to the sandbox's name, which answer with none of the workspace's resources
	if _, err := c.ListServices(ctx, &ListServicesParams{Name: byName, OwnerID: byOwner}); err != nil {
		t.Errorf("ListServices: %v", err)
	}

	if _, err := c.ListEnvGroups(ctx, &ListEnvGroupsParams{Name: byName, OwnerID: byOwner}); err != nil {
		t.Errorf("ListEnvGroups: %v", err)
	}

	if _, err := c.ListPostgres(ctx, &ListPostgresParams{Name: byName, OwnerID: byOwner}); err != nil {
		t.Errorf("ListPostgres: %v", err)
	}

	if _, err := c.ListKeyValue(ctx, &ListKeyValueParams{Name: byName, OwnerID: byOwner}); err != nil {
		t.Errorf("ListKeyValue: %v", err)
	}

	// without a project, which the API requires though the specification does not: the 400 it answers is recorded
	if _, err := c.ListEnvironments(ctx, ListEnvironmentsParams{Name: byName, OwnerID: byOwner}); err == nil {
		t.Error("ListEnvironments without a project: no error")
	}
}

// accountKeys are the members of the answers about the user and the workspace whose values name them.
var accountKeys = map[string]bool{"id": true, "name": true, "email": true}

// maskAccount masks what names the workspace's owner in the file the run recorded into: the values the answers about
// the workspace give, wherever they occur, as its ID in a body, and members that carry a credential or name the
// owner, such as connection strings, which carry a password.
func maskAccount(t *testing.T, path string) {
	t.Helper()

	ias, err := cassette.InteractionsReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var values []string

	for _, ia := range ias {
		if ia.Request.Method != http.MethodGet ||
			!strings.HasPrefix(ia.Request.URL.Path, "/v1/owners") && ia.Request.URL.Path != "/v1/users" {
			continue
		}

		var v any
		if err := json.Unmarshal(ia.Response.Body, &v); err != nil {
			continue // an error the API answered
		}

		values = collect(values, v)
	}

	opts := []cassette.MaskOption{
		// a cursor encodes the ID of the workspace it pages through
		cassette.MaskKeys("cursor", "email", "externalConnectionString", "internalConnectionString", "externalConnectionPoolString",
			"internalConnectionPoolString", "psqlCommand", "cliCommand", "redisCLICommand"),
		cassette.MaskValues(values...),
	}

	for _, ia := range ias {
		ia.Mask(opts...)
	}

	if err := ias.WriteFile(path); err != nil {
		t.Fatal(err)
	}
}

// collect adds the strings v holds under accountKeys to values, but for those too short to mask safely.
func collect(values []string, v any) []string {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if s, ok := x.(string); ok && accountKeys[k] && len(s) >= 4 && !cassette.IsMasked(s) {
				values = append(values, s)
				continue
			}

			values = collect(values, x)
		}
	case []any:
		for _, x := range v {
			values = collect(values, x)
		}
	}

	return values
}
