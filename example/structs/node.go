// Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package structs

// NodeSpec is the unannotated counterpart of the annotation example's NodeSpec.
type NodeSpec struct {
	ID string `json:"nodeID" yaml:"nodeID"`

	Number int `json:"number" yaml:"number"`

	SomethingOrNothing string `json:"somethingOrNothing,omitempty" yaml:"somethingOrNothing,omitempty"`
}
