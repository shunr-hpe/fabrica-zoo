package storage

import (
	"context"
	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	"fmt"

	"github.com/openchami/inventory-service/internal/storage/ent"
	"github.com/openchami/inventory-service/internal/storage/ent/label"
	entresource "github.com/openchami/inventory-service/internal/storage/ent/resource"

	v1 "github.com/openchami/inventory-service/apis/inventory-service.openchami.org/v1"
)

// ensureEntClient verifies the ent client has been initialized
func ensureEntClient() {
	if entClient == nil {
		panic("ent client not initialized: call SetEntClient in main.go before using storage")
	}
}

// QueryResources returns a generic query builder for a given kind
func QueryResources(ctx context.Context, kind string) *ent.ResourceQuery {
	ensureEntClient()
	switch kind {
	case "Component":
		panic("Component uses dedicated storage; use Querycomponents")
	case "ComponentEndpoint":
		panic("ComponentEndpoint uses dedicated storage; use Querycomponentendpoints")
	case "EthernetInterface":
		panic("EthernetInterface uses dedicated storage; use Queryethernetinterfaces")
	case "Group":
		panic("Group uses dedicated storage; use Querygroups")
	case "Hardware":
		panic("Hardware uses dedicated storage; use Queryhardwares")
	case "RedfishEndpoint":
		panic("RedfishEndpoint uses dedicated storage; use Queryredfishendpoints")
	case "ServiceEndpoint":
		panic("ServiceEndpoint uses dedicated storage; use Queryserviceendpoints")
	}

	return entClient.Resource.Query().
		Where(entresource.KindEQ(kind))
}

// QueryResourcesByLabels queries resources by kind and exact-match labels
func QueryResourcesByLabels(ctx context.Context, kind string, labels map[string]string) (*ent.ResourceQuery, error) {
	ensureEntClient()
	switch kind {
	case "Component":
		return nil, fmt.Errorf("Component uses dedicated storage; use QuerycomponentsByLabels")
	case "ComponentEndpoint":
		return nil, fmt.Errorf("ComponentEndpoint uses dedicated storage; use QuerycomponentendpointsByLabels")
	case "EthernetInterface":
		return nil, fmt.Errorf("EthernetInterface uses dedicated storage; use QueryethernetinterfacesByLabels")
	case "Group":
		return nil, fmt.Errorf("Group uses dedicated storage; use QuerygroupsByLabels")
	case "Hardware":
		return nil, fmt.Errorf("Hardware uses dedicated storage; use QueryhardwaresByLabels")
	case "RedfishEndpoint":
		return nil, fmt.Errorf("RedfishEndpoint uses dedicated storage; use QueryredfishendpointsByLabels")
	case "ServiceEndpoint":
		return nil, fmt.Errorf("ServiceEndpoint uses dedicated storage; use QueryserviceendpointsByLabels")
	}

	q := entClient.Resource.Query().Where(entresource.KindEQ(kind))
	for k, v := range labels {
		q = q.Where(entresource.HasLabelsWith(
			label.KeyEQ(k),
			label.ValueEQ(v),
		))
	}
	return q, nil
}

// Querycomponents returns the dedicated Component query builder.
// Like the generic builder, this panics when storage is unavailable.
func Querycomponents(ctx context.Context) *ent.ComponentQuery {
	ensureEntClient()
	if err := checkComponentLayout(ctx, entClient); err != nil {
		panic(err)
	}
	return entClient.Component.Query()
}

func QuerycomponentsByLabels(ctx context.Context, labels map[string]string) (*ent.ComponentQuery, error) {
	if err := checkComponentLayout(ctx, entClient); err != nil {
		return nil, err
	}
	q := entClient.Component.Query()
	for k, v := range labels {
		q = q.Where(func(s *sql.Selector) {
			s.Where(sqljson.ValueEQ(s.C("envelope"), v, sqljson.Path("metadata", "labels", k)))
		})
	}
	return q, nil
}

func GetComponentByUID(ctx context.Context, uid string) (*v1.Component, error) {
	return LoadComponent(ctx, uid)
}

