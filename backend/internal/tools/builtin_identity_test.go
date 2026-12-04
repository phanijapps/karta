package tools

import "testing"

func TestStableBuiltinRequiresImmutableProviderIdentity(t *testing.T) {
	t.Parallel()
	parts := []Provider{BuiltinProvider{}}
	combined := Multi(parts...)
	parts[0] = nil
	if !HasStableBuiltin(combined, "builtin.echo.v1") || !HasStableBuiltin(combined, "builtin.clock.v1") {
		t.Fatal("composition did not retain its stable builtins")
	}
	if HasStableBuiltin(combined, "builtin.unknown.v1") || HasStableBuiltin(nil, "builtin.echo.v1") {
		t.Fatal("unknown class or absent provider was accepted")
	}
	var absent *BuiltinProvider
	if HasStableBuiltin(absent, "builtin.echo.v1") {
		t.Fatal("nil builtin provider was accepted")
	}
}
