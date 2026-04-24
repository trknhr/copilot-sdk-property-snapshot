package report

import "testing"

func TestSnapshotReportNormalizeFillsMissingCardsAndSections(t *testing.T) {
	t.Parallel()

	report := SnapshotReport{
		Address:         "東京都千代田区丸の内1-9-1",
		ResolvedAddress: "東京都千代田区丸の内一丁目",
		Cards: []Card{
			{Label: "価格感", Rating: "標準", Summary: "周辺相場と大きくはずれていません。"},
		},
		Sections: []Section{
			{Heading: "高すぎない？", Verdict: "標準", Findings: []string{"近隣事例と大きな乖離は見えません。"}},
		},
	}

	report.Normalize()

	if len(report.Cards) != 5 {
		t.Fatalf("expected 5 cards, got %d", len(report.Cards))
	}
	if len(report.Sections) != 5 {
		t.Fatalf("expected 5 sections, got %d", len(report.Sections))
	}
	if report.Cards[0].Key != "price" || report.Cards[0].Rating != "標準" {
		t.Fatalf("unexpected normalized first card: %+v", report.Cards[0])
	}
	if report.Cards[1].Rating != "データ不足" {
		t.Fatalf("expected missing card to fall back to データ不足, got %+v", report.Cards[1])
	}
	if report.Sections[1].Heading != "水に弱くない？" {
		t.Fatalf("unexpected fallback section heading: %+v", report.Sections[1])
	}
	if err := report.Validate(); err != nil {
		t.Fatalf("Validate returned error after normalization: %v", err)
	}
}
