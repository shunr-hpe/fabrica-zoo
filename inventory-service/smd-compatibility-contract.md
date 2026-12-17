<!--
SPDX-FileCopyrightText: 2026 OpenCHAMI Contributors
SPDX-License-Identifier: MIT
-->

# SMD compatibility contract

Step 1 of the inventory-service migration plan. This is a source-based contract
and gap inventory, not a claim that the current service passes SMD conformance
tests. Implementation starts in the zoo; this document and its matrix live
outside the replaceable generated service.

## Scope and evidence

The [operation matrix](smd-compatibility-matrix.csv) has one row for every
method/path in the union of SMD's OpenAPI and runtime router:

- **133** unique SMD operations: **13 public**, **120 protected**.
- OpenAPI and runtime each contain the same 133 normalized method/path pairs.
  Quoted YAML paths, including locks, are included.
- Current inventory-service registers **50** of those operations; **83** are
  missing. Registration does not mean contract parity.
- It also registers **7 extra methods** not present in the inspected SMD API.
- The zoo-generated baseline has no SMD compatibility routes yet; the coverage
  counts above describe the source inventory-service, not the staging target.
- No endpoints are excluded. No Fabrica changes are required for this
  documentation step; later implementation may reveal generator requirements.

| Family | SMD operations | Current inventory-service registrations |
| --- | ---: | ---: |
| Service health/values | 11 | 2 |
| Components | 22 | 8 |
| Locks/reservations | 13 | 13 |
| RedfishEndpoints | 8 | 5 |
| ComponentEndpoints | 4 | 3 |
| ServiceEndpoints | 5 | 4 |
| EthernetInterfaces/IPAddresses | 10 | 4 |
| Hardware/FRU/history | 17 | 4 |
| Groups | 10 | 4 |
| Memberships | 2 | 2 |
| NodeMaps | 6 | 0 |
| Partitions | 9 | 0 |
| Discovery/status | 3 | 0 |
| SCN subscriptions | 7 | 0 |
| Power maps | 6 | 1 |
| **Total** | **133** | **50** |

Snapshots inspected on 2026-12-16:

| Repository | Branch | HEAD |
| --- | --- | --- |
| SMD | `add-router-to-tavern-tests` | `d734426ba3ee73b794602741defe751da1b89853` |
| inventory-service | `fabrica-annotations` | `133caa6f76d0ff7bd67aa82bc424e96d69690cf7` |
| fabrica-zoo | `inventory-service-gen` | `9c616a335aa3836c1056f3612a71c59bfc3d4e19` |

Primary evidence:

- [SMD OpenAPI](../../smd/api/swagger_v2.yaml),
  [runtime router](../../smd/cmd/smd/routers.go),
  [runtime prefix](../../smd/cmd/smd/main.go),
  [handlers](../../smd/cmd/smd/smd-api.go), and
  [response helpers](../../smd/cmd/smd/response.go).
- [Current compatibility router](../../inventory-service/cmd/server/csm_routes.go),
  [models](../../inventory-service/cmd/server/csm_models.go),
  [lock models](../../inventory-service/cmd/server/csm_lock_models.go),
  [error/response helpers](../../inventory-service/cmd/server/models_generated.go),
  [existing REST tests](../../inventory-service/resttests), and
  [comparison tests](../../inventory-service/tests/pytests).
- [SMD reference tests](../../smd/test/ct/api). These are candidate conformance
  fixtures, not a reason to run disruptive/destructive suites on a shared system.

### Reading the matrix

Paths use the runtime `/hsm/v2` prefix. OpenAPI's
`/apis/smd/hsm/v2` basePath includes an external deployment prefix, not another
set of endpoints. Placeholder names are normalized only when comparing route
identity (`{id}` and `{xname}` match); case and literal path segments are not.
The matrix retains runtime placeholder names and exact OpenAPI parameter names.

Each row records:

- Method, runtime path/access, OpenAPI operation ID, parameters (with body
  schema references), response codes and schema references.
- SMD handler/source location and source response calls/statuses. These are
  static evidence, not an exhaustive dynamic outcome analysis; some handlers
  delegate to the response helpers or shared mutation helpers.
- Current service handler/access and observed success-response calls.
- Family contract, concrete gap notes, future implementation batch, existing
  family test locations, required validation, known client evidence, and
  exclusion status.

