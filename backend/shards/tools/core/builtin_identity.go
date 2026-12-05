package tools

import "zbot/backend/zh/domain"

// HasStableBuiltin reports only capabilities supplied by the immutable
// builtins provider or an immutable composition containing it. A custom
// provider cannot claim this identity by returning a similarly named tool.
func HasStableBuiltin(p Provider, class string) bool {
	switch class {
	case "builtin.echo.v1", "builtin.clock.v1":
	default:
		return false
	}
	switch provider := p.(type) {
	case BuiltinProvider:
		return true
	case *BuiltinProvider:
		return provider != nil
	}
	for _, child := range domain.Children(p) {
		if HasStableBuiltin(child, class) {
			return true
		}
	}
	return false
}
