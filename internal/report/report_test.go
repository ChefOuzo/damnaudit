package report

import "testing"

func TestMarkdownCodeProtectsBackticks(t *testing.T) {
	got := markdownCode("scan`name.txt")
	if got != "`` scan`name.txt ``" {
		t.Fatalf("unexpected code span: %q", got)
	}
}