`#/definitions/...` refers to the exact definition in the linked SMD OpenAPI;
`array` before a reference means an inline array of that schema. `no schema`
means OpenAPI declares none, not necessarily that runtime emits no body.
No current row is marked certified. Test file references identify existing
family coverage, not proof that each method, filter, error, or side effect is
tested. Several tests explicitly assert existing behavior that differs from SMD.

## Common wire and persistence rules

**G1 - Envelopes and identities.** SMD JSON is flat or uses the particular
collection shape below, never the Fabrica `apiVersion/kind/metadata/spec/status`
envelope. Native generated APIs retain their envelopes and UID paths. Both
surfaces must address the same records: indexed Spec.ID, Group.Label, or the
ServiceEndpoint pair `(RedfishType, RedfishEndpointID)`. Do not reintroduce
`resource_id`. Preserve UID/timestamps on intended upserts.

**G2 - Errors and successful deletions.** SMD uses RFC 7807 problem details for
errors via its response helpers; current inventory-service emits
`{"error": "...", "code": ...}`. Successful ordinary deletions return
`{"code": 0, "message": "..."}` in SMD, not the current `{message, uid}`.
Empty collections for destructive DELETE commonly produce 404; item-not-found
and backend failure must remain distinguishable. Use each row's codes and
runtime evidence, not a universal CRUD response policy.

**G3 - Filters.** Preserve parameter names, repeated-value semantics,
normalization, validation and invalid-input errors. Component collection
filters combine different fields with AND and repeated values with OR.
Do not silently ignore unsupported filters. For other families follow their
specific SMD handlers rather than assuming this combination rule universally.

**G4 - Access and routing.** Use runtime public/protected registration, not
OpenAPI `x-private` (which is not an authentication rule). SMD makes
GET State/Components and GET Inventory/EthernetInterfaces public; the current
service places them in the protected group. SMD strips trailing slashes.
Validate both slash forms, literal subroutes versus parameter routes,
unsupported methods, and `Allow` behavior with authentication enabled.
Changing public/protected classification affects deployment policy and must
be reviewed, not silently inherited from the current service.

**G5 - Empty/no-content results.** SMD response helpers return 204 for nil
objects or absent resource-URI results in some paths, and otherwise preserve
the actual collection shape. Do not equate nil, `null`, `[]`, an empty wrapper,
or a 204 response. Current inventory-service's JSON helper attempts to encode
nil even for no-content responses. Add explicit wire tests instead of relying
on handler call syntax.

**G6 - Source/spec differences.** Both sources are recorded; a mismatch is not
an implicit exclusion or permission to invent behavior. For certification,
use the inspected SMD runtime as the initial behavioral reference and flag
differences for review. In particular:

| Area | OpenAPI | Inspected runtime |
| --- | --- | --- |
| Reservation create/release/remove/renew/check | Many success codes are 202 | Response helpers send 200 |
| Single Component Role/NID PATCH | Success documented as 200 | Shared patch helper sends 204 |
| Hardware POST | Body references a location object | Handler decodes `{Hardware: [...]}`, generates history, sends 200 `{code,message}` |
| Ethernet PATCH and IP-address PATCH | 200 has no response schema | Runtime returns updated interface or IP mapping |
| Ethernet query fields | Mixed-case documented names; no `id` parameter | Filter struct also accepts `id`; JSON matching accepts case variants |
| Hardware collection filter | No `partition` listed | Runtime validates/applies partition filtering |
| Power-map item PUT | 200 Response schema | Runtime returns the PowerMap object |
| SCN item GET/DELETE | Incomplete error codes | Runtime also returns 400/404 |
| Lock schema details | XnameResponse requires code/message although not properties | Runtime uses Counts/Success/Failure; models also expose CreationTime |
| Redfish Query/{xname} | General query description | Runtime handles `all`/`s0`; other xnames return 400 "not yet implemented" |

These are observed discrepancies, not a complete list of every undocumented
error branch. The CSV keeps all declared response codes plus handler evidence
so implementation tests can check the selected contract explicitly.

## Family contracts and concrete gaps

The batch labels below subdivide migration phase 4; they do not authorize
execution or change the earlier regeneration/integration prerequisites.
Stop after each agreed implementation step. Stop immediately for plan review
if any Fabrica project changes become necessary.

### C-service (batch 4a)

- Readiness GET: SMD tests its database connection, returns 200 with code 0
  when healthy and 503 problem details when unhealthy. Current handler always
  returns healthy without checking storage.
