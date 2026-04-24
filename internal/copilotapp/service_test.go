package copilotapp

import "testing"

func TestExtractMarkdown(t *testing.T) {
	t.Parallel()

	input := "```markdown\n## 結論\n- 価格感: 標準\n```"
	if got := extractMarkdown(input); got != "## 結論\n- 価格感: 標準" {
		t.Fatalf("unexpected markdown payload: %q", got)
	}
}
