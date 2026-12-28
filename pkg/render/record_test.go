// This file is written by hand, not by the generator.

package render

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/MarkRosemaker/cassette"
	"github.com/go-api-libs/api/apitest"
)

// sandbox names everything TestRecord makes, works in and deletes, on free plans, touching nothing else in the
// workspace. Every list it makes is filtered to it.
const sandbox = "go-api-libs-record"

// exampleRepo is the public repository the sandbox's static site is built from.
const exampleRepo = "https://github.com/render-examples/express-hello-world"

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

	// cleanup runs after t.Context is done
	cleanup := func(name string, f func(ctx context.Context) error) {
		t.Cleanup(func() {
			if err := f(context.Background()); err != nil { //nolint:usetesting // see above
				t.Errorf("%s: %v", name, err)
			}
		})
	}

	owners, err := c.ListOwners(ctx, &ListOwnersParams{Limit: 1})
	if err != nil {
		t.Fatalf("ListOwners: %v", err)
	}

	if len(owners) == 0 {
		t.Fatal("no workspace to make the sandbox in")
	}

	ownerID := owners[0].Owner.ID

	if _, err := c.RetrieveOwner(ctx, ownerID); err != nil {
		t.Errorf("RetrieveOwner: %v", err)
	}

	// an unknown service, so that the error the API answers is recorded
	if _, err := c.RetrieveService(ctx, "srv-d000000000000000000g"); err == nil {
		t.Error("RetrieveService of an unknown service: no error")
	}

	// an environment group, with a variable and a secret file
	group, err := c.CreateEnvGroup(ctx, EnvGroupPostInput{
		Name:        sandbox,
		OwnerID:     ownerID,
		EnvVars:     EnvVars{{EnvVarKeyValue: &EnvVarKeyValue{Key: "GREETING", Value: "hello"}}},
		SecretFiles: SecretFiles{{Name: "note.txt", Content: "a note"}},
	})
	if err != nil {
		t.Fatalf("CreateEnvGroup: %v", err)
	}

	cleanup("DeleteEnvGroup", func(ctx context.Context) error { return c.DeleteEnvGroup(ctx, group.ID) })

	if _, err := c.RetrieveEnvGroup(ctx, group.ID); err != nil {
		t.Errorf("RetrieveEnvGroup: %v", err)
	}

	if _, err := c.ListEnvGroups(ctx, &ListEnvGroupsParams{Name: []string{sandbox}, OwnerID: []string{ownerID}}); err != nil {
		t.Errorf("ListEnvGroups: %v", err)
	}

	if _, err := c.UpdateEnvGroup(ctx, group.ID, ReadReplicaInput{Name: sandbox + "-renamed"}); err != nil {
		t.Errorf("UpdateEnvGroup: %v", err)
	}

	if _, err := c.UpdateEnvGroupEnvVar(ctx, "GREETING", group.ID, AddUpdateEnvVarInput{
		EnvVarValue: &EnvVarValue{Value: "hi"},
	}); err != nil {
		t.Errorf("UpdateEnvGroupEnvVar: %v", err)
	}

	if _, err := c.RetrieveEnvGroupEnvVar(ctx, "GREETING", group.ID); err != nil {
		t.Errorf("RetrieveEnvGroupEnvVar: %v", err)
	}

	if _, err := c.UpdateEnvGroupSecretFile(ctx, group.ID, "note.txt", AddOrUpdateSecretFile{Content: "another note"}); err != nil {
		t.Errorf("UpdateEnvGroupSecretFile: %v", err)
	}

	if _, err := c.RetrieveEnvGroupSecretFile(ctx, group.ID, "note.txt"); err != nil {
		t.Errorf("RetrieveEnvGroupSecretFile: %v", err)
	}

	// a webhook, disabled, to an address that is no one's
	hook, err := c.CreateWebhook(ctx, CreateWebhook{
		OwnerID: ownerID, URL: "https://example.com/render-webhook", Name: sandbox,
		EventFilter: EventFilter{EventTypeDeployEnded},
	})
	if err != nil {
		t.Errorf("CreateWebhook: %v", err)
	} else {
		cleanup("DeleteWebhook", func(ctx context.Context) error { return c.DeleteWebhook(ctx, hook.ID) })

		if _, err := c.RetrieveWebhook(ctx, hook.ID); err != nil {
			t.Errorf("RetrieveWebhook: %v", err)
		}

		if _, err := c.UpdateWebhook(ctx, hook.ID, UpdateWebhook{Name: sandbox + "-renamed"}); err != nil {
			t.Errorf("UpdateWebhook: %v", err)
		}

		if _, err := c.ListWebhookEvents(ctx, hook.ID, nil); err != nil {
			t.Errorf("ListWebhookEvents: %v", err)
		}
	}

	// a free static site, built from Render's public example
	created, err := c.CreateService(ctx, ServicePost{
		Type: ServiceTypeStaticSite, Name: sandbox, OwnerID: ownerID, Repo: exampleRepo, Branch: "main",
		AutoDeploy: AutoDeployNo,
		ServiceDetails: ServicePostServiceDetails{StaticSiteDetailsPost: &StaticSiteDetailsPost{
			PublishPath: ".",
		}},
	})
	if err != nil {
		t.Fatalf("CreateService: %v", err)
	}

	serviceID := created.Service.ID

	cleanup("DeleteService", func(ctx context.Context) error { return c.DeleteService(ctx, serviceID) })

	if _, err := c.RetrieveService(ctx, serviceID); err != nil {
		t.Errorf("RetrieveService: %v", err)
	}

	if _, err := c.ListServices(ctx, &ListServicesParams{Name: []string{sandbox}, OwnerID: []string{ownerID}}); err != nil {
		t.Errorf("ListServices: %v", err)
	}

	if _, err := c.UpdateService(ctx, serviceID, ServicePatch{Name: sandbox + "-renamed"}); err != nil {
		t.Errorf("UpdateService: %v", err)
	}

	waitDeploy(t, c, serviceID, created.DeployID)

	if _, err := c.ListDeploys(ctx, serviceID, nil); err != nil {
		t.Errorf("ListDeploys: %v", err)
	}

	if _, err := c.ListEvents(ctx, serviceID, nil); err != nil {
		t.Errorf("ListEvents: %v", err)
	}

	if _, err := c.UpdateEnvVar(ctx, serviceID, "GREETING", AddUpdateEnvVarInput{EnvVarValue: &EnvVarValue{Value: "hello"}}); err != nil {
		t.Errorf("UpdateEnvVar: %v", err)
	}

	if _, err := c.RetrieveEnvVar(ctx, serviceID, "GREETING"); err != nil {
		t.Errorf("RetrieveEnvVar: %v", err)
	}

	if _, err := c.GetEnvVarsForService(ctx, serviceID, nil); err != nil {
		t.Errorf("GetEnvVarsForService: %v", err)
	}

	if err := c.DeleteEnvVar(ctx, serviceID, "GREETING"); err != nil {
		t.Errorf("DeleteEnvVar: %v", err)
	}

	if _, err := c.AddOrUpdateSecretFile(ctx, serviceID, "note.txt", AddOrUpdateSecretFile{Content: "a note"}); err != nil {
		t.Errorf("AddOrUpdateSecretFile: %v", err)
	}

	if _, err := c.RetrieveSecretFile(ctx, serviceID, "note.txt"); err != nil {
		t.Errorf("RetrieveSecretFile: %v", err)
	}

	if err := c.DeleteSecretFile(ctx, serviceID, "note.txt"); err != nil {
		t.Errorf("DeleteSecretFile: %v", err)
	}

	if _, err := c.LinkServiceToEnvGroup(ctx, group.ID, serviceID); err != nil {
		t.Errorf("LinkServiceToEnvGroup: %v", err)
	}

	if _, err := c.UnlinkServiceFromEnvGroup(ctx, group.ID, serviceID); err != nil {
		t.Errorf("UnlinkServiceFromEnvGroup: %v", err)
	}

	if deploy, err := c.CreateDeploy(ctx, serviceID, CreateDeploy{}); err != nil {
		t.Errorf("CreateDeploy: %v", err)
	} else {
		waitDeploy(t, c, serviceID, deploy.ID)
	}

	// a free Postgres and a free Key Value
	pg, err := c.CreatePostgres(ctx, PostgresPostInput{
		Name: sandbox, OwnerID: ownerID, Plan: PostgresPlanFree, Version: PostgresVersionOneSeven,
	})
	if err != nil {
		t.Errorf("CreatePostgres: %v", err)
	} else {
		cleanup("DeletePostgres", func(ctx context.Context) error { return c.DeletePostgres(ctx, pg.ID) })

		if _, err := c.RetrievePostgres(ctx, pg.ID); err != nil {
			t.Errorf("RetrievePostgres: %v", err)
		}

		if _, err := c.ListPostgres(ctx, &ListPostgresParams{Name: []string{sandbox}, OwnerID: []string{ownerID}}); err != nil {
			t.Errorf("ListPostgres: %v", err)
		}

		if _, err := c.RetrievePostgresConnectionInfo(ctx, pg.ID); err != nil {
			t.Errorf("RetrievePostgresConnectionInfo: %v", err)
		}
	}

	kv, err := c.CreateKeyValue(ctx, KeyValuePostInput{Name: sandbox, OwnerID: ownerID, Plan: KeyValuePlanFree})
	if err != nil {
		t.Errorf("CreateKeyValue: %v", err)
	} else {
		cleanup("DeleteKeyValue", func(ctx context.Context) error { return c.DeleteKeyValue(ctx, kv.ID) })

		if _, err := c.RetrieveKeyValue(ctx, kv.ID); err != nil {
			t.Errorf("RetrieveKeyValue: %v", err)
		}

		if _, err := c.ListKeyValue(ctx, &ListKeyValueParams{Name: []string{sandbox}, OwnerID: []string{ownerID}}); err != nil {
			t.Errorf("ListKeyValue: %v", err)
		}

		if _, err := c.RetrieveKeyValueConnectionInfo(ctx, kv.ID); err != nil {
			t.Errorf("RetrieveKeyValueConnectionInfo: %v", err)
		}
	}

	// a project with an environment
	project, err := c.CreateProject(ctx, ProjectPostInput{
		Name: sandbox, OwnerID: ownerID, Environments: ProjectPostEnvironmentInputs{{Name: "production"}},
	})
	if err != nil {
		t.Errorf("CreateProject: %v", err)
	} else {
		cleanup("DeleteProject", func(ctx context.Context) error { return c.DeleteProject(ctx, project.ID) })

		if _, err := c.RetrieveProject(ctx, project.ID); err != nil {
			t.Errorf("RetrieveProject: %v", err)
		}

		if _, err := c.ListEnvironments(ctx, ListEnvironmentsParams{ProjectID: []string{project.ID}}); err != nil {
			t.Errorf("ListEnvironments: %v", err)
		}

		for _, id := range project.EnvironmentIDs {
			if _, err := c.RetrieveEnvironment(ctx, id); err != nil {
				t.Errorf("RetrieveEnvironment: %v", err)
			}
		}
	}
}

