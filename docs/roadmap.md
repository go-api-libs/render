# Roadmap

## Recordings

The recordings hold reads only: the user, the workspace, its notification
settings, the 404 for an unknown service and Postgres, the 400 for environments
listed without a project, and lists filtered to a name no resource has. The key
at hand reads only, so every type that only an answer about a service, a
deploy, a database or an environment group would show is still Render's
specification alone. A recording that makes a sandbox on free plans and deletes
it, with a key with write scopes, would type the rest; git history holds the
test that recorded the reads, and the one for the sandbox before it.

## The event details union

An event's details are an untagged union of 70 shapes, some of them empty
objects, which the generated type holds as `Object`, `Object2` and so on. The
event's own `type` says which shape its details have; recordings of events will
show whether the union decodes each as it should.