- Liveness GET: 204 without a response body.
- Values GET and its eight selectors return objects with capitalized array
  properties (`Arch`, `Class`, `Flag`, `NetType`, `Role`, `SubRole`, `State`,
  `Type`); a selector is not a bare array. All nine values operations are absent.
- These eleven operations are public. Existing readiness/liveness tests are
  insufficient for database failure, enum completeness and authenticated access.

Sources: [SMD health/values handlers](../../smd/cmd/smd/smd-api.go),
[current handlers](../../inventory-service/cmd/server/csm_component_handlers.go),
[current health tests](../../inventory-service/resttests/csm_service_status_test.go).

### C-state (batch 4a)

- GET collection and query operations return `{Components: [flat Component]}`;
  item GET and ByNID GET return a flat Component.
- GET collection supports id, type, state, flag, role, subrole, enabled,
  softwarestatus, subtype, arch, class, nid/range, partition, group and
  stateonly/flagonly/roleonly/nidonly projections. Current collection GET
  ignores query parameters.
- POST Query requires nonempty ComponentIDs in the inspected SMD handler;
  supports full filters/projections and hierarchical xname queries. Current
  handler treats an empty body or missing IDs as "all" and supports only a
  subset of filters. GET Query/{xname} queries descendants as well as requested
  scope in SMD; the current handler is only an exact-ID lookup (with wildcard
  handling for all/s0).
- POST collection and PUT item implement SMD Force/defaulting semantics,
  normalization, NID/role defaults and change notifications; success is 204.
  Current POST unconditionally replaces an existing Spec, returns 201, and
  does not model Force; PUT returns 200 with a Spec instead of 204.
- Single and bulk PATCH operations have field-specific bodies. StateData
  requires State and defaults Flag to OK. BulkNID uses
  `{Components: [{ID, NID}, ...]}`, not the generic ComponentIDs form.
  Current implementation only has BulkStateData; it lacks the full SMD
  validation/notification path.
- DELETE item/collection must preserve SMD result/error contracts and related
  lock cleanup. Collection DELETE, ByNID operations and eleven PATCH variants
  have no registered current implementation.
- Component queries and mutations must account for partitions/groups; an
  accepted but ignored filter is not compatibility.

Sources: [SMD state handlers and shared patch helper](../../smd/cmd/smd/smd-api.go),
[current state handlers](../../inventory-service/cmd/server/csm_component_handlers.go),
[current query tests](../../inventory-service/resttests/csm_component_query_test.go),
[current state tests](../../inventory-service/resttests/csm_component_test.go).

### C-redfish (batch 4b)

- Collection GET returns `{RedfishEndpoints: [...]}`; item GET/PUT/PATCH
  return flat endpoint objects. Collection filters are listed per matrix row.
  Current GET ignores them; PATCH, query GET and collection DELETE are absent.
- POST accepts single and named-array endpoint descriptions in SMD, plus
  OpenCHAMI ingestion variants. Success normally returns 201 URI-array results
  and Location, not the endpoint Spec currently returned by inventory-service.
  No new resources can produce 204 through SMD's URI helper.
- Preserve classic Systems/Managers, schema-version-selected V2 ingestion,
  and PDUInventory routing where supported by the reference deployment.
  Discovery-enabled mode, credentials integration and RediscoverOnUpdate are
  operational behavior, not merely storing the submitted body.
- POST duplicate endpoint xname/FQDN is a 409 conflict. PUT can create or update
  writable portions. PATCH merges supplied fields; body/path contradictions
  and attempted uniqueness violations must be tested.
- DELETE removes child ComponentEndpoints and sets affected Components to
  Empty/OK with notifications; it does not simply delete Component records.
  Validate actual derived-resource lifecycle for classic and V2 ingestion,
  shared MACs, and identity-preserving updates.
- Query/{xname} currently supports all/s0 in SMD; do not silently promise
  arbitrary hierarchical Redfish queries.

Sources: [SMD Redfish handlers/parsers](../../smd/cmd/smd/smd-api.go),
[current Redfish implementation](../../inventory-service/cmd/server/csm_redfish_endpoints.go),
[current V2 tests](../../inventory-service/resttests/csm_redfish_endpoint_v2_test.go).

### C-component-endpoints (batch 4b)

- Collection GET returns `{ComponentEndpoints: [...]}` with filters id,
  redfish_ep, type, redfish_type. Item GET returns a flat endpoint.
