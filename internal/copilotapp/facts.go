package copilotapp

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"propertysnapshot/internal/report"
)

var snapshotAPINameByID = map[int]string{
	1:  "不動産価格（取引価格・成約価格）",
	3:  "地価公示・地価調査",
	4:  "都市計画区域・区域区分",
	5:  "用途地域",
	7:  "小学校区",
	8:  "中学校区",
	9:  "学校",
	10: "保育園・幼稚園等",
	11: "医療機関",
	13: "将来推計人口250mメッシュ",
	14: "防火・準防火地域",
	17: "図書館",
	23: "地区計画",
	25: "液状化の発生傾向図",
	26: "洪水浸水想定区域",
	27: "高潮浸水想定区域",
	28: "津波浸水想定",
	29: "土砂災害警戒区域",
	30: "人口集中地区",
}

type toolInsights struct {
	Raw      string
	Summary  string
	Appendix string
}

type apiDataset struct {
	APIID    int
	Label    string
	FileName string
	Data     any
}

type factSection struct {
	Title   string
	Bullets []string
}

func extractToolInsights(toolResult any) toolInsights {
	raw := stringifyToolResult(toolResult)
	if raw == "" {
		return toolInsights{}
	}

	datasets, err := decodeAPIDatasets(raw)
	if err != nil {
		return toolInsights{Raw: raw}
	}

	sections := buildFactSections(datasets)
	return toolInsights{
		Raw:      raw,
		Summary:  renderFactSummary(sections),
		Appendix: renderFactAppendix(sections),
	}
}

func summarizeToolResult(toolResult any) (string, string) {
	insights := extractToolInsights(toolResult)
	return insights.Summary, insights.Raw
}

func decodeAPIDatasets(raw string) ([]apiDataset, error) {
	var decoded map[string]any
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		return nil, err
	}

	data, _ := decoded["data"].(map[string]any)
	apiResults, _ := data["api_results"].([]any)
	if len(apiResults) == 0 {
		return nil, nil
	}

	datasets := make([]apiDataset, 0, len(apiResults))
	for index, item := range apiResults {
		apiID := 0
		if index < len(report.SnapshotTargetAPIs) {
			apiID = report.SnapshotTargetAPIs[index]
		}

		dataset := apiDataset{
			APIID: apiID,
			Label: snapshotAPINameByID[apiID],
		}

		if entry, ok := item.(map[string]any); ok {
			dataset.FileName, _ = entry["file_name"].(string)
			dataset.Data = entry["data"]
		}

		datasets = append(datasets, dataset)
	}

	return datasets, nil
}

func buildFactSections(datasets []apiDataset) []factSection {
	sections := []factSection{
		{Title: "価格とアクセス", Bullets: buildPriceBullets(datasets)},
		{Title: "街のルール", Bullets: buildRuleBullets(datasets)},
		{Title: "水害と災害リスク", Bullets: buildHazardBullets(datasets)},
		{Title: "生活利便", Bullets: buildDailyLifeBullets(datasets)},
		{Title: "将来性のサイン", Bullets: buildFutureBullets(datasets)},
	}

	filtered := make([]factSection, 0, len(sections))
	for _, section := range sections {
		section.Bullets = normalizeStrings(section.Bullets)
		if len(section.Bullets) == 0 {
			continue
		}
		filtered = append(filtered, section)
	}
	return filtered
}

