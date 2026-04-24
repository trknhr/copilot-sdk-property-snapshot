# copilot-sdk-property-snapshot

GitHub Copilot SDK を Go から使って、住所ベースの「買う前チェックレポート」を返すデモです。

ユーザーは GitHub OAuth でログインし、そのユーザー自身の Copilot 利用権限でレポートを生成します。レポート生成時には [`mlit-geospatial-mcp`](https://github.com/chirikuuka/mlit-geospatial-mcp) を MCP server として呼び出し、価格、水害、用途地域、学校区、医療、将来性のシグナルをまとめて返します。

## できること

- GitHub OAuth でログイン
- GitHub Copilot SDK の Go client から Copilot session を開始
- `mlit-geospatial-mcp/get_multi_api` を使って住所周辺の公的データを取得
- 「買う前にひとまず確認」という軽さを保ちつつ、比較的詳しい markdown レポートを生成
- ブラウザでそのままレポート表示

レポートの主な構成は次です。

- まず結論
- 価格の見え方
- 水害と災害リスク
- 街のルールと建ち方
- 普段の生活
- 将来性のサイン
- 現地で確認したいこと

## アーキテクチャ

1. ユーザーが住所を入力
2. 国土地理院の geocoder で緯度経度に変換
3. GitHub Copilot SDK で session を作成
4. `mlit-geospatial-mcp` を local MCP server として起動
5. `get_multi_api` で価格、公示地価、用途地域、学校区、医療、防火、液状化、洪水、DID などを取得
6. Go 側で facts を抽出して LLM に追加コンテキストとして渡す
7. markdown レポートを生成して UI に表示

この repo では Docker build 時に Copilot CLI を bundle するので、コンテナ実行では別 service を立てずに動かせます。

## 技術スタック

- Go
- GitHub Copilot SDK for Go
- GitHub OAuth App
- Docker / docker compose
- Python-based MCP server: `mlit-geospatial-mcp`
- GSI Address Search API

## 前提

- GitHub OAuth App を作成できること
- レポート生成ユーザーが GitHub Copilot を利用できること
- MLIT 不動産情報ライブラリ API key を持っていること
- Docker で動かすなら Docker / docker compose が使えること

## 参照した一次情報

- GitHub Copilot SDK docs: https://docs.github.com/en/copilot/how-tos/copilot-sdk
- GitHub OAuth for Copilot SDK: https://docs.github.com/en/copilot/how-tos/copilot-sdk/set-up-copilot-sdk/github-oauth
- Copilot SDK and MCP servers: https://docs.github.com/en/copilot/how-tos/copilot-sdk/use-copilot-sdk/mcp-servers
- Bundled CLI: https://docs.github.com/en/copilot/how-tos/copilot-sdk/set-up-copilot-sdk/bundled-cli
- Go SDK repository: https://github.com/github/copilot-sdk/tree/main/go
- `mlit-geospatial-mcp`: https://github.com/chirikuuka/mlit-geospatial-mcp

## セットアップ

### 1. この repo を clone

```bash
git clone https://github.com/trknhr/copilot-sdk-property-snapshot.git
cd copilot-sdk-property-snapshot
```

### 2. GitHub OAuth App を作成

GitHub の `Settings -> Developer settings -> OAuth Apps` から OAuth App を作成してください。

ローカル確認なら最低限これで足ります。

- Homepage URL: `http://localhost:8080`
- Authorization callback URL: `http://localhost:8080/auth/callback`

### 3. `.env` を作成

```bash
cp .env.example .env
```

最低限必要なのは次です。

```env
GITHUB_CLIENT_ID=...
GITHUB_CLIENT_SECRET=...
GITHUB_CALLBACK_URL=http://localhost:8080/auth/callback
LIBRARY_API_KEY=...
```

このアプリは起動時に `.env.local` と `.env` を自動で読み込みます。優先順位は `shell export > .env.local > .env` です。

### 4. 起動

#### Docker 推奨

```bash
docker compose up --build
```

その後、`http://localhost:8080` を開いて GitHub でログインします。

#### ローカル直接実行

ローカル実行では `copilot` CLI と `mlit-geospatial-mcp` を手元に用意してください。

```bash
go run ./cmd/property-snapshot
```

この場合は `.env` に追加で次が必要です。

```env
COPILOT_CLI_PATH=/absolute/path/to/copilot
MLIT_PYTHON_PATH=/absolute/path/to/mlit-geospatial-mcp/.venv/bin/python
MLIT_SERVER_PATH=/absolute/path/to/mlit-geospatial-mcp/src/server.py
```

## `.env` の主要項目

| Key | Required | Description |
| --- | --- | --- |
| `GITHUB_CLIENT_ID` | yes | GitHub OAuth App client ID |
| `GITHUB_CLIENT_SECRET` | yes | GitHub OAuth App client secret |
| `GITHUB_CALLBACK_URL` | yes | OAuth callback URL |
| `LIBRARY_API_KEY` | yes | MLIT 不動産情報ライブラリ API key |
| `COPILOT_MODEL` | no | 優先モデル。既定は `gpt-5` |
| `COPILOT_FALLBACK_MODELS` | no | 使えない場合の fallback。既定は `gpt-4.1` |
| `COPILOT_LOG_RAW_OUTPUT` | no | assistant 生出力をログに出す |
| `MLIT_LOG_LEVEL` | no | MCP server の log level |
| `MLIT_TIMEOUT` | no | MCP tool timeout |

詳細は `./.env.example` を見てください。

## レポート生成の考え方

この実装では、GeoJSON をそのまま LLM に解釈させるだけでは薄いレポートになりやすかったため、`get_multi_api` の返り値から Go 側で facts を抽出しています。たとえば次のような情報を先に拾っています。

- 公示地価のレンジ、中央値、前年比変動率
- 公示地点から見た駅距離の手がかり
- 用途地域、容積率、建ぺい率
- 洪水、高潮、津波、土砂災害、液状化のシグナル
- 小学校区、中学校区、学校、保育園、医療機関
- DID と将来人口メッシュ

これを追加コンテキストとして Copilot に渡すことで、「抽象的な感想」ではなく、ある程度根拠を持った markdown レポートを返しやすくしています。

## 取得対象 API

現時点では主に次を見ています。

- 不動産価格（取引価格・成約価格）
- 地価公示・地価調査
- 都市計画区域・区域区分
- 用途地域
- 小学校区 / 中学校区
- 学校
- 保育園・幼稚園等
- 医療機関
- 将来推計人口250mメッシュ
- 防火・準防火地域
- 図書館
- 地区計画
- 液状化の発生傾向図
- 洪水 / 高潮 / 津波 / 土砂災害
- 人口集中地区

## デバッグ

### assistant の生出力を見る

`.env` でこれを有効にします。

```env
COPILOT_LOG_RAW_OUTPUT=true
```

コンテナ実行ならログはこれです。

```bash
docker compose logs -f app
```

### MCP が本当にデータを返しているか確認する

確認用スクリプトを同梱しています。

```bash
docker compose exec app /opt/mlit-geospatial-mcp/.venv/bin/python /app/scripts/check_mlit_mcp.py \
  --address "東京都千代田区丸の内一丁目9番" \
  --verbose
```

フル payload を見たいときは `--raw` を付けてください。

## 現状の制約

- PoC なのでセッション保存はインメモリです
- geocoder は先頭候補寄りで、候補選択 UI はありません
- `ApproveAll` を使っているので permission control はまだ粗いです
- 住所によっては一部の MLIT API が空振りします
- `駅別乗降客数` API は upstream 側で不安定だったため、現状は外しています

## 今後やるなら

- セッション永続化
- geocoder 候補選択 UI
- deterministic な verdict layer の追加
- PDF 出力
- 保存済みレポートの再表示
- permission control の明示化

## License

この repo 自体の license を決める場合は、別途 `LICENSE` を追加してください。現状は未設定です。
