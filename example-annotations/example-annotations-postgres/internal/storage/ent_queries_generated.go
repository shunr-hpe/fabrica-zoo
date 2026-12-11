package storage

import (
	"context"
	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	"fmt"

	"github.com/openchami/example-annotations/internal/storage/ent"
	"github.com/openchami/example-annotations/internal/storage/ent/label"
	entresource "github.com/openchami/example-annotations/internal/storage/ent/resource"

	v1 "github.com/openchami/example-annotations/apis/example-annotations.openchami.org/v1"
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
	case "Node":
		panic("Node uses dedicated storage; use Querynodes")
	case "User":
		panic("User uses dedicated storage; use Queryusers")
	}

	return entClient.Resource.Query().
		Where(entresource.KindEQ(kind))
}

// QueryResourcesByLabels queries resources by kind and exact-match labels
func QueryResourcesByLabels(ctx context.Context, kind string, labels map[string]string) (*ent.ResourceQuery, error) {
	ensureEntClient()
	switch kind {
	case "Node":
		return nil, fmt.Errorf("Node uses dedicated storage; use QuerynodesByLabels")
	case "User":
		return nil, fmt.Errorf("User uses dedicated storage; use QueryusersByLabels")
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

// Querynodes returns the dedicated Node query builder.
// Like the generic builder, this panics when storage is unavailable.
func Querynodes(ctx context.Context) *ent.NodeQuery {
	ensureEntClient()
	if err := checkNodeLayout(ctx, entClient); err != nil {
		panic(err)
	}
	return entClient.Node.Query()
}

func QuerynodesByLabels(ctx context.Context, labels map[string]string) (*ent.NodeQuery, error) {
	if err := checkNodeLayout(ctx, entClient); err != nil {
		return nil, err
	}
	q := entClient.Node.Query()
	for k, v := range labels {
		q = q.Where(func(s *sql.Selector) {
			s.Where(sqljson.ValueEQ(s.C("envelope"), v, sqljson.Path("metadata", "labels", k)))
		})
	}
	return q, nil
}

func GetNodeByUID(ctx context.Context, uid string) (*v1.Node, error) { return LoadNode(ctx, uid) }

func ListnodesByLabels(ctx context.Context, labels map[string]string) ([]*v1.Node, error) {
	q, err := QuerynodesByLabels(ctx, labels)
	if err != nil {
		return nil, err
	}
	entities, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.Node, 0, len(entities))
	for _, entity := range entities {
		value, err := FromEntNode(ctx, entity)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// Queryusers returns the dedicated User query builder.
// Like the generic builder, this panics when storage is unavailable.
func Queryusers(ctx context.Context) *ent.UserQuery {
	ensureEntClient()
	if err := checkUserLayout(ctx, entClient); err != nil {
		panic(err)
	}
	return entClient.User.Query()
}

func QueryusersByLabels(ctx context.Context, labels map[string]string) (*ent.UserQuery, error) {
	if err := checkUserLayout(ctx, entClient); err != nil {
		return nil, err
	}
	q := entClient.User.Query()
	for k, v := range labels {
		q = q.Where(func(s *sql.Selector) {
			s.Where(sqljson.ValueEQ(s.C("envelope"), v, sqljson.Path("metadata", "labels", k)))
		})
	}
	return q, nil
}

func GetUserByUID(ctx context.Context, uid string) (*v1.User, error) { return LoadUser(ctx, uid) }

func ListusersByLabels(ctx context.Context, labels map[string]string) ([]*v1.User, error) {
	q, err := QueryusersByLabels(ctx, labels)
	if err != nil {
		return nil, err
	}
	entities, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.User, 0, len(entities))
	for _, entity := range entities {
		value, err := FromEntUser(ctx, entity)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}
