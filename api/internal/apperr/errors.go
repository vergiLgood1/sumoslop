// Package apperr holds sentinel errors shared by domain and storage packages without
// creating an import cycle.
package apperr

import "errors"

// ErrNotFound reports a missing row or resource.
var ErrNotFound = errors.New("not found")

// ErrLastAdmin reports an attempt to demote the only remaining admin.
var ErrLastAdmin = errors.New("last admin")