func buildPriceBullets(datasets []apiDataset) []string {
	var bullets []string

	transaction := datasetByAPIID(datasets, 1)
	switch {
	case transaction.errorMessage() != "":
		bullets = append(bullets, fmt.Sprintf("近隣の取引価格データはエラーで取得できなかった（%s）。", transaction.errorMessage()))
	case transaction.featureCount() > 0:
		bullets = append(bullets, fmt.Sprintf("近隣の取引価格・成約価格は %d 件取得できた。", transaction.featureCount()))
	default:
		bullets = append(bullets, "近隣の取引価格・成約価格は今回の検索条件では見つからなかった。")
	}

	publicLand := datasetByAPIID(datasets, 3)
	props := publicLand.featureProps()
	if len(props) == 0 {
		if publicLand.errorMessage() != "" {
			bullets = append(bullets, fmt.Sprintf("公示地価データはエラーで取得できなかった（%s）。", publicLand.errorMessage()))
		}
		return bullets
	}

	prices := make([]int64, 0, len(props))
	changes := make([]float64, 0, len(props))
	stationDistances := map[string]int{}
	useCategories := make([]string, 0, len(props))
	surroundingUses := make([]string, 0, len(props))

	for _, prop := range props {
		if price, ok := parseLeadingInt64(asString(prop["u_current_years_price_ja"])); ok {
			prices = append(prices, price)
		}
		if change, ok := parseFlexibleFloat(prop["year_on_year_change_rate"]); ok {
			changes = append(changes, change)
		}
		if station := strings.TrimSpace(asString(prop["nearest_station_name_ja"])); station != "" {
			if distance, ok := parseDistanceMeters(asString(prop["u_road_distance_to_nearest_station_name_ja"])); ok {
				current, seen := stationDistances[station]
				if !seen || distance < current {
					stationDistances[station] = distance
				}
			}
		}
		if value := strings.TrimSpace(asString(prop["regulations_use_category_name_ja"])); value != "" {
			useCategories = append(useCategories, value)
		}
		if value := strings.TrimSpace(asString(prop["current_usage_status_of_surrounding_land_name_ja"])); value != "" {
			surroundingUses = append(surroundingUses, value)
		}
	}

	if len(prices) > 0 {
		slices.Sort(prices)
		bullets = append(bullets, fmt.Sprintf(
			"公示地価の比較対象は %d 件で、価格レンジは %s〜%s/㎡、中央値は %s/㎡。",
			len(prices),
			formatInt64WithCommas(prices[0])+"円",
			formatInt64WithCommas(prices[len(prices)-1])+"円",
			formatInt64WithCommas(medianInt64(prices))+"円",
		))
	}

	if len(changes) > 0 {
		sort.Float64s(changes)
		bullets = append(bullets, fmt.Sprintf(
			"公示地価の前年変動率は %s〜%s で、地点ごとの差はあるが全体には弱くない。",
			formatSignedPercent(changes[0]),
			formatSignedPercent(changes[len(changes)-1]),
		))
	}

	if examples := formatStationExamples(stationDistances, 4); examples != "" {
		bullets = append(bullets, fmt.Sprintf("公示地価ポイント上の最寄り駅の目安は %s。", examples))
	}

	if values := joinUnique(useCategories, 2, " / "); values != "" {
		bullets = append(bullets, fmt.Sprintf("公示地価ポイント上の用途は %s に寄っている。", values))
	}

	if examples := joinUnique(surroundingUses, 2, " / "); examples != "" {
		bullets = append(bullets, fmt.Sprintf("周辺の土地利用の記述は %s といった内容だった。", examples))
	}

	return bullets
}

func buildRuleBullets(datasets []apiDataset) []string {
	var bullets []string

	if values := joinUnique(datasetByAPIID(datasets, 4).propertyValues("area_classification_ja"), 3, " / "); values != "" {
		bullets = append(bullets, fmt.Sprintf("都市計画上の区分は %s。", values))
	}

	useArea := joinUnique(datasetByAPIID(datasets, 5).propertyValues("use_area_ja"), 2, " / ")
	far := joinUnique(datasetByAPIID(datasets, 5).propertyValues("u_floor_area_ratio_ja"), 2, " / ")
	bcr := joinUnique(datasetByAPIID(datasets, 5).propertyValues("u_building_coverage_ratio_ja"), 2, " / ")
	if useArea != "" || far != "" || bcr != "" {
		parts := make([]string, 0, 3)
		if useArea != "" {
			parts = append(parts, "用途地域は "+useArea)
		}
		if far != "" {
			parts = append(parts, "容積率は "+far)
		}
		if bcr != "" {
			parts = append(parts, "建ぺい率は "+bcr)
		}
		bullets = append(bullets, strings.Join(parts, "、")+"。")
	}

	if values := joinUnique(datasetByAPIID(datasets, 14).propertyValues("fire_prevention_ja"), 2, " / "); values != "" {
		bullets = append(bullets, fmt.Sprintf("防火・準防火の指定は %s。", values))
	}

	if values := joinUnique(datasetByAPIID(datasets, 23).propertyValues("plan_name"), 2, " / "); values != "" {
		bullets = append(bullets, fmt.Sprintf("地区計画は %s。", values))
	}

	return bullets
}

