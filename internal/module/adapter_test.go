package module

import (
	"encoding/json"
	"errors"
	"reflect"
	"sync"
	"testing"
)

type stubAdapter struct {
	name    string
	initial string
}

func (s *stubAdapter) Name() string        { return s.name }
func (s *stubAdapter) InitialState() string { return s.initial }
func (s *stubAdapter) IsTerminal(state string) bool {
	return state == "done" || state == "aborted"
}
func (s *stubAdapter) RequiredRoles(action string) []string {
	if action == "deploy" {
		return []string{RoleHuman, RoleVerifier}
	}
	return []string{RoleAgent}
}
func (s *stubAdapter) IsIrreversible(action string) bool {
	return action == "deploy"
}
func (s *stubAdapter) Step(ctx StepInput) (StepOutput, error) {
	params, err := ctx.ParamsMap()
	if err != nil {
		return StepOutput{}, err
	}
	if ctx.Action == "deploy" && !ctx.HumanSignoffVerified {
		return StepOutput{Ok: false, Error: "rule_failed:human_signoff_required", Irreversible: true}, nil
	}
	if ctx.Action == "deploy" && (ctx.BlockingRedSignals > 0 || ctx.UpstreamRedSignals > 0) {
		return StepOutput{Ok: false, Error: "rule_failed:blocking_red_signals_present", Irreversible: true}, nil
	}
	next := "active"
	if BoolParam(params, "finish") {
		next = "done"
	}
	return StepOutput{
		Ok:           true,
		NextState:    next,
		PassedGates:  append([]string(nil), ctx.PassedGates...),
		PassedRules:  append([]string(nil), ctx.PassedRules...),
		LoopCounts:   CloneLoopCounts(ctx.LoopCounts),
		Irreversible: s.IsIrreversible(ctx.Action),
	}, nil
}

func TestRegistry_RegisterGetNamesFallbackAndConcurrency(t *testing.T) {
	reg := NewRegistry()

	if err := reg.Register(nil); !errors.Is(err, ErrNilAdapter) {
		t.Fatalf("expected ErrNilAdapter, got %v", err)
	}
	if err := reg.Register(&stubAdapter{name: "  "}); !errors.Is(err, ErrEmptyAdapterName) {
		t.Fatalf("expected ErrEmptyAdapterName, got %v", err)
	}

	rel := &stubAdapter{name: "release", initial: "draft"}
	etl := &stubAdapter{name: "data_etl", initial: "draft"}
	fb := &stubAdapter{name: "generic", initial: "idle"}

	if err := reg.Register(rel); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(etl); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(rel); !errors.Is(err, ErrAdapterRegistered) {
		t.Fatalf("expected ErrAdapterRegistered, got %v", err)
	}
	if err := reg.SetFallback(fb); err != nil {
		t.Fatal(err)
	}

	gotNames := reg.Names()
	wantNames := []string{"data_etl", "release"}
	if !reflect.DeepEqual(gotNames, wantNames) {
		t.Fatalf("Names() = %v, want %v", gotNames, wantNames)
	}

	if a, ok := reg.Get("unknown"); ok || a != nil {
		t.Fatalf("Get(unknown) should return false")
	}
	if a, ok := reg.Resolve("unknown"); !ok || a.Name() != "generic" {
		t.Fatalf("Resolve(unknown) expected fallback generic, got ok=%v a=%v", ok, a)
	}

	// Concurrent reads and writes must be race-free.
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			_ = reg.Names()
			_, _ = reg.Get("release")
			_, _ = reg.Resolve("custom")
		}(i)
	}
	wg.Wait()
}

func TestStepInput_ParamsHelpers(t *testing.T) {
	in := StepInput{
		Action:    "deploy",
		State:     "merged",
		RawParams: json.RawMessage(`{"finish":true,"retries":"3","target":"prod"}`),
	}
	m, err := in.ParamsMap()
	if err != nil {
		t.Fatal(err)
	}
	if !BoolParam(m, "finish") {
		t.Fatalf("expected finish=true")
	}
	if got := Int64Param(m, "retries", 1); got != 3 {
		t.Fatalf("expected retries=3, got %d", got)
	}
	if got := StringParam(m, "target"); got != "prod" {
		t.Fatalf("expected target=prod, got %q", got)
	}

	a := &stubAdapter{name: "release", initial: "draft"}
	out, err := a.Step(in)
	if err != nil {
		t.Fatal(err)
	}
	if out.Ok || !out.Irreversible {
		t.Fatalf("expected deploy without human signoff blocked, got %+v", out)
	}

	in.HumanSignoffVerified = true
	out, err = a.Step(in)
	if err != nil || !out.Ok || out.NextState != "done" {
		t.Fatalf("expected deploy ok -> done, got %+v err=%v", out, err)
	}
}
