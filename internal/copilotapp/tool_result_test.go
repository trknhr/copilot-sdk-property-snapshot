package copilotapp

import (
	"strings"
	"testing"

	"propertysnapshot/internal/geocode"
)

func TestSummarizeToolResult(t *testing.T) {
	raw := `{
		"status":"success",
		"data":{
			"api_results":[
				null,
				{
					"file_name":"地価公示・地価調査のポイント（点）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{
							"u_current_years_price_ja":"36,800,000(円/㎡)",
							"year_on_year_change_rate":"0.3",
							"nearest_station_name_ja":"東京",
							"u_road_distance_to_nearest_station_name_ja":"0m",
							"regulations_use_category_name_ja":"商業地域",
							"current_usage_status_of_surrounding_land_name_ja":"大規模ビル中心の商業地域"
						}},
						{"properties":{
							"u_current_years_price_ja":"8,680,000(円/㎡)",
							"year_on_year_change_rate":"4.3",
							"nearest_station_name_ja":"日本橋",
							"u_road_distance_to_nearest_station_name_ja":"160m",
							"regulations_use_category_name_ja":"商業地域",
							"current_usage_status_of_surrounding_land_name_ja":"中高層の店舗、事務所ビルが建ち並ぶ商業地域"
						}}
					]}
				},
				{
					"file_name":"都市計画決定GISデータ（都市計画区域_区域区分）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"area_classification_ja":"都市計画区域"}},
						{"properties":{"area_classification_ja":"市街化区域"}}
					]}
				},
				{
					"file_name":"都市計画決定GISデータ（用途地域）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"use_area_ja":"商業地域","u_floor_area_ratio_ja":"900%","u_building_coverage_ratio_ja":"80%"}}
					]}
				},
				{
					"file_name":"国土数値情報（小学校区）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"A27_004_ja":"千代田小学校"}}
					]}
				},
				{
					"file_name":"国土数値情報（中学校区）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"A32_004_ja":"九段中等教育学校"}}
					]}
				},
				{
					"file_name":"国土数値情報（学校）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"P29_004_ja":"中央区立城東小学校"}}
					]}
				},
				{
					"file_name":"国土数値情報（保育園・幼稚園等）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"preSchoolName_ja":"キッズスクウェア丸の内東京ビル"}}
					]}
				},
				{
					"file_name":"国土数値情報（医療機関）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"P04_001_name_ja":"診療所"}},
						{"properties":{"P04_001_name_ja":"診療所"}},
						{"properties":{"P04_001_name_ja":"歯科診療所"}}
					]}
				},
				null,
				{
					"file_name":"都市計画決定GISデータ（防火・準防火地域）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"fire_prevention_ja":"防火地域"}}
					]}
				},
				null,
				{
					"file_name":"都市計画決定GISデータ（地区計画）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"plan_name":"大手町・丸の内・有楽町地区地区計画"}}
					]}
				},
				{
					"file_name":"国土交通省都市局（地形区分に基づく液状化の発生傾向図）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"liquefaction_tendency_level":3,"note":"やや液状化しやすい","topographic_classification_name_ja":"砂州・砂礫州"}}
					]}
				},
				{
					"file_name":"国土数値情報（洪水浸水想定区域（想定最大規模））.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"A31a_202":"荒川"}}
					]}
				},
				null,
				null,
				null,
				{
					"file_name":"国土数値情報（人口集中地区）.geojson",
					"data":{"type":"FeatureCollection","features":[
						{"properties":{"A16_005":66680,"A16_006":11.66,"A16_011":2020}}
					]}
				}
			]
		}
	}`

	summary, capturedRaw := summarizeToolResult(raw)
	if capturedRaw == "" {
		t.Fatal("expected raw payload to be captured")
	}
	for _, expected := range []string{
		"公示地価の比較対象は 2 件",
		"用途地域は 商業地域",
		"小学校区は 千代田小学校",
		"液状化傾向レベル 3",
		"人口集中地区（DID）に該当",
	} {
		if !strings.Contains(summary, expected) {
			t.Fatalf("expected %q in summary, got %q", expected, summary)
		}
	}

	insights := extractToolInsights(raw)
	if !strings.Contains(insights.Appendix, "## 取得できた主なデータ") {
		t.Fatalf("expected appendix heading, got %q", insights.Appendix)
	}
}

func TestParseMarkdownReportStripsCodeFence(t *testing.T) {
	report, err := parseMarkdownReport("```markdown\n## 結論\n- 価格感: 標準\n```", dummyLocation())
	if err != nil {
		t.Fatalf("parseMarkdownReport returned error: %v", err)
	}
	if !strings.Contains(report.Markdown, "## 結論") {
		t.Fatalf("expected markdown body to be preserved, got %q", report.Markdown)
	}
}

func dummyLocation() geocode.Result {
	return geocode.Result{
		Query:           "東京都千代田区丸の内一丁目9番",
		ResolvedAddress: "東京都千代田区丸の内一丁目9番",
		Lat:             35.681252,
		Lon:             139.767242,
	}
}
