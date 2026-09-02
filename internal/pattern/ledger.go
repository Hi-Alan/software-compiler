package pattern

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// LedgerPattern is a validation-only expander for the ledger pattern.
// Static contract (docs/patterns/ledger.md; schema-prep D11/D12/D13):
//   - balance_key non-empty and resolves on the host (PAT-002/PAT-003)
//   - buckets cover the canonical minimal set (PAT-002)
//   - event_matrix shape checks (three compile-time assertions, PAT-002):
//     1. soft-event vectors' on_hand component ≡ 0 (static I3)
//     2. transfer vectors double-sided symmetric (static I4)
//     3. every declared bucket has at least one non-zero vector
//   - on_transition is an RFC-0013 §6.2 transition pin + events payload;
//     the pin resolves in the host lifecycle (PAT-003) and events are in
//     the registered event vocabulary (PAT-002)
//   - adjust_semantics ∈ {delta, absolute} (PAT-002)
//
// I1 stays a runtime replay-check capability by design; conformance must
// not consume it as a compile-time assertion.
type LedgerPattern struct{}

func (LedgerPattern) Name() string { return "ledger" }

type ledgerConfig struct {
	Buckets             []string                  `json:"buckets"`
	BalanceKey          []string                  `json:"balance_key"`
	SoftEventsInJournal *bool                     `json:"soft_events_in_journal"`
	AllowNegativeOnHand *bool                     `json:"allow_negative_on_hand"`
	PostingOrder        string                    `json:"posting_order"`
	AdjustSemantics     string                    `json:"adjust_semantics"`
	EventMatrix         map[string]map[string]any `json:"event_matrix"`
	OnTransition        *ledgerTransitionPin      `json:"on_transition"`
}

type ledgerTransitionPin struct {
	Kind   string   `json:"kind"`
	Name   string   `json:"name"`
	Events []string `json:"events"`
}

var ledgerCanonicalBuckets = []string{"on_hand", "reserved", "inbound", "available"}

var ledgerHardEvents = map[string]bool{
	"receive": true, "issue": true, "transfer": true, "adjust": true,
	"produce": true, "consume": true, "reverse_hard": true,
}

var ledgerSoftEvents = map[string]bool{
	"reserve": true, "unreserve": true, "commit_inbound": true, "release_inbound": true,
	"indent": true, "plan": true, "reserve_mfg": true,
}

