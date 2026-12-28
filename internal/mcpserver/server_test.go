package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type mockService struct {
	lastTool string
	lastReq  any
	failGate bool
}

func (m *mockService) ListModules(ctx context.Context, req ModulesRequest) (any, error) {
	m.lastTool = "phycord_modules"
	m.lastReq = req
	return []string{"release", "data_etl", "sec_incident", "infra_change"}, nil
}
func (m *mockService) InitRun(ctx context.Context, req InitRunRequest) (any, error) {
	m.lastTool = "phycord_init_run"
	m.lastReq = req
	return map[string]any{"run_id": req.RunID, "module": req.Module, "state": "draft"}, nil
}
func (m *mockService) Focus(ctx context.Context, req FocusRequest) (any, error) {
	m.lastTool = "phycord_focus"
	m.lastReq = req
	return map[string]any{"module": req.Module, "current_stage": "draft"}, nil
}
func (m *mockService) Sense(ctx context.Context, req SenseRequest) (any, error) {
	m.lastTool = "phycord_sense"
	m.lastReq = req
	return []map[string]any{{"target": "prod", "route_status": "healthy"}}, nil
}
func (m *mockService) Pending(ctx context.Context, req PendingRequest) (any, error) {
	m.lastTool = "phycord_pending"
	m.lastReq = req
	return map[string]any{"module": req.Module}, nil
}
func (m *mockService) Gate(ctx context.Context, req GateRequest) (any, error) {
	m.lastTool = "phycord_gate"
	m.lastReq = req
	if m.failGate {
		return nil, errors.New("gate blocked")
	}
	return map[string]any{"ok": true, "run_id": req.RunID, "action": req.Action, "params": req.Params}, nil
}
func (m *mockService) Mark(ctx context.Context, req MarkRequest) (any, error) {
	m.lastTool = "phycord_mark"
	m.lastReq = req
	return map[string]any{"module": req.Module, "target": req.Target, "symbol": req.Symbol}, nil
}
func (m *mockService) ProposeNote(ctx context.Context, req NoteRequest) (any, error) {
	m.lastTool = "phycord_note"
	m.lastReq = req
	return map[string]any{"module": req.Module, "status": "proposed"}, nil
}
func (m *mockService) Verify(ctx context.Context, req VerifyRequest) (any, error) {
	m.lastTool = "phycord_verify"
	m.lastReq = req
	return map[string]any{"id": req.ID, "status": "verified"}, nil
}
func (m *mockService) Resolve(ctx context.Context, req ResolveRequest) (any, error) {
	m.lastTool = "phycord_resolve"
	m.lastReq = req
	return map[string]any{"id": req.ID, "status": "resolved"}, nil
}
func (m *mockService) VowKeygen(ctx context.Context, req VowKeygenRequest) (any, error) {
	m.lastTool = "phycord_vow_keygen"
	m.lastReq = req
	return map[string]any{"key_id": req.KeyID, "role": req.Role}, nil
}
func (m *mockService) VowSign(ctx context.Context, req VowSignRequest) (any, error) {
	m.lastTool = "phycord_vow_sign"
	m.lastReq = req
	return map[string]any{"token": "phcap_v1_mock"}, nil
}
func (m *mockService) VowRevoke(ctx context.Context, req VowRevokeRequest) (any, error) {
	m.lastTool = "phycord_vow_revoke"
	m.lastReq = req
	return map[string]any{"revoked": true}, nil
}
func (m *mockService) CASStatus(ctx context.Context, req CASStatusRequest) (any, error) {
	m.lastTool = "phycord_cas_status"
	m.lastReq = req
	return map[string]any{"head": "abc"}, nil
}
func (m *mockService) Navigate(ctx context.Context, req NavigateRequest) (any, error) {
	m.lastTool = "phycord_navigate"
	m.lastReq = req
	return map[string]any{"ok": true, "op": req.Op}, nil
}

func lspFrame(body string) string {
	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body)
}

