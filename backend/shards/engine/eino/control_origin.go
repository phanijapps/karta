package eino

import "zbot/backend/shards/tools/core"

// builtinControlOrigin classifies the concrete host implementation, not a
// tool's name or a result's self-reported metadata. Versioned class names can
// be persisted with approved occurrences for later policy checks.
func builtinControlOrigin(tool tools.Tool) string {
	switch tool.(type) {
	case tools.Echo:
		return "builtin.echo.v1"
	case tools.ClockNow:
		return "builtin.clock.v1"
	default:
		return ""
	}
}

func builtinControlTool(class string) string {
	switch class {
	case "builtin.echo.v1":
		return "echo"
	case "builtin.clock.v1":
		return "clock.now"
	default:
		return ""
	}
}
