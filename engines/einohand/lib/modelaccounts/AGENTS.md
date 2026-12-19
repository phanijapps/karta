# Model account registrations

Owns the local ChatGPT registration manifest and protected credential bundle
transactions. No OAuth requests, token refresh, UI, server imports, or model
routing live here. The daemon opens this store under its exclusive home lock.
A missing store is read-only until an authorized enrollment asks for a host ID.
Use the provider store's namespace reservation before committing a registration.

The manifest is an atomic pointer to immutable, generation-addressed keyring
chunks. Before writing chunks, persist their cleanup reference. After commit,
retire the previous bundle through the same cleanup list. Recovery removes only
unreferenced bundles and never sends credentials or creates account state.
