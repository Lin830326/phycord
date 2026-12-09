package specs

import "embed"

// BuiltinFS 內嵌 Phycord v3.0 官方四維度形式化規格、RUNBOOK 與 Farkas 憑證，
// 讓全域安裝的 phycord CLI / MCP 在任何新專案皆可開箱即用，同時仍優先讀取工作區自訂 specs/ 覆寫。
//
//go:embed core/* certs/* modules/*/*
var BuiltinFS embed.FS
