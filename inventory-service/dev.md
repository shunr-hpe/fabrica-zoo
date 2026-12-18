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
embedded commit verified with Go 1.27.4. The existing `bin/fabrica` was
preserved because it came from a different commit.

The SQLite and PostgreSQL projects were generated and built with this binary
on Windows using Go 1.27.4 and a session-local C compiler. An isolated SQLite
startup and native endpoint smoke test passed; PostgreSQL was built but not
connected to a database. Both outputs are ignored under `build/`. The SQLite
output was regenerated on Windows with the selected binary and promoted to
`gen/inventory-service`; its relative local Fabrica module replacement is for
development only and must be resolved before release.
The selected commit is not available from the public Go module proxy as of
2026-12-17. Publishing it or selecting a published compatible revision and
verifying a clean, replacement-free build remain release prerequisites.

### Generated baseline verification

Both generated projects contain direct `internal/storage` calls and dedicated
Ent adapters and schemas for all seven native resource kinds; their handlers
do not dispatch through `plugins.Store`. Both are stamped with the selected
Fabrica version above. No native Lock API was generated.

An isolated in-memory SQLite test exercised the generated server and client
for both projects: create, list, and get by UID for all seven kinds; and
Component spec round-trip, update, patch, status update, required identity,
and deletion. The serialized OpenAPI document loaded and validated, with
the expected native CRUD and status paths for all seven kinds. This test used
a temporary pure-Go SQLite driver and did not connect to PostgreSQL; it is
not PostgreSQL runtime certification or SMD compatibility testing.

The in-memory result of `GenerateOpenAPISpec().Validate(...)` failed on an
unresolved schema reference before serialization, although the serialized
document loaded and validated successfully. The HTTP handler serializes the
document; consumers validating the in-memory Go object should resolve its
references first.

The promoted SQLite fixture and regenerated PostgreSQL project passed
`go test ./...` (there are no generated test files). An isolated SQLite
startup check exercised the seven native collections and Component
create/patch/get/delete. PostgreSQL was not connected to a database, and
Linux regeneration was not tested. The previous fixture and build outputs
were preserved under ignored `build/*-step26-previous` directories.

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

### Service-owned overlay

The [overlay](build-parts/overlay) preserves custom files outside the
replaceable generated project. Generation applies it to each new backend
before building. To apply it to the checked-in fixture without regenerating:

```bash
make apply-overlay
```

Set `OVERLAY_TARGET` to apply it to another generated inventory-service
project. The overlay is idempotent and refuses to overwrite different
existing files or follow conflicting symlinks.

The first overlay contains the current service's default and CSM JSON schemas
and custom schema loader. The loader is not yet wired into server startup and
the generated `Validate` methods remain stubs; these assets do not yet enable
JSON-schema validation. Integration and the remaining compatibility sources
and tests are subsequent migration steps.

By default, `fabrica` is found on `PATH`. To use a local Fabrica checkout,
set `FABRICA_SRC` to its path. This adds a local Go module replacement and
sets the generated module's Go version to the checkout's version. The default
binary is `$FABRICA_SRC/bin/fabrica`; set `FABRICA` explicitly to select a
different binary built from the same checkout:

```bash
make generate FABRICA_SRC=/path/to/fabrica \
  FABRICA=/path/to/fabrica/bin/fabrica-test-1c94e47 \
  FABRICA_MODULE_REPLACE=../../../../fabrica
```

The relative replacement in this example assumes the `fabrica` and
`fabrica-zoo` checkouts are siblings. It is relative to each generated project
directory, and works for both `build/inventory-service` and its promoted
`gen/inventory-service` copy. Adjust it for other checkout layouts; generation
checks that it points to `FABRICA_SRC`. Without this option, the generated
module contains an absolute local path. Neither form is suitable for release.

The selected Fabrica checkout and generated projects require Go 1.27.4.
Set `GOTOOLCHAIN=go1.27.4` if the installed Go is older: the scaffold's
initial Go version may not trigger an automatic upgrade during generation.
SQLite builds require CGO and a C compiler. For a Windows-hosted Go toolchain,
the generation target explicitly enables CGO for the SQLite build. Linux and
other hosts, and all PostgreSQL builds, retain the caller's CGO setting or Go's
default. The generated GoReleaser configuration disables CGO and is not
suitable for releasing the SQLite service; release and CI configuration must
be reconciled with the current service before use.
