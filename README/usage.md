To install the library, use the following command:

```shell
go get github.com/go-api-libs/render/pkg/render
```

The client reads the API key from `RENDER_API_KEY`, or takes it with `render.WithBearer`.
[Create a key](https://api-docs.render.com/reference/authentication) in the Render Dashboard.

### Example 1: List Services

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/render/pkg/render"
)

func main() {
	c, err := render.NewClient()
	if err != nil {
		panic(err)
	}

	services, err := c.ListServices(context.Background(), &render.ListServicesParams{Limit: 20})
	if err != nil {
		panic(err)
	}

	for _, s := range services {
		fmt.Println(s.Service.ID, s.Service.Name, s.Service.Type)
	}
}
```

### Example 2: Deploy a Service and Wait for It

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/go-api-libs/render/pkg/render"
)

func main() {
	c, err := render.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	serviceID := "srv-..."

	deploy, err := c.CreateDeploy(ctx, serviceID, render.CreateDeploy{ClearCache: render.ClearCacheClear})
	if err != nil {
		panic(err)
	}

	for {
		d, err := c.RetrieveDeploy(ctx, serviceID, deploy.ID)
		if err != nil {
			panic(err)
		}

		switch d.Status {
		case render.DeployStatusLive:
			fmt.Println("live:", d.ID)
			return
		case render.DeployStatusBuildFailed, render.DeployStatusUpdateFailed, render.DeployStatusCanceled,
			render.DeployStatusPreDeployFailed, render.DeployStatusDeactivated:
			panic(fmt.Sprintf("deploy %s: %s", d.ID, d.Status))
		}

		time.Sleep(5 * time.Second)
	}
}
```

### Example 3: Set an Environment Variable

```go
package main

import (
	"context"

	"github.com/go-api-libs/render/pkg/render"
)

func main() {
	c, err := render.NewClient()
	if err != nil {
		panic(err)
	}

	// a change takes effect with the service's next deploy
	if _, err := c.UpdateEnvVar(context.Background(), "srv-...", "LOG_LEVEL", render.AddUpdateEnvVarInput{
		EnvVarValue: &render.EnvVarValue{Value: "debug"},
	}); err != nil {
		panic(err)
	}
}
```

### Example 4: Errors

An error the API answers is a `*render.APIError`, with Render's message:

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-api-libs/render/pkg/render"
)

func main() {
	c, err := render.NewClient()
	if err != nil {
		panic(err)
	}

	_, err = c.RetrieveService(context.Background(), "srv-unknown")

	var apiErr *render.APIError
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.Message)
	}
}
```

The other operations of the API, such as Postgres, Key Value, environment groups, custom domains, jobs, logs and
metrics, follow the same pattern: see the [Go reference](https://pkg.go.dev/github.com/go-api-libs/render/pkg/render).
