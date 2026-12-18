/*
 * Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
 *
 * SPDX-License-Identifier: MIT
 */

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/openchami/inventory-service/schemas"
)

func TestLoadCustomSchemas(t *testing.T) {
	t.Run("loads an override without changing other schemas", func(t *testing.T) {
		originalComponent := schemas.ComponentsSchema
		originalGroup := schemas.GroupSchema
		t.Cleanup(func() {
			schemas.ComponentsSchema = originalComponent
			schemas.GroupSchema = originalGroup
		})

		dir := t.TempDir()
		override := []byte(`{"type":"object","title":"custom component"}`)
		if err := os.WriteFile(filepath.Join(dir, "components_schema.json"), override, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := LoadCustomSchemas(dir); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(schemas.ComponentsSchema, override) {
			t.Fatal("component schema was not overridden")
		}
		if !bytes.Equal(schemas.GroupSchema, originalGroup) {
			t.Fatal("schema without an override changed")
		}
	})

	t.Run("rejects inaccessible and non-directory paths", func(t *testing.T) {
		dir := t.TempDir()
		file := filepath.Join(dir, "file")
		if err := os.WriteFile(file, []byte("not a directory"), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{filepath.Join(dir, "missing"), file} {
			if err := LoadCustomSchemas(path); err == nil {
				t.Errorf("LoadCustomSchemas(%q) succeeded, want an error", path)
			}
		}
	})
}
