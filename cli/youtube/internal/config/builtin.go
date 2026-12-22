// @author Seok Kyun. Choi.
// @since 2026-12-22
package config

// BuiltinClientID is the OAuth client id of the app this CLI ships with. It is
// empty until the app is registered; fill it here (or with -ldflags -X). There
// is deliberately no client secret: the login uses PKCE.
var BuiltinClientID = ""