- SMD exposes GET/DELETE collection and GET/DELETE item, not POST/PUT.
  Collection DELETE is absent in inventory-service; collection filters are
  ignored. Preserve child/reference cleanup and SMD deletion responses.
- Current POST/PUT are service-specific extensions used by fixtures; preserve
  them unless a separate reviewed decision removes them, but do not count
  them as SMD parity or use them instead of discovery flows.

Sources: [current endpoint handlers](../../inventory-service/cmd/server/csm_component_endpoints.go),
[current tests](../../inventory-service/resttests/csm_component_endpoint_test.go).

### C-service-endpoints (batch 4b)

- Collection and service-type GET return `{ServiceEndpoints: [...]}`; composite
  item GET returns a flat object.
- Collection supports redfish_ep/service filters; the service-type list also
  accepts redfish_ep. Current handlers ignore those query filters.
- Lookup uniqueness is the service type plus endpoint xname; selecting the
  first matching record is not a substitute for the composite constraint.
- SMD has five operations: the three GETs and item/collection DELETE.
  Current collection DELETE is absent; successful deletes use the wrong shape.
  POST collection and PUT composite item are service-specific extras.

Sources: [current service endpoint handlers](../../inventory-service/cmd/server/csm_service_endpoints.go),
[current tests](../../inventory-service/resttests/csm_service_endpoint_test.go).

### C-ethernet (batch 4b)

- Collection GET is a bare array; item GET/PATCH return a flat interface.
  IPAddresses GET is a bare array of `{IPAddress, Network?}` mappings.
- SMD V2 interfaces include Description, MACAddress, ComponentID, Type,
  LastUpdate and IPAddresses. ID is normalized from MAC, not an independently
  supplied arbitrary key. The zoo structs currently omit Description.
- POST returns 201 `{URI: ...}` and Location; current POST returns the Spec
  and checks the supplied ID instead of performing SMD's MAC-derived creation.
- PATCH merges only supplied Description/ComponentID/IPAddresses; omission
  differs from clearing a value. LastUpdate behavior must match the runtime.
  Existing PUT does not substitute for the missing PATCH.
- Match MAC/IP/network/component/type/time filters (including runtime id),
  normalization, duplicate-MAC 409 and IP mapping validation/conflicts.
  Current collection GET ignores query filters.
- Collection DELETE and all four IP-address subresource operations are absent.
  Collection GET must also move to the appropriate public access boundary
  after review of the authentication difference.

Sources: [SMD V2 model/normalization](../../smd/pkg/sm/compethinterfaces.go),
[current implementation](../../inventory-service/cmd/server/csm_ethernet_interfaces.go),
[current tests](../../inventory-service/resttests/csm_ethernet_interface_test.go).

### C-hardware (batch 4c)

- Hardware collection GET and HardwareByFRU collection GET are bare arrays.
  Item GET returns flat location or FRU data. The existing Hardware GET
  collection already returns an array; do not change it into a wrapper.
- Location and FRU filters, partition filtering and query parents/children/
  type/format behavior are distinct contracts, not UID lookups.
- Runtime POST decodes `{Hardware: [...]}`, inserts/updates location inventory,
  generates history and returns 200 `{code:0,message}`. Current POST returns
  201 echoing the wrapper and does not provide SMD history/FRU behavior.
- Hardware/Query/{xname} returns SystemHWInventory with the requested layout.
  HardwareByFRU, query, collection DELETE and all history operations are absent.
- History item responses use `{ID,History:[...]}`; collection responses use
  `{Components:[{ID,History:[...]}]}`. Events carry ID, FRUID, Timestamp,
  EventType. Filter by eventtype/starttime/endtime and location/FRUID as listed.
  Retain distinct identity for location, FRU and event records.
- HardwareByFRU/History has GET but no DELETE collection in this snapshot.
  Do not invent a missing operation from naming symmetry.

Sources: [SMD hardware/history handlers](../../smd/cmd/smd/smd-api.go),
[history model](../../smd/pkg/sm/hwinvhist.go),
[current hardware implementation](../../inventory-service/cmd/server/csm_hardware_handlers.go).

### C-groups and C-memberships (batch 4d)

- Group collection GET is an array; item GET is flat; labels GET is a string
  array. Group includes label, description, exclusiveGroup, tags and
  members `{ids:[...]}`. Restore fields missing from the generated inputs.
