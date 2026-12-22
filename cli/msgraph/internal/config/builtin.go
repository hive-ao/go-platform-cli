// @author Seok Kyun. Choi.
// @since 2026-12-22

package config

// BuiltinClientID is the public Azure app built into the CLI. It stays empty
// until the app is registered; -ldflags -X can override it. There is no client
// secret for it (a public client uses PKCE).
var BuiltinClientID = ""
