package agent

import "testing"

func TestResolvedModelDefaultsEmpty(t *testing.T) {
	a := &Agent{}
	if got := a.ResolvedModel(); got != "" {
		t.Errorf("ResolvedModel() = %q, want empty before any response", got)
	}
}

func TestRecordModelCapturesAndIgnoresEmpty(t *testing.T) {
	a := &Agent{}

	a.recordModel("anthropic/claude-sonnet-4.6")
	if got := a.ResolvedModel(); got != "anthropic/claude-sonnet-4.6" {
		t.Fatalf("ResolvedModel() = %q, want %q", got, "anthropic/claude-sonnet-4.6")
	}

	// An empty model (e.g. a provider that omits the field) must not clobber a
	// previously-recorded concrete model.
	a.recordModel("")
	if got := a.ResolvedModel(); got != "anthropic/claude-sonnet-4.6" {
		t.Errorf("ResolvedModel() = %q after empty recordModel, want unchanged %q", got, "anthropic/claude-sonnet-4.6")
	}

	// Last non-empty wins (auto-routing may resolve to different models per call).
	a.recordModel("openai/gpt-5")
	if got := a.ResolvedModel(); got != "openai/gpt-5" {
		t.Errorf("ResolvedModel() = %q, want last non-empty %q", got, "openai/gpt-5")
	}
}
