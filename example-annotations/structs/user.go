// Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package structs

// UserSpec exercises uniqueness, immutable credentials, defaults, and a
// composite index over username and email.
//
// +fabrica:resource
// +fabrica:storage=dedicated
// +fabrica:index:fields=Username,Email:name=idx_user_login:unique:type=btree
type UserSpec struct {
	// +fabrica:field:immutable
	// +fabrica:field:unique
	// +fabrica:field:index
	Username string `json:"username" validate:"required,min=3,max=32,alphanum"`

	// +fabrica:field:unique
	// +fabrica:field:index
	Email string `json:"email" validate:"required,email"`

	// +fabrica:field:storage=hashed:bcrypt:cost=12
	// +fabrica:field:sensitive
	// +fabrica:field:immutable
	Password string `json:"password" validate:"required,min=8"`

	FullName string `json:"fullName" validate:"required,min=1,max=128"`

	// +fabrica:field:default=user
	// +fabrica:field:index
	Role string `json:"role" validate:"required,oneof=admin user readonly"`

	// +fabrica:field:default=true
	Active bool `json:"active"`
}
