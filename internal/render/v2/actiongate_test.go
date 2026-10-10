package v2

import "testing"

// --- helpers ---------------------------------------------------------------

// failRing returns a ring func that fails (Code filled by the spec) and
// records its invocation index in called.
func failRing(idx int, called *[]int) RingFunc {
	return func(*ActionGateContract, *ActionRequest) RingOutcome {
		*called = append(*called, idx)
		return RingOutcome{Pass: false, Code: SixRingSpec[idx].Code, Message: "denied"}
	}
}

// passRing returns a ring func that passes and records its invocation index.
func passRing(idx int, called *[]int) RingFunc {
	return func(*ActionGateContract, *ActionRequest) RingOutcome {
		*called = append(*called, idx)
		return RingOutcome{Pass: true}
	}
}

func ringsAllPass() [6]RingFunc {
	var called []int
	return [6]RingFunc{passRing(0, &called), passRing(1, &called), passRing(2, &called),
		passRing(3, &called), passRing(4, &called), passRing(5, &called)}
}

func noEffectsContract() *ActionGateContract {
	return &ActionGateContract{ID: "app.e.a", Name: "a", Kind: "update"}
}

// --- the canonical table ---------------------------------------------------

func TestSixRingSpecCanonical(t *testing.T) {
	want := []struct {
		ring GateRing
		code string
		http int
	}{
		{RingAuthorization, "authorization_denied", 403},
		{RingParametersValid, "parameters_invalid", 422},
		{RingCaseAllowed, "case_not_allowed", 422},
		{RingPreconditions, "precondition_failed", 422},
		{RingActionGuards, "guard_failed", 422},
		{RingBindingComplete, "binding_incomplete", 422},
	}
	if len(SixRingSpec) != len(want) {
		t.Fatalf("SixRingSpec has %d entries, want %d", len(SixRingSpec), len(want))
	}
	for i, w := range want {
		if SixRingSpec[i].Ring != w.ring || SixRingSpec[i].Code != w.code || SixRingSpec[i].HTTP != w.http {
			t.Fatalf("ring %d = %+v, want ring=%v code=%q http=%d", i, SixRingSpec[i], w.ring, w.code, w.http)
		}
	}
}

// --- short-circuit + each ring's code --------------------------------------

func TestGateEachRingReportsOwnCode(t *testing.T) {
	for i := range SixRingSpec {
		var called []int
		rings := [6]RingFunc{}
		// Fill passing rings for every slot, then override slot i to fail.
		for j := range rings {
			rings[j] = passRing(j, &called)
		}
		rings[i] = failRing(i, &called)
		res := EvaluateActionGate(noEffectsContract(), &ActionRequest{}, rings)
		if res.Passed {
			t.Fatalf("ring %d: expected failure", i)
		}
		if res.Code != SixRingSpec[i].Code {
			t.Fatalf("ring %d: code = %q, want %q", i, res.Code, SixRingSpec[i].Code)
		}
		if res.HTTPStatus != SixRingSpec[i].HTTP {
			t.Fatalf("ring %d: http = %d, want %d", i, res.HTTPStatus, SixRingSpec[i].HTTP)
		}
		if res.FailedRing != SixRingSpec[i].Ring {
			t.Fatalf("ring %d: failedRing = %v, want %v", i, res.FailedRing, SixRingSpec[i].Ring)
		}
	}
}

