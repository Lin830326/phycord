package specs

import "embed"

// BuiltinFS embeds the official Phycord v3.0 formal specs, RUNBOOKs, and Farkas certificates for all four dimensions,
// enabling globally installed phycord CLI / MCP binaries to work out of the box in any new project while still preferring workspace-local specs/ overrides.
//
//go:embed core/* certs/* modules/*/*
var BuiltinFS embed.FS