func (LedgerPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg ledgerConfig
	if err := decodeParams("ledger", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	e := ctx.Entity.Name

	if len(cfg.BalanceKey) == 0 {
		return capir.EntityCapabilities{}, patternDiagnostic("ledger", e, "PAT-002",
			"ledger requires a non-empty balance_key")
	}
	for _, k := range cfg.BalanceKey {
		if !hasHostField(ctx.Entity.Fields, k) {
			return capir.EntityCapabilities{}, patternDiagnostic("ledger", e, "PAT-003",
				fmt.Sprintf("ledger balance_key %q does not exist on the host", k))
		}
	}

	buckets := cfg.Buckets
	if len(buckets) == 0 {
		buckets = ledgerCanonicalBuckets
	}
	bucketSet := map[string]bool{}
	for _, b := range buckets {
		bucketSet[b] = true
	}
	for _, b := range ledgerCanonicalBuckets {
		if !bucketSet[b] {
			return capir.EntityCapabilities{}, patternDiagnostic("ledger", e, "PAT-002",
				fmt.Sprintf("ledger buckets omit the canonical minimal bucket %q", b))
		}
	}

	switch cfg.AdjustSemantics {
	case "", "delta", "absolute":
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("ledger", e, "PAT-002",
			fmt.Sprintf("ledger adjust_semantics %q is not one of delta|absolute", cfg.AdjustSemantics))
	}
	if cfg.PostingOrder != "" && cfg.PostingOrder != "by_posting_datetime" {
		return capir.EntityCapabilities{}, patternDiagnostic("ledger", e, "PAT-002",
			fmt.Sprintf("ledger posting_order %q is not by_posting_datetime", cfg.PostingOrder))
	}

	if len(cfg.EventMatrix) > 0 {
		if err := validateLedgerMatrixShape(e, bucketSet, cfg.EventMatrix); err != nil {
			return capir.EntityCapabilities{}, err
		}
	}

	if cfg.OnTransition != nil {
		if cfg.OnTransition.Kind != "" && cfg.OnTransition.Kind != "transition" {
			return capir.EntityCapabilities{}, patternDiagnostic("ledger", e, "PAT-002",
				fmt.Sprintf("ledger on_transition kind %q is not \"transition\"", cfg.OnTransition.Kind))
		}
		if cfg.OnTransition.Name == "" {
			return capir.EntityCapabilities{}, patternDiagnostic("ledger", e, "PAT-002",
				"ledger on_transition requires a non-empty name")
		}
		view, ok := siblingLifecycleView(ctx)
		if !ok || !view.actions[cfg.OnTransition.Name] {
			return capir.EntityCapabilities{}, patternDiagnostic("ledger", e, "PAT-003",
				fmt.Sprintf("ledger on_transition %q does not resolve in the host lifecycle transitions", cfg.OnTransition.Name))
		}
		if len(cfg.OnTransition.Events) == 0 {
			return capir.EntityCapabilities{}, patternDiagnostic("ledger", e, "PAT-002",
				"ledger on_transition requires a non-empty events payload")
		}
		for _, ev := range cfg.OnTransition.Events {
			if !ledgerHardEvents[ev] && !ledgerSoftEvents[ev] {
				return capir.EntityCapabilities{}, patternDiagnostic("ledger", e, "PAT-002",
					fmt.Sprintf("ledger on_transition event %q is outside the registered event vocabulary", ev))
			}
		}
	}

	return capir.EntityCapabilities{
		Entity: e,
		Ledger: &capir.LedgerCapabilities{
			BalanceKey:          cfg.BalanceKey,
			Buckets:             buckets,
			SoftEventsInJournal: boolOrFalse(cfg.SoftEventsInJournal),
			AllowNegativeOnHand: boolOrFalse(cfg.AllowNegativeOnHand),
			PostingOrder:        cfg.PostingOrder,
			AdjustSemantics:     cfg.AdjustSemantics,
			EventMatrix:         cfg.EventMatrix,
			OnTransition:        projectLedgerTransition(cfg.OnTransition),
		},
	}, nil
}

// projectLedgerTransition projects a validated on_transition pin onto the
// CapIR. The pin is an RFC-0013 §6.2 transition pin plus its events payload.
func projectLedgerTransition(pin *ledgerTransitionPin) *capir.LedgerTransitionCap {
	if pin == nil {
		return nil
	}
	return &capir.LedgerTransitionCap{
		Kind:   pin.Kind,
		Name:   pin.Name,
		Events: pin.Events,
	}
}

// validateLedgerMatrixShape enforces the three compile-time shape assertions
// on a user-declared event_matrix (schema-prep D11).
func validateLedgerMatrixShape(entity string, bucketSet map[string]bool, matrix map[string]map[string]any) error {
	bucketHasNonZero := map[string]bool{}

	for event, vector := range matrix {
		isSoft := ledgerSoftEvents[event]
		if hj, ok := vector["hard_journal"].(bool); ok && !hj {
			isSoft = true
		}
		for key, val := range vector {
			bucket := ledgerBucketOfKey(key)
			if bucket == "" {
				continue
			}
			str, isStr := val.(string)
			if !isStr {
				return patternDiagnostic("ledger", entity, "PAT-002",
					fmt.Sprintf("ledger event_matrix[%s].%s must be a string delta vector", event, key))
			}
			if isNonZeroDelta(str) && bucketSet[bucket] {
				bucketHasNonZero[bucket] = true
			}
			// Static I3: soft-event vectors' on_hand component ≡ 0.
			if isSoft && strings.HasPrefix(key, "on_hand") && isNonZeroDelta(str) {
				return patternDiagnostic("ledger", entity, "PAT-002",
					fmt.Sprintf("ledger event_matrix[%s]: soft event has a non-zero on_hand component (I3 static form)", event))
			}
		}
		// Static I4: transfer vectors double-sided symmetric.
		if event == "transfer" {
			src, srcOK := vector["on_hand_src"].(string)
			dst, dstOK := vector["on_hand_dest"].(string)
			if !srcOK || !dstOK {
				return patternDiagnostic("ledger", entity, "PAT-002",
					"ledger event_matrix[transfer] must carry both on_hand_src and on_hand_dest (I4 static form)")
			}
			if isNonZeroDelta(src) != isNonZeroDelta(dst) {
				return patternDiagnostic("ledger", entity, "PAT-002",
					"ledger event_matrix[transfer] is single-sided (I4 static form)")
			}
		}
	}

	// Every declared bucket has at least one non-zero vector.
	for b := range bucketSet {
		if !bucketHasNonZero[b] {
			return patternDiagnostic("ledger", entity, "PAT-002",
				fmt.Sprintf("ledger declared bucket %q has no non-zero vector in event_matrix", b))
		}
	}
	return nil
}

// ledgerBucketOfKey maps a matrix key to its bucket id, stripping the
// directional _src/_dest suffixes used by transfer-style vectors.
func ledgerBucketOfKey(key string) string {
	for _, suffix := range []string{"_src", "_dest"} {
		if strings.HasSuffix(key, suffix) {
			return strings.TrimSuffix(key, suffix)
		}
	}
	return key
}

// isNonZeroDelta reports whether a symbolic delta string ("+q", "-q",
// "+delta", "negate_original") mutates the bucket. "0", "0_if_releasing_commit"
// style strings starting with '0' are zero.
func isNonZeroDelta(s string) bool {
	return s != "" && !strings.HasPrefix(s, "0")
}