- POST returns URI-array results with Location/201 (or 204 if no URI); current
  implementation returns the submitted group. PATCH item returns 204, not a
  replacement PUT. Labels and member subresources are missing.
- Members GET returns `{ids:[...]}`; POST adds one `{id:...}`, PUT replaces
  an `{ids:[...]}` list, DELETE removes one xname. Enforce normalization,
  exclusivity and 409 conflicts, including across simultaneous requests.
- Group/tag collection filters and partition-scoped reads are not implemented
  by current group handlers.
- Membership collection is an array of `{id,groupLabels,partitionName}`.
  SMD derives it from Components with component filters; current service
  derives it from ComponentEndpoints/groups, ignores query filters and has
  no partition model. The same xname can therefore produce different results.

Sources: [SMD group/partition/membership models](../../smd/pkg/sm/groups.go),
[current group handlers](../../inventory-service/cmd/server/csm_groups.go),
[current membership handlers](../../inventory-service/cmd/server/csm_membership.go).

### C-locks (batch 4a)

- Status GET/POST return `{Components:[...],NotFound?:[...]}`; entries include
  ID, Locked, Reserved, ReservationDisabled and optional CreationTime/
  ExpirationTime. Current output uses CreatedTime rather than CreationTime.
- Administrative updates/release/remove/renew use Counts, Success.ComponentIDs
  and Failure; reservation create/check use Success/Failure arrays of
  key-bearing records. Match omitted key/time fields as well as reason codes.
- All 13 operations are registered, but full filter, response and concurrency
  contracts are not established by that fact.
- Current implementation rejects partition filtering and lacks parts of the
  SMD filter set. GET status ignores locked/reserved/reservationDisabled.
  Current processing-model handling treats anything except flexible as rigid;
  SMD rejects unknown processing models.
- Service reservation create/renew require duration >0 and <=15 minutes.
  Current helper clamps invalid values instead of matching SMD validation.
- Preserve rigid all-or-nothing versus flexible per-target results, key
  checking/normalization, administrative versus service expiry, renewal,
  deputy-key checks, cleanup and concurrent ownership constraints.
- Runtime reservation response helpers send 200, even where OpenAPI says
  202. Current renewal result shape and key-returning checks require explicit
  comparison against the SMD models, not just status-code tests.

Sources: [SMD lock models/validation](../../smd/pkg/sm/complocks.go),
[SMD response helpers](../../smd/cmd/smd/response.go),
[current lock handlers](../../inventory-service/cmd/server/csm_lock_handlers.go),
[current tests](../../inventory-service/resttests/csm_lock_test.go).

### C-nodemaps and C-partitions (batch 4d)

- All six NodeMaps and nine partition operations are absent.
- NodeMaps use `{NodeMaps:[...]}` collections and flat item objects keyed by
  xname, with defaults applied when Components are created/discovered. Preserve
  NID conflict/normalization rules, not just standalone storage.
- Partitions use bare-array collections, flat items, names string arrays and
  `{ids:[...]}` members. Membership is non-overlapping, unlike ordinary groups.
  Item update is PATCH/204; there is no partition member-list PUT in this
  snapshot. POST member adds one id; DELETE removes one.
- Carry partition constraints into group/membership/component/hardware queries
  and lock targeting; adding routes alone cannot satisfy these dependencies.

Sources: [SMD handlers](../../smd/cmd/smd/smd-api.go),
[partition models](../../smd/pkg/sm/groups.go),
[SMD NodeMap tests](../../smd/test/ct/api/3-disruptive/test_nodemaps.tavern.yaml),
[SMD partition tests](../../smd/test/ct/api/3-disruptive/test_partitions.tavern.yaml).

### C-discovery and C-subscriptions (batch 4e)

- All three discovery/status operations and seven SCN operations are absent.
- POST Discover has an optional DiscoverInput selection and starts real
  discovery work; runtime returns URI-array results (or 204 for no URIs).
  DiscoveryStatus collection is an array and item access uses its status ID,
  not a component xname.
- SCN CRUD uses subscriber identity/callback URL and validated triggers;
  PATCH has operation-specific trigger semantics. POST/GET are 200 responses;
  PUT/PATCH are 204; delete returns the SMD success message format.
- Creating subscriptions must connect to actual notifications on relevant
  component state/role/enabled/software-status changes, not merely persist
  unused callback URLs. Clarify external discovery/credential/eventing
  prerequisites before implementation and verify callbacks in isolation.

