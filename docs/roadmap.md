# Roadmap

## Recordings

Not recorded yet. `TestRecord` in `pkg/render/record_test.go` (`make record`,
with the key in `RENDER_API_KEY`) works in a sandbox it makes on free plans and
deletes: an environment group, a webhook to `example.com`, a static site built
from Render's public example, a Postgres, a Key Value and a project. Every list
it makes is filtered to the sandbox, so none of the workspace's own resources
are read. It needs a key with read and write scopes for environment groups,
webhooks, services, Postgres, Key Value and projects: the key used first had
read scopes only, and Render answered `insufficient_token_scope`.

Until it is recorded, every type is Render's specification alone.

## The event details union

An event's details are an untagged union of 70 shapes, some of them empty
objects, which the generated type holds as `Object`, `Object2` and so on. The
event's own `type` says which shape its details have; recordings of events will
show whether the union decodes each as it should.
