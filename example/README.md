<!--
Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC

SPDX-License-Identifier: MIT
-->

# Unannotated example

The same NodeSpec and UserSpec fields and struct tags as
[example-annotations](../example-annotations/), without any Fabrica comment
annotations. JSON, YAML, and validation struct tags are retained.

The Makefile uses the same `fabrica init`, `fabrica add resources ./structs`,
and `fabrica generate` flow.

## Build

With Fabrica on PATH:

```sh
make generate
```

Or build and use the local checkout:

```sh
(cd ../../fabrica && go build -o bin/fabrica ./cmd/fabrica)
make generate FABRICA_SRC=../../fabrica
```

Outputs:

- `build/example-sqlite/`
- `build/example-postgres/`

Each is a complete generated Go project with a server executable at `bin/server`.
Both use module `github.com/openchami/example` and API group
`example.openchami.org/v1`.

`make generate` builds both backends; `make build` is an alias.
Explicit single-backend targets are `make generate-sqlite` and
`make generate-postgres`. Generation refuses to overwrite an existing output
directory. Run `make clean` to remove the ignored `build/` directory before
regenerating. Previously checked-in outputs outside `build/` are left untouched.

With `FABRICA_SRC` set, generated modules use a local Go module replacement and
the checkout's Go version. Without it, Fabrica is resolved from PATH.
The recipes support Linux and Cygwin with native Windows Go.

## Behavior without annotations

Fabrica discovers both resources from their `*Spec` names, without a resource
marker. Ent uses its default generic storage: Spec and Status are JSON columns
in the shared resources table, rather than dedicated Node and User tables.

There are no annotation-defined unique indexes, immutability rules, database
defaults, or password hashing/redaction. Validation tags still apply.

**Use only dummy credentials:** passwords are stored as supplied in Spec JSON,
not bcrypt-hashed. This is a comparison example, not an authentication service.

## Verification

Generation checks that no dedicated Node/User schemas were emitted and that the
shared Resource schema stores Spec as JSON, builds every package, and creates
the server executable. Rerun the schema checks with:

```sh
make test
```

These are schema-generation and compilation checks, not live database migrations
or HTTP integration tests. No running PostgreSQL server is needed to build.