Sources: [SMD discovery/SCN handlers](../../smd/cmd/smd/smd-api.go),
[SCN reference tests](../../smd/test/ct/api/4-destructive-initial/test_state_change_notifications.tavern.yaml).

### C-powermaps (batch 4c)

- Six operations: GET/POST/DELETE collection and GET/PUT/DELETE item.
  Collection GET/POST uses a bare array; item data is `{id,poweredBy:[...]}`.
- Current GET collection always returns `[]`; it has no persisted map behavior.
  This supports a limited power-control read but is not full parity.
- POST upserts a map array; PUT item returns the updated map in runtime;
  deletions use code/message and appropriate missing-resource errors.

Sources: [SMD power-map handlers](../../smd/cmd/smd/smd-api.go),
[current empty-map handler](../../inventory-service/cmd/server/csm_component_handlers.go).

## Current service-specific methods

These seven registered methods have no SMD method/path counterpart in this
snapshot. Keep them explicitly classified, not silently removed during a port.
Their continued release exposure is a separate review decision.

| Method | Path after `/hsm/v2` | Existing purpose |
| --- | --- | --- |
| POST | `/Inventory/ComponentEndpoints` | Direct fixture/custom creation |
| PUT | `/Inventory/ComponentEndpoints/{id}` | Direct custom replacement |
| POST | `/Inventory/ServiceEndpoints` | Direct fixture/custom creation |
| PUT | `/Inventory/ServiceEndpoints/{type}/RedfishEndpoints/{id}` | Direct composite replacement |
| PUT | `/Inventory/EthernetInterfaces/{id}` | Current replacement API, not SMD PATCH |
| PUT | `/Inventory/Hardware/{id}` | Current replacement API |
| PUT | `/groups/{group_label}` | Current replacement API, not SMD PATCH |

## Clients, test evidence and acceptance

Known local client evidence (not an exhaustive external dependency inventory):

- [boot-service HSM client](../../boot-service/pkg/clients/hsm/client.go):
  GET readiness, Components collection/item, EthernetInterfaces collection,
  and memberships collection/item. The collection membership request uses
  `type=node`, so ignored filters can affect boot behavior.
- [power-control HSM client](../../power-control/internal/hsm/state_manager.go):
  GET liveness, GET ComponentEndpoints with repeated ids, POST Components/Query,
  PATCH BulkStateData, GET powermaps; reservation lifecycle is exercised through
  its reservation library. Its endpoint constants and reservation workflow
  identify the create/check/release/renew compatibility dependency.
- [inventory comparison fixtures](../../inventory-service/tests/pytests) and
  [REST tests](../../inventory-service/resttests) exercise additional write
  paths. They are test consumers, not proof of external production usage.
- Other matrix rows explicitly say that no production caller was identified
  in this bounded inspection; absence of evidence is not permission to exclude.

Acceptance for every row in the matrix:

1. Assert exact method/path, required body/keys, JSON case, wrappers/arrays,
   nil/empty handling, success/error codes, headers and RFC 7807 fields.
2. Exercise each documented/runtime filter, invalid values, repeat handling,
   missing resource, backend failure, normalization and uniqueness.
3. For mutations, assert merge/upsert/Force behavior, omitted-versus-zero fields,
   metadata preservation, transaction/concurrency behavior and family-specific
   discovery/reference/history/notification side effects.
4. Verify the public/protected boundary with auth enabled and both trailing
   slash forms; authorization policy paths must match runtime registration.
5. Write/read/update/delete across SMD and native APIs against one datastore;
   native generated handlers must continue to use generated storage directly.
6. Add focused tests to the ported existing suites. Correct tests that enshrine
   incompatible behavior rather than treating those assertions as the SMD spec.

Existing family tests, source locations and required additions are recorded in
each CSV row. No suites were executed during this documentation-only step, and
no runtime certification, database migration or generated build is claimed.

## Step-1 completion and review gate

Every inspected SMD method/path is represented, all seven current extras are
identified, source/spec discrepancies are explicit, and no exclusions are
proposed. The matrix is the checklist for later implementation, not a request
to implement all rows in the next step.

**Stop here for review and commit.** Do not begin phase 2 until authorized.
The exact SMD release to certify, access-policy differences, and deliberate
extensions remain release decisions; this contract is pinned to the snapshot
above so they do not silently alter the work.