func buildHazardBullets(datasets []apiDataset) []string {
	var bullets []string

	flood := datasetByAPIID(datasets, 26)
	if flood.featureCount() > 0 {
		rivers := joinUnique(flood.propertyValues("A31a_202"), 3, " / ")
		if rivers != "" {
			bullets = append(bullets, fmt.Sprintf("想定最大規模の洪水浸水想定区域に該当し、参照河川は %s。", rivers))
		} else {
			bullets = append(bullets, "想定最大規模の洪水浸水想定区域に該当した。")
		}
	} else {
		bullets = append(bullets, "洪水浸水想定区域の重なりは今回の検索条件では確認できなかった。")
	}

	bullets = append(bullets, describeBinaryHazard(datasetByAPIID(datasets, 27), "高潮浸水想定区域"))
	bullets = append(bullets, describeBinaryHazard(datasetByAPIID(datasets, 28), "津波浸水想定"))
	bullets = append(bullets, describeBinaryHazard(datasetByAPIID(datasets, 29), "土砂災害警戒区域"))

	liquefaction := datasetByAPIID(datasets, 25)
	if liquefaction.featureCount() > 0 {
		notes := joinUnique(liquefaction.propertyValues("note"), 2, " / ")
		topography := joinUnique(liquefaction.propertyValues("topographic_classification_name_ja"), 2, " / ")
		levels := uniqueInts(liquefaction.propertyValues("liquefaction_tendency_level"))
		parts := make([]string, 0, 3)
		if len(levels) > 0 {
			parts = append(parts, fmt.Sprintf("液状化傾向レベル %d", levels[0]))
		}
		if notes != "" {
			parts = append(parts, notes)
		}
		if topography != "" {
			parts = append(parts, "地形区分は "+topography)
		}
		if len(parts) > 0 {
			bullets = append(bullets, strings.Join(parts, "、")+"。")
		}
	}

	return normalizeStrings(bullets)
}

func buildDailyLifeBullets(datasets []apiDataset) []string {
	var bullets []string

	medical := datasetByAPIID(datasets, 11)
	if count := medical.featureCount(); count > 0 {
		breakdown := formatCountBreakdown(medical.propertyValues("P04_001_name_ja"), 3)
		if breakdown != "" {
			bullets = append(bullets, fmt.Sprintf("医療機関は %d 件あり、内訳は %s。", count, breakdown))
		} else {
			bullets = append(bullets, fmt.Sprintf("医療機関は %d 件確認できた。", count))
		}
	}

	if values := joinUnique(datasetByAPIID(datasets, 7).propertyValues("A27_004_ja"), 2, " / "); values != "" {
		bullets = append(bullets, fmt.Sprintf("小学校区は %s。", values))
	}

	if values := joinUnique(datasetByAPIID(datasets, 8).propertyValues("A32_004_ja"), 2, " / "); values != "" {
		bullets = append(bullets, fmt.Sprintf("中学校区は %s。", values))
	}

	schools := datasetByAPIID(datasets, 9)
	if count := schools.featureCount(); count > 0 {
		if examples := joinUnique(schools.propertyValues("P29_004_ja"), 2, " / "); examples != "" {
			bullets = append(bullets, fmt.Sprintf("近接する学校データは %d 件で、例として %s がある。", count, examples))
		}
	}

	preschools := datasetByAPIID(datasets, 10)
	if count := preschools.featureCount(); count > 0 {
		if examples := joinUnique(preschools.propertyValues("preSchoolName_ja"), 2, " / "); examples != "" {
			bullets = append(bullets, fmt.Sprintf("保育園・幼稚園等は %d 件で、例として %s がある。", count, examples))
		} else {
			bullets = append(bullets, fmt.Sprintf("保育園・幼稚園等は %d 件確認できた。", count))
		}
	}

	libraries := datasetByAPIID(datasets, 17)
	switch {
	case libraries.featureCount() > 0:
		bullets = append(bullets, fmt.Sprintf("図書館は %d 件確認できた。", libraries.featureCount()))
	case libraries.errorMessage() != "":
		bullets = append(bullets, fmt.Sprintf("図書館データはエラーで取得できなかった（%s）。", libraries.errorMessage()))
	default:
		bullets = append(bullets, "図書館データは今回の近接範囲では確認できなかった。")
	}

	return bullets
}

