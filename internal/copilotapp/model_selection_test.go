package copilotapp

import (
	"testing"

	copilot "github.com/github/copilot-sdk/go"
)

func TestSelectModelPrefersConfiguredModel(t *testing.T) {
	t.Parallel()

	selected, err := selectModel("gpt-4.1", []string{"gpt-5"}, []copilot.ModelInfo{
		{ID: "gpt-4.1"},
		{ID: "gpt-5"},
	})
	if err != nil {
		t.Fatalf("selectModel returned error: %v", err)
	}
	if selected != "gpt-4.1" {
		t.Fatalf("unexpected model: %s", selected)
	}
}

func TestSelectModelFallsBackWhenConfiguredModelUnavailable(t *testing.T) {
	t.Parallel()

	selected, err := selectModel("gpt-5", []string{"gpt-4.1"}, []copilot.ModelInfo{
		{ID: "gpt-4.1"},
	})
	if err != nil {
		t.Fatalf("selectModel returned error: %v", err)
	}
	if selected != "gpt-4.1" {
		t.Fatalf("unexpected model: %s", selected)
	}
}

func TestSelectModelUsesFirstAvailableWhenNoPreferenceMatches(t *testing.T) {
	t.Parallel()

	selected, err := selectModel("gpt-5", []string{"claude-sonnet-4.5"}, []copilot.ModelInfo{
		{ID: "gpt-4.1"},
		{ID: "o3"},
	})
	if err != nil {
		t.Fatalf("selectModel returned error: %v", err)
	}
	if selected != "gpt-4.1" {
		t.Fatalf("unexpected model: %s", selected)
	}
}
