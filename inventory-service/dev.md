# inventory-service generation

## SMD compatibility planning

The [compatibility contract](smd-compatibility-contract.md) and
[per-operation matrix](smd-compatibility-matrix.csv) record the SMD API surface,
current service gaps, and validation requirements for the zoo-first migration.
They live outside generated output so regeneration does not remove them.

## Generation

The Makefile generates and builds a service from the resource definitions in
[`structs/`](structs). Run it from this directory on Linux:

`ServiceEndpoint` uses a dedicated table with a composite unique index on
`RedfishType` and `RfEndpointID`; both fields are required.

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