// waitDeploy waits for a deploy to end, for up to five minutes.
func waitDeploy(t *testing.T, c *Client, serviceID, deployID string) {
	t.Helper()

	for range 60 {
		d, err := c.RetrieveDeploy(t.Context(), serviceID, deployID)
		if err != nil {
			t.Fatalf("RetrieveDeploy: %v", err)
		}

		switch d.Status {
		case DeployStatusLive, DeployStatusDeactivated, DeployStatusBuildFailed, DeployStatusUpdateFailed,
			DeployStatusCanceled, DeployStatusPreDeployFailed:
			return
		case DeployStatusCreated, DeployStatusQueued, DeployStatusBuildInProgress, DeployStatusUpdateInProgress,
			DeployStatusPreDeployInProgress:
		}

		time.Sleep(5 * time.Second)
	}

	t.Fatal("the deploy has not ended after five minutes")
}

// accountKeys are the members of the answers about the workspace whose values name its owner.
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
		if ia.Request.Method != http.MethodGet || !strings.HasPrefix(ia.Request.URL.Path, "/v1/owners") {
			continue
		}

		var v any
		if err := json.Unmarshal(ia.Response.Body, &v); err != nil {
			continue // an error the API answered
		}

		values = collect(values, v)
	}

	opts := []cassette.MaskOption{
		cassette.MaskKeys("email", "externalConnectionString", "internalConnectionString", "externalConnectionPoolString",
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
