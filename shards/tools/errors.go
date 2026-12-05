package tools

import "errors"

// errNoSlot is returned by On when the piece was mounted without a slot.
var errNoSlot = errors.New("tools: no slot configured")