func ListcomponentsByLabels(ctx context.Context, labels map[string]string) ([]*v1.Component, error) {
	q, err := QuerycomponentsByLabels(ctx, labels)
	if err != nil {
		return nil, err
	}
	entities, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.Component, 0, len(entities))
	for _, entity := range entities {
		value, err := FromEntComponent(ctx, entity)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// Querycomponentendpoints returns the dedicated ComponentEndpoint query builder.
// Like the generic builder, this panics when storage is unavailable.
func Querycomponentendpoints(ctx context.Context) *ent.ComponentEndpointQuery {
	ensureEntClient()
	if err := checkComponentEndpointLayout(ctx, entClient); err != nil {
		panic(err)
	}
	return entClient.ComponentEndpoint.Query()
}

func QuerycomponentendpointsByLabels(ctx context.Context, labels map[string]string) (*ent.ComponentEndpointQuery, error) {
	if err := checkComponentEndpointLayout(ctx, entClient); err != nil {
		return nil, err
	}
	q := entClient.ComponentEndpoint.Query()
	for k, v := range labels {
		q = q.Where(func(s *sql.Selector) {
			s.Where(sqljson.ValueEQ(s.C("envelope"), v, sqljson.Path("metadata", "labels", k)))
		})
	}
	return q, nil
}

func GetComponentEndpointByUID(ctx context.Context, uid string) (*v1.ComponentEndpoint, error) {
	return LoadComponentEndpoint(ctx, uid)
}

func ListcomponentendpointsByLabels(ctx context.Context, labels map[string]string) ([]*v1.ComponentEndpoint, error) {
	q, err := QuerycomponentendpointsByLabels(ctx, labels)
	if err != nil {
		return nil, err
	}
	entities, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.ComponentEndpoint, 0, len(entities))
	for _, entity := range entities {
		value, err := FromEntComponentEndpoint(ctx, entity)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// Queryethernetinterfaces returns the dedicated EthernetInterface query builder.
// Like the generic builder, this panics when storage is unavailable.
func Queryethernetinterfaces(ctx context.Context) *ent.EthernetInterfaceQuery {
	ensureEntClient()
	if err := checkEthernetInterfaceLayout(ctx, entClient); err != nil {
		panic(err)
	}
	return entClient.EthernetInterface.Query()
}

func QueryethernetinterfacesByLabels(ctx context.Context, labels map[string]string) (*ent.EthernetInterfaceQuery, error) {
	if err := checkEthernetInterfaceLayout(ctx, entClient); err != nil {
		return nil, err
	}
	q := entClient.EthernetInterface.Query()
	for k, v := range labels {
		q = q.Where(func(s *sql.Selector) {
			s.Where(sqljson.ValueEQ(s.C("envelope"), v, sqljson.Path("metadata", "labels", k)))
		})
	}
	return q, nil
}

func GetEthernetInterfaceByUID(ctx context.Context, uid string) (*v1.EthernetInterface, error) {
	return LoadEthernetInterface(ctx, uid)
}

func ListethernetinterfacesByLabels(ctx context.Context, labels map[string]string) ([]*v1.EthernetInterface, error) {
	q, err := QueryethernetinterfacesByLabels(ctx, labels)
	if err != nil {
		return nil, err
	}
	entities, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.EthernetInterface, 0, len(entities))
	for _, entity := range entities {
		value, err := FromEntEthernetInterface(ctx, entity)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// Querygroups returns the dedicated Group query builder.
// Like the generic builder, this panics when storage is unavailable.
func Querygroups(ctx context.Context) *ent.GroupQuery {
	ensureEntClient()
	if err := checkGroupLayout(ctx, entClient); err != nil {
		panic(err)
	}
	return entClient.Group.Query()
}

func QuerygroupsByLabels(ctx context.Context, labels map[string]string) (*ent.GroupQuery, error) {
	if err := checkGroupLayout(ctx, entClient); err != nil {
		return nil, err
	}
	q := entClient.Group.Query()
	for k, v := range labels {
		q = q.Where(func(s *sql.Selector) {
			s.Where(sqljson.ValueEQ(s.C("envelope"), v, sqljson.Path("metadata", "labels", k)))
		})
	}
	return q, nil
}

func GetGroupByUID(ctx context.Context, uid string) (*v1.Group, error) { return LoadGroup(ctx, uid) }

func ListgroupsByLabels(ctx context.Context, labels map[string]string) ([]*v1.Group, error) {
	q, err := QuerygroupsByLabels(ctx, labels)
	if err != nil {
		return nil, err
	}
	entities, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.Group, 0, len(entities))
	for _, entity := range entities {
		value, err := FromEntGroup(ctx, entity)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// Queryhardwares returns the dedicated Hardware query builder.
// Like the generic builder, this panics when storage is unavailable.
func Queryhardwares(ctx context.Context) *ent.HardwareQuery {
	ensureEntClient()
	if err := checkHardwareLayout(ctx, entClient); err != nil {
		panic(err)
	}
	return entClient.Hardware.Query()
}

func QueryhardwaresByLabels(ctx context.Context, labels map[string]string) (*ent.HardwareQuery, error) {
	if err := checkHardwareLayout(ctx, entClient); err != nil {
		return nil, err
	}
	q := entClient.Hardware.Query()
	for k, v := range labels {
		q = q.Where(func(s *sql.Selector) {
			s.Where(sqljson.ValueEQ(s.C("envelope"), v, sqljson.Path("metadata", "labels", k)))
		})
	}
	return q, nil
}

func GetHardwareByUID(ctx context.Context, uid string) (*v1.Hardware, error) {
	return LoadHardware(ctx, uid)
}

func ListhardwaresByLabels(ctx context.Context, labels map[string]string) ([]*v1.Hardware, error) {
	q, err := QueryhardwaresByLabels(ctx, labels)
	if err != nil {
		return nil, err
	}
	entities, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.Hardware, 0, len(entities))
	for _, entity := range entities {
		value, err := FromEntHardware(ctx, entity)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// Queryredfishendpoints returns the dedicated RedfishEndpoint query builder.
// Like the generic builder, this panics when storage is unavailable.
func Queryredfishendpoints(ctx context.Context) *ent.RedfishEndpointQuery {
	ensureEntClient()
	if err := checkRedfishEndpointLayout(ctx, entClient); err != nil {
		panic(err)
	}
	return entClient.RedfishEndpoint.Query()
}

func QueryredfishendpointsByLabels(ctx context.Context, labels map[string]string) (*ent.RedfishEndpointQuery, error) {
	if err := checkRedfishEndpointLayout(ctx, entClient); err != nil {
		return nil, err
	}
	q := entClient.RedfishEndpoint.Query()
	for k, v := range labels {
		q = q.Where(func(s *sql.Selector) {
			s.Where(sqljson.ValueEQ(s.C("envelope"), v, sqljson.Path("metadata", "labels", k)))
		})
	}
	return q, nil
}

func GetRedfishEndpointByUID(ctx context.Context, uid string) (*v1.RedfishEndpoint, error) {
	return LoadRedfishEndpoint(ctx, uid)
}

func ListredfishendpointsByLabels(ctx context.Context, labels map[string]string) ([]*v1.RedfishEndpoint, error) {
	q, err := QueryredfishendpointsByLabels(ctx, labels)
	if err != nil {
		return nil, err
	}
	entities, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.RedfishEndpoint, 0, len(entities))
	for _, entity := range entities {
		value, err := FromEntRedfishEndpoint(ctx, entity)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// Queryserviceendpoints returns the dedicated ServiceEndpoint query builder.
// Like the generic builder, this panics when storage is unavailable.
func Queryserviceendpoints(ctx context.Context) *ent.ServiceEndpointQuery {
	ensureEntClient()
	if err := checkServiceEndpointLayout(ctx, entClient); err != nil {
		panic(err)
	}
	return entClient.ServiceEndpoint.Query()
}

func QueryserviceendpointsByLabels(ctx context.Context, labels map[string]string) (*ent.ServiceEndpointQuery, error) {
	if err := checkServiceEndpointLayout(ctx, entClient); err != nil {
		return nil, err
	}
	q := entClient.ServiceEndpoint.Query()
	for k, v := range labels {
		q = q.Where(func(s *sql.Selector) {
			s.Where(sqljson.ValueEQ(s.C("envelope"), v, sqljson.Path("metadata", "labels", k)))
		})
	}
	return q, nil
}

func GetServiceEndpointByUID(ctx context.Context, uid string) (*v1.ServiceEndpoint, error) {
	return LoadServiceEndpoint(ctx, uid)
}

func ListserviceendpointsByLabels(ctx context.Context, labels map[string]string) ([]*v1.ServiceEndpoint, error) {
	q, err := QueryserviceendpointsByLabels(ctx, labels)
	if err != nil {
		return nil, err
	}
	entities, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.ServiceEndpoint, 0, len(entities))
	for _, entity := range entities {
		value, err := FromEntServiceEndpoint(ctx, entity)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}
