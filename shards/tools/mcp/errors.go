package mcp

import "errors"

// errNotConfigured is returned by On when Out or Log was not supplied.
var errNotConfigured = errors.New("mcp: Out and Log are required")
