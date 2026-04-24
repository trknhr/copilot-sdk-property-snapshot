package report

import (
	"strings"
	"testing"
)

func TestUserPromptIncludesRequiredToolArguments(t *testing.T) {
	t.Parallel()

	prompt := UserPrompt("東京都千代田区丸の内1-9-1", "東京都千代田区丸の内一丁目", 35.681236, 139.767125)

	for _, expected := range []string{
		`"save_file": false`,
		`"target_apis": [1,3,4,5,7,8,9,10,11,13,14,17,23,25,26,27,28,29,30]`,
		`Coordinates: lat=35.681236, lon=139.767125`,
		`Return markdown only.`,
	} {
		if !strings.Contains(prompt, expected) {
			t.Fatalf("prompt did not contain %q", expected)
		}
	}
}

func TestAgentPromptRequestsDetailedSections(t *testing.T) {
	t.Parallel()

	prompt := AgentPrompt()

	for _, expected := range []string{
		`## まず結論`,
		`## 街のルールと建ち方`,
		`## 現地で確認したいこと`,
		`Use concrete numbers, area names, and rule names`,
	} {
		if !strings.Contains(prompt, expected) {
			t.Fatalf("agent prompt did not contain %q", expected)
		}
	}
}