func TestStdioMCP_LineAndLSPFrmesAndAll14Tools(t *testing.T) {
	svc := &mockService{}
	srv := NewServer(svc)

	// Mix single-line JSON-RPC and LSP Content-Length framing in one stream.
	var in bytes.Buffer
	in.WriteString(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}` + "\n")
	in.WriteString(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n")
	in.WriteString(lspFrame(`{"jsonrpc":"2.0","id":2,"method":"ping"}`))
	in.WriteString(`{"jsonrpc":"2.0","id":3,"method":"tools/list"}` + "\n")

	toolCalls := []struct {
		id   int
		name string
		args string
	}{
		{4, "phycord_modules", `{}`},
		{5, "phycord_init_run", `{"module":"release","run_id":"r1"}`},
		{6, "phycord_focus", `{"module":"release","run_id":"r1"}`},
		{7, "phycord_sense", `{"module":"release"}`},
		{8, "phycord_pending", `{"module":"release"}`},
		{9, "phycord_gate", `{"run_id":"r1","action":"pass_tests","tests_passed":true}`},
		{10, "phycord_mark", `{"module":"release","target":"prod","symbol":"+"}`},
		{11, "phycord_note", `{"module":"release","content":"lesson text"}`},
		{12, "phycord_verify", `{"kind":"signal","id":"sig-1","approve":true}`},
		{13, "phycord_resolve", `{"id":"sig-1","reason":"fixed","human_verified":true}`},
		{14, "phycord_vow_keygen", `{"key_id":"k1","role":"human"}`},
		{15, "phycord_vow_sign", `{"private_seed_hex":"00","key_id":"k1","role":"human","run_id":"r1","module":"release","action":"deploy_prod"}`},
		{16, "phycord_vow_revoke", `{"key_id":"k1","reason":"rotated"}`},
		{17, "phycord_cas_status", `{"store_dir":".alang-cas"}`},
		{18, "phycord_navigate", `{"op":"seismic_scan","module":"release"}`},
	}
	for _, tc := range toolCalls {
		line := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":%s}}`, tc.id, tc.name, tc.args)
		if tc.id%2 == 0 {
			in.WriteString(lspFrame(line))
		} else {
			in.WriteString(line + "\n")
		}
	}

	var out bytes.Buffer
	if err := srv.ServeStdio(context.Background(), &in, &out); err != nil {
		t.Fatalf("ServeStdio failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	// 1(init) + 0(notif) + 1(ping) + 1(tools/list) + 15(tools/call) = 18 responses.
	if len(lines) != 18 {
		t.Fatalf("expected 18 JSON-RPC responses, got %d:\n%s", len(lines), out.String())
	}

	// Verify tools/list returned all 15 tools.
	var listResp struct {
		ID     int `json:"id"`
		Result struct {
			Tools []ToolDefinition `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[2]), &listResp); err != nil {
		t.Fatal(err)
	}
	if listResp.ID != 3 || len(listResp.Result.Tools) != 15 {
		t.Fatalf("expected 15 tools on id=3, got id=%d count=%d", listResp.ID, len(listResp.Result.Tools))
	}
	readOnlyTools := map[string]bool{
		"phycord_modules":    true,
		"phycord_focus":      true,
		"phycord_sense":      true,
		"phycord_pending":    true,
		"phycord_cas_status": true,
	}
	for _, tool := range listResp.Result.Tools {
		if tool.Title == "" || tool.Description == "" {
			t.Fatalf("tool %s missing title or description", tool.Name)
		}
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint == nil || tool.Annotations.DestructiveHint == nil || tool.Annotations.IdempotentHint == nil || tool.Annotations.OpenWorldHint == nil {
			t.Fatalf("tool %s missing complete MCP annotations", tool.Name)
		}
		if *tool.Annotations.OpenWorldHint {
			t.Fatalf("tool %s should declare openWorldHint=false (local-only)", tool.Name)
		}
		if *tool.Annotations.ReadOnlyHint != readOnlyTools[tool.Name] {
			t.Fatalf("tool %s readOnlyHint=%v want=%v", tool.Name, *tool.Annotations.ReadOnlyHint, readOnlyTools[tool.Name])
		}
	}

	// Verify every tool call returned isError=false.
	for i := 3; i < len(lines); i++ {
		var callResp struct {
			JSONRPC string         `json:"jsonrpc"`
			ID      int            `json:"id"`
			Result  toolCallResult `json:"result"`
			Error   *rpcError      `json:"error"`
		}
		if err := json.Unmarshal([]byte(lines[i]), &callResp); err != nil {
			t.Fatalf("line %d invalid JSON: %v", i, err)
		}
		if callResp.JSONRPC != "2.0" || callResp.Error != nil || callResp.Result.IsError {
			t.Fatalf("line %d unexpected failure: %+v", i, callResp)
		}
	}
}

func TestHealthBuildVersion(t *testing.T) {
	response := httptest.NewRecorder()
	handler := NewHTTPHandler(&mockService{}, "test-build")
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	var health struct{ Version string }
	if err := json.Unmarshal(response.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health.Version != "test-build" {
		t.Fatalf("health version = %q", health.Version)
	}
}

func TestHTTPGateServer_Routes(t *testing.T) {
	svc := &mockService{}
	h := NewHTTPHandler(svc, "test-build")

	tests := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodGet, "/healthz", "", http.StatusOK},
		{http.MethodPost, "/healthz", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/modules", "", http.StatusOK},
		{http.MethodPost, "/focus", `{"module":"release","run_id":"r1"}`, http.StatusOK},
		{http.MethodPost, "/sense", `{"module":"release"}`, http.StatusOK},
		{http.MethodPost, "/gate", `{"run_id":"r1","action":"pass_tests","tests_passed":true}`, http.StatusOK},
		{http.MethodPost, "/mark", `{"module":"release","target":"prod","symbol":"+"}`, http.StatusOK},
		{http.MethodGet, "/pending?module=release", "", http.StatusOK},
		{http.MethodGet, "/pending", "", http.StatusBadRequest},
		{http.MethodPost, "/navigate", `{"op":"seismic_scan","module":"release"}`, http.StatusOK},
		{http.MethodGet, "/navigate", "", http.StatusMethodNotAllowed},
	}

	for _, tc := range tests {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("%s %s status=%d want=%d body=%s", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}
}

func TestHTTPFocusBodyLimit(t *testing.T) {
	// Truncating the extra byte would leave valid JSON and incorrectly dispatch the request.
	atLimit := "{}" + strings.Repeat(" ", maxFrameBytes-2)
	for _, tc := range []struct {
		name, method, body string
		want               int
	}{
		{"exact limit", http.MethodPost, atLimit, http.StatusOK},
		{"one byte over", http.MethodPost, atLimit + " ", http.StatusRequestEntityTooLarge},
		{"invalid JSON", http.MethodPost, "{", http.StatusBadRequest},
		{"wrong method", http.MethodGet, "{", http.StatusMethodNotAllowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockService{}
			req := httptest.NewRequest(tc.method, "/focus", strings.NewReader(tc.body))
			req.ContentLength = -1 // Enforce the limit even without a declared size.
			rec := httptest.NewRecorder()
			NewHTTPHandler(svc, "test-build").ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.want, rec.Body.String())
			}
			if tc.want == http.StatusOK {
				if svc.lastTool != "phycord_focus" {
					t.Fatal("valid request did not reach Focus")
				}
				return
			}
			if svc.lastTool != "" {
				t.Fatalf("unexpected dispatch to %s", svc.lastTool)
			}
			var result map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result["ok"] != false {
				t.Fatalf("expected JSON error, got %s", rec.Body.String())
			}
			if msg, _ := result["error"].(string); msg == "" {
				t.Fatal("missing error message")
			}
			if tc.want == http.StatusMethodNotAllowed && rec.Header().Get("Allow") != http.MethodPost {
				t.Fatal("expected Allow: POST")
			}
		})
	}
}
