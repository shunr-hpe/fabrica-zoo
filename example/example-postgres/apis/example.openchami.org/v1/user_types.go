// Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package v1

import (
	"context"

	"github.com/openchami/fabrica/pkg/fabrica"
)

// User represents a user resource
type User struct {
	APIVersion string           `json:"apiVersion" yaml:"apiVersion"`
	Kind       string           `json:"kind" yaml:"kind"`
	Metadata   fabrica.Metadata `json:"metadata" yaml:"metadata"`
	Spec       UserSpec         `json:"spec" yaml:"spec" validate:"required"`
	Status     UserStatus       `json:"status,omitempty" yaml:"status,omitempty"`
}

// UserSpec is the unannotated counterpart of the annotation example's UserSpec.
type UserSpec struct {
	Username string `json:"username" validate:"required,min=3,max=32,alphanum"`

	Email string `json:"email" validate:"required,email"`

	Password string `json:"password" validate:"required,min=8"`

	FullName string `json:"fullName" validate:"required,min=1,max=128"`

	Role string `json:"role" validate:"required,oneof=admin user readonly"`

	Active bool `json:"active"`
}

// UserStatus defines the observed state of User
type UserStatus struct {
	Phase   string `json:"phase,omitempty" yaml:"phase,omitempty"`
	Message string `json:"message,omitempty" yaml:"message,omitempty"`
	Ready   bool   `json:"ready" yaml:"ready"`
	// Add your status fields here
}

// Validate implements custom validation logic for User
func (r *User) Validate(ctx context.Context) error {
	// Add custom validation logic here
	// Example:
	// if r.Spec.Description == "forbidden" {
	//     return errors.New("description 'forbidden' is not allowed")
	// }

	return nil
}

// GetKind returns the kind of the resource
func (r *User) GetKind() string {
	return "User"
}

// GetName returns the name of the resource
func (r *User) GetName() string {
	return r.Metadata.Name
}

// GetUID returns the UID of the resource
func (r *User) GetUID() string {
	return r.Metadata.UID
}

// IsHub marks this as the hub/storage version
func (r *User) IsHub() {}
