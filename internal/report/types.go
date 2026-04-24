package report

import (
	"errors"
	"fmt"
	"strings"
)

const (
	DefaultReportName  = "買う前チェックレポート"
	DefaultEnglishName = "Japan Property Snapshot"
)

type SnapshotReport struct {
	ReportName      string      `json:"reportName"`
	EnglishName     string      `json:"englishName"`
	Title           string      `json:"title"`
	Subtitle        string      `json:"subtitle"`
	Address         string      `json:"address"`
	ResolvedAddress string      `json:"resolvedAddress"`
	Coordinates     Coordinates `json:"coordinates"`
	Summary         string      `json:"summary"`
	Cards           []Card      `json:"cards"`
	Sections        []Section   `json:"sections"`
	Sources         []string    `json:"sources"`
	Disclaimers     []string    `json:"disclaimers"`
}

type Coordinates struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type Card struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Rating  string `json:"rating"`
	Summary string `json:"summary"`
}

type Section struct {
	Key      string   `json:"key"`
	Heading  string   `json:"heading"`
	Verdict  string   `json:"verdict"`
	Findings []string `json:"findings"`
	Comment  string   `json:"comment"`
}

var defaultCards = []Card{
	{Key: "price", Label: "価格感", Rating: "データ不足", Summary: "価格感の要約を取得できませんでした。"},
	{Key: "hazard", Label: "水害", Rating: "データ不足", Summary: "水害リスクの要約を取得できませんでした。"},
	{Key: "area", Label: "街の性格", Rating: "データ不足", Summary: "街の性格の要約を取得できませんでした。"},
	{Key: "convenience", Label: "生活利便", Rating: "データ不足", Summary: "生活利便の要約を取得できませんでした。"},
	{Key: "future", Label: "将来性", Rating: "データ不足", Summary: "将来性の要約を取得できませんでした。"},
}

var defaultSections = []Section{
	{Key: "price", Heading: "高すぎない？", Verdict: "データ不足", Findings: []string{"価格データを十分に取得できませんでした。"}, Comment: "売出価格と周辺事例の再確認が必要です。"},
	{Key: "hazard", Heading: "水に弱くない？", Verdict: "データ不足", Findings: []string{"災害リスクのデータを十分に取得できませんでした。"}, Comment: "ハザードマップと現地の地形を再確認してください。"},
	{Key: "area", Heading: "どんな街？", Verdict: "データ不足", Findings: []string{"用途地域や街区データを十分に取得できませんでした。"}, Comment: "周辺環境は現地で確認した方が安全です。"},
	{Key: "convenience", Heading: "普段の生活はしやすい？", Verdict: "データ不足", Findings: []string{"生活利便データを十分に取得できませんでした。"}, Comment: "駅・病院・生活施設の距離感は地図でも再確認してください。"},
	{Key: "future", Heading: "将来も人が集まりそう？", Verdict: "データ不足", Findings: []string{"将来人口や駅利用データを十分に取得できませんでした。"}, Comment: "長期目線では追加の周辺調査が必要です。"},
}

func (r *SnapshotReport) Normalize() {
	if r.ReportName == "" {
		r.ReportName = DefaultReportName
	}
	if r.EnglishName == "" {
		r.EnglishName = DefaultEnglishName
	}
	if r.Title == "" {
		r.Title = fmt.Sprintf("%s %s", r.ResolvedAddress, r.ReportName)
	}
	if r.Subtitle == "" {
		r.Subtitle = "相場・水害・街のルール・生活利便・将来性を3分で確認"
	}
	r.Cards = normalizeCards(r.Cards)
	r.Sections = normalizeSections(r.Sections)
	if strings.TrimSpace(r.Summary) == "" {
		r.Summary = "一部のデータが不足しているため、現地確認と追加調査を前提に見る短いレポートです。"
	}
	r.Sources = normalizeStrings(r.Sources)
	if len(r.Sources) == 0 {
		r.Sources = []string{
			"MLIT 不動産情報ライブラリ API",
			"国土数値情報・都市計画 GIS データ",
		}
	}
	r.Disclaimers = normalizeStrings(r.Disclaimers)
	if len(r.Disclaimers) == 0 {
		r.Disclaimers = []string{
			"これは短時間の一次確認用レポートです。",
			"最終判断の前に現地確認と公的資料の再確認をしてください。",
		}
	}
}