func buildFutureBullets(datasets []apiDataset) []string {
	var bullets []string

	did := datasetByAPIID(datasets, 30)
	if did.featureCount() > 0 {
		population := joinUnique(did.propertyValues("A16_005"), 1, "")
		area := joinUnique(did.propertyValues("A16_006"), 1, "")
		year := joinUnique(did.propertyValues("A16_011"), 1, "")
		parts := make([]string, 0, 4)
		parts = append(parts, "人口集中地区（DID）に該当")
		if year != "" && population != "" {
			parts = append(parts, fmt.Sprintf("%s年時点の人口は %s人", year, formatNumberString(population)))
		}
		if area != "" {
			parts = append(parts, fmt.Sprintf("面積は %skm2", area))
		}
		bullets = append(bullets, strings.Join(parts, "、")+"。")
	}

	popMesh := datasetByAPIID(datasets, 13)
	switch {
	case popMesh.featureCount() > 0:
		bullets = append(bullets, fmt.Sprintf("将来推計人口250mメッシュは %d 件取得できた。", popMesh.featureCount()))
	case popMesh.errorMessage() != "":
		bullets = append(bullets, fmt.Sprintf("将来推計人口250mメッシュはエラーで取得できなかった（%s）。", popMesh.errorMessage()))
	default:
		bullets = append(bullets, "将来推計人口250mメッシュは今回の地点では返らなかった。")
	}

	publicLand := datasetByAPIID(datasets, 3)
	changes := make([]float64, 0, publicLand.featureCount())
	for _, prop := range publicLand.featureProps() {
		if change, ok := parseFlexibleFloat(prop["year_on_year_change_rate"]); ok {
			changes = append(changes, change)
		}
	}
	if len(changes) > 0 {
		sort.Float64s(changes)
		bullets = append(bullets, fmt.Sprintf(
			"周辺の公示地価変動率は %s〜%s で、価格面では弱いエリアではない。",
			formatSignedPercent(changes[0]),
			formatSignedPercent(changes[len(changes)-1]),
		))
	}

	return bullets
}

func renderFactSummary(sections []factSection) string {
	if len(sections) == 0 {
		return ""
	}

	lines := []string{
		"Use these extracted MLIT facts directly in the report. Quote concrete numbers where available.",
	}
	for _, section := range sections {
		lines = append(lines, section.Title+":")
		for _, bullet := range section.Bullets {
			lines = append(lines, "- "+bullet)
		}
	}
	lines = append(lines, "If some datasets are missing, explain that section specifically instead of collapsing the whole report into データ不足.")
	return strings.Join(lines, "\n")
}

func renderFactAppendix(sections []factSection) string {
	if len(sections) == 0 {
		return ""
	}

	lines := []string{"## 取得できた主なデータ"}
	for _, section := range sections {
		lines = append(lines, "### "+section.Title)
		for _, bullet := range section.Bullets {
			lines = append(lines, "- "+bullet)
		}
		lines = append(lines, "")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func datasetByAPIID(datasets []apiDataset, apiID int) apiDataset {
	for _, dataset := range datasets {
		if dataset.APIID == apiID {
			return dataset
		}
	}
	return apiDataset{
		APIID: apiID,
		Label: snapshotAPINameByID[apiID],
	}
}

func (d apiDataset) featureCount() int {
	return len(d.featureProps())
}

func (d apiDataset) featureProps() []map[string]any {
	typed, ok := d.Data.(map[string]any)
	if !ok {
		return nil
	}
	if typed["type"] != "FeatureCollection" {
		return nil
	}
	features, _ := typed["features"].([]any)
	props := make([]map[string]any, 0, len(features))
	for _, feature := range features {
		entry, ok := feature.(map[string]any)
		if !ok {
			continue
		}
		properties, _ := entry["properties"].(map[string]any)
		if len(properties) == 0 {
			continue
		}
		props = append(props, properties)
	}
	return props
}

func (d apiDataset) errorMessage() string {
	typed, ok := d.Data.(map[string]any)
	if !ok {
		return ""
	}
	message, _ := typed["error"].(string)
	return strings.TrimSpace(message)
}

func (d apiDataset) propertyValues(key string) []string {
	values := make([]string, 0, d.featureCount())
	for _, prop := range d.featureProps() {
		if value := strings.TrimSpace(asString(prop[key])); value != "" {
			values = append(values, value)
		}
	}
	return values
}

func describeBinaryHazard(dataset apiDataset, label string) string {
	switch {
	case dataset.featureCount() > 0:
		return label + "に該当する可能性がある。"
	case dataset.errorMessage() != "":
		return fmt.Sprintf("%sはエラーで取得できなかった（%s）。", label, dataset.errorMessage())
	default:
		return label + "の重なりは今回の検索条件では確認できなかった。"
	}
}

func formatStationExamples(distances map[string]int, limit int) string {
	if len(distances) == 0 {
		return ""
	}

	type stationDistance struct {
		name     string
		distance int
	}

	items := make([]stationDistance, 0, len(distances))
	for name, distance := range distances {
		items = append(items, stationDistance{name: name, distance: distance})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].distance == items[j].distance {
			return items[i].name < items[j].name
		}
		return items[i].distance < items[j].distance
	})

	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}

	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, fmt.Sprintf("%s %dm", item.name, item.distance))
	}
	return strings.Join(parts, " / ")
}

