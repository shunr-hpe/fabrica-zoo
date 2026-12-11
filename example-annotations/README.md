<!--
Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC

SPDX-License-Identifier: MIT
-->

# Annotation example

Two resources, based on the zoo's NodeSpec and UserSpec, built for SQLite and
PostgreSQL using `fabrica init`, `fabrica add resources ./structs`, and
`fabrica generate`. The Makefile follows the inventory-service generation flow.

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

- `build/example-annotations-sqlite/`
- `build/example-annotations-postgres/`

Each output is a complete generated Go project with a server executable at
`bin/server`.
Both use module `github.com/openchami/example-annotations` and API group
`example-annotations.openchami.org/v1`.

`make generate` builds both backends; `make build` is an alias.
Explicit single-backend targets are `make generate-sqlite` and
`make generate-postgres`. Generation refuses to overwrite an existing output
directory. Run `make clean` to remove the ignored `build/` directory before
regenerating. Previously checked-in outputs outside `build/` are left untouched.

With `FABRICA_SRC` set, the generated modules use a local Go module replacement
and the checkout's Go version. Without it, Fabrica is resolved from PATH.
The recipes support Linux and Cygwin with native Windows Go.

## Supported annotations used here

All annotations in [the source structs](structs/) are emitted by the current
dedicated Ent backend and work with both database selections:

| Annotation | Exercise |
| --- | --- |
| `resource`, `storage=dedicated` | Separate Node and User tables |
| `field:unique` | Node ID, username, email |
| `field:index=btree:unique:name=idx_node_id` | Named single-column unique index |
| `field:index` | Username, email, role B-tree indexes |
| `index:fields=Username,Email:name=idx_user_login:unique:type=btree` | Composite unique index |
| `field:immutable` | Username and password |
| `field:storage=hashed:bcrypt:cost=12` | Password hash column and hashing hook |
| `field:sensitive` | Ent password redaction |
| `field:default=0`, `field:default=user`, `field:default=true` | Integer, string, boolean defaults |
| `field:nullable` | Optional Node string column |

Differences from the original examples:

- The original Node resource-level index names just `ID`. Fabrica requires
  resource-level composite indexes to name at least two fields, so this example
  uses a field-level unique index instead.
- Node's Go field remains `ID`, but its JSON/YAML name is `nodeID`: `id` collides
  with Ent's built-in primary key.
- No assertion is made that unannotated `FullName` stays exclusively in JSON.
  The current dedicated generator also emits a column for unannotated fields.

Relations and migration restrictions are not exercised: they are parsed intent,
not emitted/enforced features. Argon2 and encrypted storage are rejected by the
current dedicated generator. Only B-tree indexes are used for SQLite portability.

## Verification

Every generation runs the focused [schema tests](tests/annotations_test.go),
builds every package, and creates the server binary. The tests inspect actual Ent
field/index descriptors for every annotation used above. To rerun them:

```sh
make test
```

This checks schema generation and compilation, not a live PostgreSQL migration
or end-to-end HTTP behavior; no database server is needed to build either variant.
