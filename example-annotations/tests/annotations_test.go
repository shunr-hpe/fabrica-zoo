// Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package schema

import (
	"reflect"
	"testing"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

func schemaField(t *testing.T, fields []ent.Field, name string) *field.Descriptor {
	t.Helper()
	for _, f := range fields {
		if d := f.Descriptor(); d.Name == name {
			return d
		}
	}
	t.Fatalf("missing dedicated column %q", name)
	return nil
}

func requireIndex(t *testing.T, indexes []ent.Index, fields []string, name string, unique bool) {
	t.Helper()
	for _, idx := range indexes {
		d := idx.Descriptor()
		if reflect.DeepEqual(d.Fields, fields) && d.StorageKey == name && d.Unique == unique {
			return
		}
	}
	t.Fatalf("missing index fields=%v name=%q unique=%v", fields, name, unique)
}

func TestNodeAnnotations(t *testing.T) {
	fields := (Node{}).Fields()
	if !schemaField(t, fields, "nodeID").Unique {
		t.Error("nodeID must be unique")
	}
	requireIndex(t, (Node{}).Indexes(), []string{"nodeID"}, "idx_node_id", true)
	if got := schemaField(t, fields, "number").Default; got != 0 {
		t.Errorf("number default = %v, want 0", got)
	}
	if !schemaField(t, fields, "somethingOrNothing").Optional {
		t.Error("somethingOrNothing must allow NULL")
	}
}

func TestUserAnnotations(t *testing.T) {
	fields := (User{}).Fields()
	username := schemaField(t, fields, "username")
	if !username.Immutable || !username.Unique || username.Optional {
		t.Error("username must be immutable, unique, and required")
	}
	if !schemaField(t, fields, "email").Unique {
		t.Error("email must be unique")
	}
	for _, name := range []string{"username", "email", "role"} {
		requireIndex(t, (User{}).Indexes(), []string{name}, "", false)
	}
	requireIndex(t, (User{}).Indexes(), []string{"username", "email"}, "idx_user_login", true)

	password := schemaField(t, fields, "password")
	if !password.Sensitive || !password.Immutable || password.Optional {
		t.Error("password must be sensitive, immutable, and required")
	}
	for _, dialect := range []string{"postgres", "mysql"} {
		if got := password.SchemaType[dialect]; got != "varchar(60)" {
			t.Errorf("password schema type for %s = %q, want varchar(60)", dialect, got)
		}
	}
	if got := len((User{}).Hooks()); got != 1 {
		t.Errorf("user hooks = %d, want one password hashing hook", got)
	}
	if got := schemaField(t, fields, "role").Default; got != "user" {
		t.Errorf("role default = %v, want user", got)
	}
	if got := schemaField(t, fields, "active").Default; got != true {
		t.Errorf("active default = %v, want true", got)
	}
	schemaField(t, fields, "fullName")
}
