// Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package structs

// NodeSpec exercises a named unique index, an integer default, and nullability.
//
// +fabrica:resource
// +fabrica:storage=dedicated
type NodeSpec struct {
	// Use nodeID rather than id to avoid Ent's built-in primary key.
	// +fabrica:field:unique
	// +fabrica:field:index=btree:unique:name=idx_node_id
	ID string `json:"nodeID" yaml:"nodeID"`

	// +fabrica:field:default=0
	Number int `json:"number" yaml:"number"`

	// +fabrica:field:nullable
	SomethingOrNothing string `json:"somethingOrNothing,omitempty" yaml:"somethingOrNothing,omitempty"`
}