// The five (six) negative categories map one-to-one onto the rings; this
// pins the exact request→code mapping the unified endpoint must emit.
func TestGateNegativeCategories(t *testing.T) {
	cases := []struct {
		name     string
		failRing GateRing
		wantCode string
		wantHTTP int
	}{
		{"missing required param -> parameters_invalid", RingParametersValid, "parameters_invalid", 422},
		{"authorization denied -> authorization_denied", RingAuthorization, "authorization_denied", 403},
		{"illegal transition -> case_not_allowed", RingCaseAllowed, "case_not_allowed", 422},
		{"precondition failed -> precondition_failed", RingPreconditions, "precondition_failed", 422},
		{"guard failed -> guard_failed", RingActionGuards, "guard_failed", 422},
		{"empty selection -> binding_incomplete", RingBindingComplete, "binding_incomplete", 422},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var called []int
			rings := [6]RingFunc{}
			for j := range rings {
				rings[j] = passRing(j, &called)
			}
			rings[tc.failRing] = failRing(int(tc.failRing), &called)
			res := EvaluateActionGate(noEffectsContract(), &ActionRequest{}, rings)
			if res.Passed || res.Code != tc.wantCode || res.HTTPStatus != tc.wantHTTP {
				t.Fatalf("got passed=%v code=%q http=%d, want code=%q http=%d",
					res.Passed, res.Code, res.HTTPStatus, tc.wantCode, tc.wantHTTP)
			}
		})
	}
}

// --- the acceptance test: double violation -> authorization --------------

// A request that violates BOTH authorization (ring 1) AND preconditions
// (ring 4) MUST return authorization_denied / 403 — the gate returns the
// first failing ring's code, never a later one, and never evaluates the
// later ring.
func TestGateDoubleViolationReturnsAuthorization(t *testing.T) {
	var called []int
	rings := [6]RingFunc{
		failRing(0, &called), // authorization denies
		passRing(1, &called),
		passRing(2, &called),
		failRing(3, &called), // preconditions also deny — must NOT win
		passRing(4, &called),
		passRing(5, &called),
	}
	res := EvaluateActionGate(noEffectsContract(), &ActionRequest{}, rings)
	if res.Passed {
		t.Fatal("expected failure")
	}
	if res.Code != "authorization_denied" || res.HTTPStatus != 403 {
		t.Fatalf("got code=%q http=%d, want authorization_denied/403", res.Code, res.HTTPStatus)
	}
	// The preconditions ring (index 3) must never have been evaluated.
	for _, c := range called {
		if c >= 1 {
			t.Fatalf("ring %d was evaluated after authorization already denied; short-circuit broken", c)
		}
	}
	if len(called) != 1 {
		t.Fatalf("expected exactly one ring evaluated, got %v", called)
	}
}

func TestGateShortCircuitStopsAtFirstFailure(t *testing.T) {
	var called []int
	rings := [6]RingFunc{
		passRing(0, &called),
		passRing(1, &called),
		failRing(2, &called), // case_allowed fails
		failRing(3, &called), // would also fail, must not be reached
		passRing(4, &called),
		passRing(5, &called),
	}
	res := EvaluateActionGate(noEffectsContract(), &ActionRequest{}, rings)
	if res.Code != "case_not_allowed" {
		t.Fatalf("code = %q, want case_not_allowed", res.Code)
	}
	if len(called) != 3 { // rings 0,1,2 only
		t.Fatalf("called = %v, want only [0 1 2] (short-circuit after 2)", called)
	}
}

func TestGateAllPass(t *testing.T) {
	res := EvaluateActionGate(noEffectsContract(), &ActionRequest{}, ringsAllPass())
	if !res.Passed {
		t.Fatalf("expected pass, got %+v", res)
	}
	if res.HTTPStatus != 200 {
		t.Fatalf("http = %d, want 200", res.HTTPStatus)
	}
}

// --- command effects in one transaction ------------------------------------

type fakeTx struct {
	committed bool
	rolled    bool
}

func (f *fakeTx) Commit() error   { f.committed = true; return nil }
func (f *fakeTx) Rollback() error { f.rolled = true; return nil }

func commandContract() *ActionGateContract {
	return &ActionGateContract{
		ID: "app.visit.sync_to_erp", Name: "sync_to_erp", Kind: "command",
		Effects: []ActionEffectCap{{Service: "sync_erp_order", Mode: "sync"}},
	}
}

