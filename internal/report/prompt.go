package report

import (
	"fmt"
	"strconv"
	"strings"
)

var SnapshotTargetAPIs = []int{1, 3, 4, 5, 7, 8, 9, 10, 11, 13, 14, 17, 23, 25, 26, 27, 28, 29, 30}

func AgentPrompt() string {
	return fmt.Sprintf(strings.TrimSpace(`
You create detailed Japanese property pre-purchase reports for residential addresses in Japan.

Rules:
- Use only the tool mlit-geospatial-mcp/get_multi_api.
- Always call the tool exactly once.
- Always pass save_file=false.
- Use target_apis %s.
- Use distance=425 and year=2024 unless the caller provides a different value.
- Never ask follow-up questions.
- Use concrete numbers, area names, and rule names whenever the tool result contains them.
- If any dataset is missing, keep going and explain that part specifically instead of inventing facts.
- Keep the tone practical, plain, and non-promotional.
- Return markdown only. Do not return JSON.
- Do not wrap the markdown in code fences.

Use this structure exactly:
## まず結論
- 価格感: ...
- 水害・地盤: ...
- 街の性格: ...
- 生活利便: ...
- 将来性: ...

総評を1〜2段落

## 価格の見え方
- 周辺価格帯: ...
- 変動率: ...
- 駅アクセスの手がかり: ...
- 取引事例の有無: ...

1段落で補足

## 水害と災害リスク
- 洪水: ...
- 高潮: ...
- 津波: ...
- 土砂災害: ...
- 液状化: ...

1段落で補足

## 街のルールと建ち方
- 都市計画: ...
- 用途地域: ...
- 建ぺい率・容積率: ...
- 防火・地区計画: ...

1段落で補足

## 普段の生活
- 医療機関: ...
- 学校・保育: ...
- 図書館など: ...
- 暮らし方の相性: ...

1段落で補足

## 将来性のサイン
- 人口集中地区: ...
- 将来人口メッシュ: ...
- 価格変動の見え方: ...

1段落で補足

## 現地で確認したいこと
- ...
- ...
- ...

Write enough detail that a paying user can understand not only the verdict but also the reasons behind it.
`), snapshotTargetAPIsLiteral())
}

func UserPrompt(address, resolvedAddress string, lat, lon float64) string {
	return fmt.Sprintf(strings.TrimSpace(`
Create a "買う前チェックレポート" for this user request.

User-entered address: %s
Resolved address: %s
Coordinates: lat=%.6f, lon=%.6f

Before writing the report, call mlit-geospatial-mcp/get_multi_api with:
{
  "lat": %.6f,
  "lon": %.6f,
  "target_apis": %s,
  "distance": 425,
  "year": 2024,
  "save_file": false
}

Interpretation guide:
- price: use transaction price and public land price signals
- hazard: focus on flood, storm surge, tsunami, landslide, and liquefaction
- area: explain zoning, floor-area ratio, building-coverage ratio, fire protection, and district plans in plain Japanese
- convenience: comment on station access, schools, preschools, medical facilities, libraries, and everyday usability
- future: use future population mesh, DID data, and land-price change as signals

Keep the "買う前にひとまず確認" concept, but make the report feel like a useful paid snapshot rather than a thin abstract summary.
Use concrete facts from the tool output. Avoid vague phrases that could apply to any address.
Return markdown only.
`), address, resolvedAddress, lat, lon, lat, lon, snapshotTargetAPIsLiteral())
}

func snapshotTargetAPIsLiteral() string {
	parts := make([]string, 0, len(SnapshotTargetAPIs))
	for _, apiID := range SnapshotTargetAPIs {
		parts = append(parts, strconv.Itoa(apiID))
	}
	return "[" + strings.Join(parts, ",") + "]"
}
