# lbug-setup

The one-time machine setup for the memory shard's real driver: opens a
scratch LadybugDB, `INSTALL`s the official `fts` and `vector` extensions
(downloaded into `~/.lbdb/extension/<version>/…`), and copies the
`.lbug_extension` libraries into the vendored tree (`third_party/ladybug-ext`
— `task setup:alaya` passes the path) so the daemon finds them beside the
driver module at runtime without a network. It imports the driver, which
is why it lives in the memory shard (the module that requires it). It
moved from the donor's `backend/tools/` when the donor was retired (10).