func TestRunActionCommitsOnSuccess(t *testing.T) {
	tx := &fakeTx{}
	calls := 0
	exec := func(service string, req *ActionRequest) error { calls++; return nil }
	out := RunAction(commandContract(), &ActionRequest{}, tx, exec, ringsAllPass())
	if !out.Gate.Passed || !out.Committed {
		t.Fatalf("out = %+v, want gate pass + committed", out)
	}
	if calls != 1 {
		t.Fatalf("executor called %d times, want 1", calls)
	}
	if tx.committed != true || tx.rolled != false {
		t.Fatalf("tx committed=%v rolled=%v, want committed=true rolled=false", tx.committed, tx.rolled)
	}
	if out.ServiceCode != "" {
		t.Fatalf("service code = %q, want empty", out.ServiceCode)
	}
}

func TestRunActionRollsBackOnServiceError(t *testing.T) {
	tx := &fakeTx{}
	exec := func(service string, req *ActionRequest) error {
		return &ServiceError{Code: "ERP_UNAVAILABLE", HTTP: 422}
	}
	out := RunAction(commandContract(), &ActionRequest{}, tx, exec, ringsAllPass())
	if !out.Gate.Passed {
		t.Fatal("gate must pass before the effect runs")
	}
	if out.Committed {
		t.Fatal("transaction must not commit on service error")
	}
	if tx.committed != false || tx.rolled != true {
		t.Fatalf("tx committed=%v rolled=%v, want committed=false rolled=true", tx.committed, tx.rolled)
	}
	if out.ServiceCode != "ERP_UNAVAILABLE" || out.ServiceHTTP != 422 {
		t.Fatalf("service passthrough = %q/%d, want ERP_UNAVAILABLE/422", out.ServiceCode, out.ServiceHTTP)
	}
}

func TestRunActionRollsBackOnGateFailure(t *testing.T) {
	tx := &fakeTx{}
	calls := 0
	exec := func(service string, req *ActionRequest) error { calls++; return nil }
	// Authorization (ring 0) fails; the effect must never run and the tx
	// must roll back.
	var called []int
	rings := [6]RingFunc{failRing(0, &called), passRing(1, &called), passRing(2, &called),
		passRing(3, &called), passRing(4, &called), passRing(5, &called)}
	out := RunAction(commandContract(), &ActionRequest{}, tx, exec, rings)
	if out.Gate.Passed {
		t.Fatal("expected gate failure")
	}
	if out.Committed {
		t.Fatal("must not commit when the gate fails")
	}
	if tx.rolled != true {
		t.Fatalf("tx must roll back on gate failure, got rolled=%v", tx.rolled)
	}
	if calls != 0 {
		t.Fatalf("effect executor called %d times, want 0 (gate short-circuited)", calls)
	}
}

func TestExecuteCommandEffectsStopsAtFirstFailure(t *testing.T) {
	var ran []string
	exec := func(service string, req *ActionRequest) error {
		ran = append(ran, service)
		if service == "second" {
			return &ServiceError{Code: "SECOND_FAILED", HTTP: 422}
		}
		return nil
	}
	effects := []ActionEffectCap{
		{Service: "first", Mode: "sync"},
		{Service: "second", Mode: "sync"},
		{Service: "third", Mode: "sync"},
	}
	err := ExecuteCommandEffects(effects, &ActionRequest{}, exec)
	if err == nil {
		t.Fatal("expected an error")
	}
	se, ok := err.(*ServiceError)
	if !ok || se.Code != "SECOND_FAILED" {
		t.Fatalf("err = %v, want *ServiceError{SECOND_FAILED}", err)
	}
	if len(ran) != 2 {
		t.Fatalf("ran = %v, want [first second] (third must not run)", ran)
	}
}

func TestExecuteCommandEffectsSkipsNonSync(t *testing.T) {
	var ran []string
	exec := func(service string, req *ActionRequest) error { ran = append(ran, service); return nil }
	effects := []ActionEffectCap{
		{Service: "a", Mode: "sync"},
		{Service: "b", Mode: "async"}, // out of scope this round
	}
	if err := ExecuteCommandEffects(effects, &ActionRequest{}, exec); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ran) != 1 || ran[0] != "a" {
		t.Fatalf("ran = %v, want only [a] (async skipped)", ran)
	}
}
