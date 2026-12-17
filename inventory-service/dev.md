# inventory-service generation

## SMD compatibility planning

The [compatibility contract](smd-compatibility-contract.md) and
[per-operation matrix](smd-compatibility-matrix.csv) record the SMD API surface,
current service gaps, and validation requirements for the zoo-first migration.
They live outside generated output so regeneration does not remove them.

## Selected Fabrica baseline

The migration baseline uses the Fabrica `test` branch at commit
`1c94e479ccac3d715a90ca7fb2a73d61e720b9c6`, version
`v0.4.16-10-g1c94e47`. A Windows amd64 binary was built and its version and
embedded commit verified with Go 1.27.4; service generation has not yet been
run with it. The existing `bin/fabrica` was preserved because it came from a
different commit.

For Linux generation, build a separate binary from that clean checkout and
select it explicitly, without replacing an existing binary:

```bash
# In the Fabrica checkout:
set -e
test "$(git rev-parse HEAD)" = 1c94e479ccac3d715a90ca7fb2a73d61e720b9c6
test -z "$(git status --porcelain)"
test ! -e bin/fabrica-test-1c94e47
GOTOOLCHAIN=go1.27.4 go build \
  -ldflags "-X main.version=v0.4.16-10-g1c94e47 -X main.commit=1c94e47 -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o bin/fabrica-test-1c94e47 ./cmd/fabrica
bin/fabrica-test-1c94e47 version
```

When generation is authorized, pass both
`FABRICA_SRC=/path/to/fabrica` and
`FABRICA=/path/to/fabrica/bin/fabrica-test-1c94e47` to `make`. The
`FABRICA` override selects the verified binary rather than the older default.
Check the commit and worktree again before generating.

## Generation

The Makefile generates and builds a service from the resource definitions in
[`structs/`](structs). Run it from this directory on Linux:

`ServiceEndpoint` uses a dedicated table with a composite unique index on
`RedfishType` and `RfEndpointID`; both fields are required.

The other generated resources use a required, unique business ID (or `label`
for Group). The source structs also retain the current service's description
fields. Required tags and Ent constraints enforce identity during generated
storage writes; request validation also applies the tags in strict mode.
The current service's JSON-schema validation and schema overrides still need
to be integrated; the generated `Validate` stubs do not implement them.

```bash
make                    # Show usage
make generate           # Generate both SQLite and PostgreSQL
make generate-sqlite    # SQLite: build/inventory-service/
make generate-postgres  # PostgreSQL: build/inventory-service-postgres/
```

Use the individual targets to generate one backend. Generation fails if its
output directory already exists, so remove or move that directory first when
you want to regenerate it.

By default, `fabrica` is found on `PATH`. To use a local Fabrica checkout instead,
set `FABRICA_SRC` to its path. The Makefile requires
`$FABRICA_SRC/bin/fabrica`, adds a Go module replacement for that checkout, and
sets the generated module's Go version to the checkout's version:

```bash
make generate FABRICA_SRC=/path/to/fabrica
make generate-postgres FABRICA_SRC=/path/to/fabrica
```

Go must be installed, and SQLite builds require a C compiler. The generated
project requires Go 1.26.10 or newer. When using Fabrica from `PATH`, set
`GOTOOLCHAIN=go1.26.10` (or a newer version) if the installed Go is older:
the scaffold's initial Go version may not trigger an automatic upgrade during
generation.
