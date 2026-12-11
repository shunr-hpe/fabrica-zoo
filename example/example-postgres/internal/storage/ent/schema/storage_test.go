// Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package schema

import (
	"os"
	"testing"

	"entgo.io/ent/schema/field"
)

func TestUnannotatedResourcesUseGenericStorage(t *testing.T) {
	for _, name := range []string{"node.go", "user.go"} {
		_, err := os.Stat(name)
		if err == nil {
			t.Errorf("unexpected dedicated schema %s", name)
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}

	for _, f := range (Resource{}).Fields() {
		d := f.Descriptor()
		if d.Name == "spec" {
			if d.Info.Type != field.TypeJSON {
				t.Errorf("spec column type = %v, want JSON", d.Info.Type)
			}
			return
		}
	}
	t.Fatal("missing generic JSON spec column")
}