func (r SnapshotReport) Validate() error {
	if r.Address == "" {
		return errors.New("report.address is required")
	}
	if len(r.Cards) != 5 {
		return fmt.Errorf("report.cards must contain 5 items, got %d", len(r.Cards))
	}
	if len(r.Sections) != 5 {
		return fmt.Errorf("report.sections must contain 5 items, got %d", len(r.Sections))
	}
	return nil
}

func normalizeCards(cards []Card) []Card {
	byKey := make(map[string]Card, len(cards))
	for _, card := range cards {
		key := cardKey(card)
		if key == "" {
			continue
		}
		byKey[key] = card
	}

	result := make([]Card, 0, len(defaultCards))
	for _, expected := range defaultCards {
		card, ok := byKey[expected.Key]
		if !ok {
			card = expected
		}
		if strings.TrimSpace(card.Key) == "" {
			card.Key = expected.Key
		}
		if strings.TrimSpace(card.Label) == "" {
			card.Label = expected.Label
		}
		if strings.TrimSpace(card.Rating) == "" {
			card.Rating = expected.Rating
		}
		if strings.TrimSpace(card.Summary) == "" {
			card.Summary = expected.Summary
		}
		result = append(result, card)
	}

	return result
}

func normalizeSections(sections []Section) []Section {
	byKey := make(map[string]Section, len(sections))
	for _, section := range sections {
		key := sectionKey(section)
		if key == "" {
			continue
		}
		byKey[key] = section
	}

	result := make([]Section, 0, len(defaultSections))
	for _, expected := range defaultSections {
		section, ok := byKey[expected.Key]
		if !ok {
			section = expected
		}
		if strings.TrimSpace(section.Key) == "" {
			section.Key = expected.Key
		}
		if strings.TrimSpace(section.Heading) == "" {
			section.Heading = expected.Heading
		}
		if strings.TrimSpace(section.Verdict) == "" {
			section.Verdict = expected.Verdict
		}
		section.Findings = normalizeStrings(section.Findings)
		if len(section.Findings) == 0 {
			section.Findings = expected.Findings
		}
		if strings.TrimSpace(section.Comment) == "" {
			section.Comment = expected.Comment
		}
		result = append(result, section)
	}

	return result
}

func normalizeStrings(items []string) []string {
	result := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}

func cardKey(card Card) string {
	if key := normalizeReportKey(card.Key); key != "" {
		return key
	}
	switch strings.TrimSpace(card.Label) {
	case "価格感":
		return "price"
	case "水害":
		return "hazard"
	case "街の性格":
		return "area"
	case "生活利便":
		return "convenience"
	case "将来性":
		return "future"
	default:
		return ""
	}
}

func sectionKey(section Section) string {
	if key := normalizeReportKey(section.Key); key != "" {
		return key
	}
	switch strings.TrimSpace(section.Heading) {
	case "高すぎない？":
		return "price"
	case "水に弱くない？":
		return "hazard"
	case "どんな街？":
		return "area"
	case "普段の生活はしやすい？":
		return "convenience"
	case "将来も人が集まりそう？":
		return "future"
	default:
		return ""
	}
}

func normalizeReportKey(key string) string {
	switch strings.TrimSpace(strings.ToLower(key)) {
	case "price":
		return "price"
	case "hazard":
		return "hazard"
	case "area":
		return "area"
	case "convenience":
		return "convenience"
	case "future":
		return "future"
	default:
		return ""
	}
}