func formatCountBreakdown(values []string, limit int) string {
	counter := map[string]int{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		counter[value]++
	}
	if len(counter) == 0 {
		return ""
	}

	type counted struct {
		label string
		count int
	}
	items := make([]counted, 0, len(counter))
	for label, count := range counter {
		items = append(items, counted{label: label, count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].count == items[j].count {
			return items[i].label < items[j].label
		}
		return items[i].count > items[j].count
	})
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}

	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, fmt.Sprintf("%s %d件", item.label, item.count))
	}
	return strings.Join(parts, "、")
}

func joinUnique(values []string, limit int, separator string) string {
	values = normalizeStrings(values)
	if limit > 0 && len(values) > limit {
		values = values[:limit]
	}
	if len(values) == 0 {
		return ""
	}
	return strings.Join(values, separator)
}

func normalizeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}
	return normalized
}

func uniqueInts(values []string) []int {
	seen := map[int]struct{}{}
	items := make([]int, 0, len(values))
	for _, value := range values {
		number, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			continue
		}
		if _, ok := seen[number]; ok {
			continue
		}
		seen[number] = struct{}{}
		items = append(items, number)
	}
	slices.Sort(items)
	return items
}

func parseDistanceMeters(value string) (int, bool) {
	value = strings.TrimSpace(strings.TrimSuffix(value, "m"))
	if value == "" {
		return 0, false
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, false
	}
	return number, true
}

func parseLeadingInt64(value string) (int64, bool) {
	var builder strings.Builder
	for _, r := range value {
		if (r >= '0' && r <= '9') || r == ',' {
			builder.WriteRune(r)
		}
	}
	cleaned := strings.ReplaceAll(builder.String(), ",", "")
	if cleaned == "" {
		return 0, false
	}
	number, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil {
		return 0, false
	}
	return number, true
}

func parseFlexibleFloat(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case string:
		text := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(typed), "%"))
		if text == "" {
			return 0, false
		}
		number, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return 0, false
		}
		return number, true
	default:
		return 0, false
	}
}

func medianInt64(values []int64) int64 {
	if len(values) == 0 {
		return 0
	}
	middle := len(values) / 2
	if len(values)%2 == 1 {
		return values[middle]
	}
	return int64(math.Round(float64(values[middle-1]+values[middle]) / 2))
}

func formatSignedPercent(value float64) string {
	if value >= 0 {
		return fmt.Sprintf("+%.1f%%", value)
	}
	return fmt.Sprintf("%.1f%%", value)
}

func formatInt64WithCommas(value int64) string {
	text := strconv.FormatInt(value, 10)
	if len(text) <= 3 {
		return text
	}
	var parts []string
	for len(text) > 3 {
		parts = append(parts, text[len(text)-3:])
		text = text[:len(text)-3]
	}
	parts = append(parts, text)
	slices.Reverse(parts)
	return strings.Join(parts, ",")
}

func formatNumberString(value string) string {
	if number, ok := parseLeadingInt64(value); ok {
		return formatInt64WithCommas(number)
	}
	return strings.TrimSpace(value)
}

func asString(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	default:
		return fmt.Sprint(typed)
	}
}
