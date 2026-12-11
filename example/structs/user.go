// Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package structs

// UserSpec is the unannotated counterpart of the annotation example's UserSpec.
type UserSpec struct {
	Username string `json:"username" validate:"required,min=3,max=32,alphanum"`

	Email string `json:"email" validate:"required,email"`

	Password string `json:"password" validate:"required,min=8"`

	FullName string `json:"fullName" validate:"required,min=1,max=128"`

	Role string `json:"role" validate:"required,oneof=admin user readonly"`

	Active bool `json:"active"`
}
