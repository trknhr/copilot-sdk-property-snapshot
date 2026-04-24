---
title: "GitHub Copilot SDK + MCP + Goで「買う前チェックレポート」を作って学んだこと"
emoji: "🏠"
type: "tech"
topics: ["githubcopilot", "copilotsdk", "go", "mcp", "docker"]
published: false
---

# はじめに

Zenn の [記事投稿コンテスト「GitHub Copilot 活用選手権」](https://zenn.dev/contests/github-2026-spring) を見て、GitHub Copilot SDK を使った小さな Web アプリを作ってみました。

テーマは、住所を入れると「その場所を買う前にざっくり確認する」ための短いレポートを返す PoC です。

使った構成は次の通りです。

- フロントはシンプルな Web UI
- バックエンドは Go
- ユーザー認証は GitHub OAuth
- 推論の実行は GitHub Copilot SDK
- 外部データは `mlit-geospatial-mcp`

実装してみて面白かったのは、単に SDK をつなぐよりも、

- Copilot SDK と CLI の関係
- Docker での動かし方
- MCP の切り分け方法
- LLM に「厳密 JSON」を返させる難しさ

の方がずっと学びになったことでした。

この記事では、最終コードの紹介というより、**Go + Copilot SDK + MCP を実際に動かして見えた設計判断とハマりどころ**をまとめます。

# 作ったもの

入力は住所だけです。

たとえば `東京都千代田区丸の内一丁目9番` を入れると、

- 周辺の価格感
- 洪水系のハザード
- 用途地域ベースの街の性格
- 駅距離などから見た生活利便
- 人口集中地区などから見た将来性

を短いレポートとして返します。

データ自体は国土交通省系 API を直接叩くのではなく、MCP サーバーとして公開されている [`chirikuuka/mlit-geospatial-mcp`](https://github.com/chirikuuka/mlit-geospatial-mcp) を使いました。

# アーキテクチャ

大まかな流れはこうです。

1. ブラウザで住所を入力する
2. Go バックエンドが国土地理院 geocoder で緯度経度に変換する
3. GitHub OAuth で取得したユーザー token を使って Copilot SDK セッションを作る
4. SDK から `mlit-geospatial-mcp/get_multi_api` を呼ぶ
5. 返ってきたデータをもとにレポート本文を生成する

最初は「Copilot SDK を使うなら SDK が全部やってくれるだろう」と思っていましたが、実際にはもう少し現実的な構成理解が必要でした。

# 学び1: Copilot SDK は CLI とセットで考えた方がよかった

最初にハマったのはここです。

Go の GitHub Copilot SDK を使うなら、SDK が直接モデルを叩くイメージを持ちがちですが、実際には **Copilot CLI を土台として使う設計** でした。

つまり役割はだいたいこうです。

- GitHub OAuth token: 認証主体
- Copilot SDK: Go からセッションを扱うラッパ
- Copilot CLI: 実際のランタイム

この理解がないまま進めると、`copilot` コマンドが見つからずに落ちたときに「SDK の設定が悪いのか？」と迷います。

今回の PoC では最終的に、**アプリ用コンテナに Copilot CLI を埋め込む構成**にしました。

理由は、ユーザーごとの GitHub OAuth token をそのまま使いたかったからです。

shared な headless CLI service を別コンテナで立てる構成も考えましたが、今回の目的では「誰の Copilot 利用として扱うか」が曖昧になりやすかったので見送りました。

# 学び2: Docker では「同梱する CLI」と「別 service の CLI」を要件で分けるべきだった

Docker 化で考えた選択肢は大きく 2 つでした。

- `app + copilot-cli` の 2 service 構成
- `app` コンテナ内に Copilot CLI を埋め込む構成

今回のように、

- Web アプリとして提供したい
- ただし認証主体はユーザーごとにしたい

というケースでは、**app コンテナに CLI を持たせる方が自然**でした。

逆に、

- 社内サービスとして 1 つの実行主体でよい
- サービス側の token でまとめて動かしたい

なら headless CLI を別 service に分ける方が運用しやすいと思います。

「Docker では別 service に分けるのが正義」と思い込みやすいのですが、Copilot SDK まわりは**認証主体の設計**の方が先でした。

# 学び3: MCP の切り分けコマンドを用意すると、LLM とツールの責任がすぐ分かる

途中で UI にはずっと `データ不足` が出ていました。

最初は `mlit-geospatial-mcp` 側が空なのかと思ったのですが、実際にはそうではありませんでした。

切り分けのために、コンテナ内で MCP ツールを直接叩く確認スクリプトを用意しました。

```bash
docker compose exec app /opt/mlit-geospatial-mcp/.venv/bin/python /app/scripts/check_mlit_mcp.py \
  --address "東京都千代田区丸の内一丁目9番" \
  --target-apis 3,5,15,26,30 \
  --timeout 30
```

これで分かったのは、

- 地価公示・地価調査のポイント: `7 features`
- 用途地域: `1 feature`
- 洪水浸水想定区域: `1 feature`
- 人口集中地区: `1 feature`

は返っていることでした。

一方で `駅別乗降客数` は、

`cannot access local variable 'target_geom' where it is not associated with a value`

という upstream 側エラーで落ちていました。

この時点で、

- MCP が全滅しているわけではない
- 少なくとも主要データは取れている
- `データ不足` の原因は別にある

と切れたのはかなり大きかったです。

MCP を使うなら、**LLM を介さずツールだけ叩く導線**は最初から作っておいた方がいいと感じました。

# 学び4: 「厳密な JSON を返させる」より「markdown を返させる」方が PoC では強かった

今回いちばん大きかった学びはここです。

最初のレポート生成は、LLM に厳密な JSON schema を返させる設計にしていました。

やりたかったこと自体は分かりやすいです。

- 5 枚のカードを出したい
- 3 ページ相当のセクションに分けたい
- 後で PDF にもしやすい

ただ、実際に動かしてみると、

- MCP からはデータが返っている
- なのにモデル出力は sparse
- 不足分はアプリ側の Normalize で `データ不足` に埋まる

という状態になりました。

つまり失敗地点は、

`MCP -> LLM -> strict JSON`

の最後でした。

PoC で欲しかったのは「機械可読な構造」よりも「人間が読めるレポート」だったので、途中で割り切って **本文は markdown を返す** 形に切り替えました。

切り替え後は、

- LLM には markdown の本文だけ返させる
- 住所や座標のようなメタデータは Go 側で付ける
- フロントでは markdown renderer で表示する

という構成です。

この変更だけで、モデル出力の失敗耐性はかなり上がりました。

実装してみると、PoC 初期段階では

- 厳密 JSON
- 5 カード完全構造化
- UI と 1 対 1 の schema

をいきなり狙うより、

- 本文は markdown
- 必須メタデータだけ構造化

の方が圧倒的に進めやすいです。

# 学び5: 生出力をログに出しておくと、設計の判断が速くなる

`データ不足` が続いたとき、最終的に欲しかったのは「実際に LLM が何を返しているか」でした。

そこで app コンテナのログに assistant の raw 出力をそのまま流すようにしました。

```bash
docker compose logs -f app
```

こうしておくと、

- JSON parse に失敗しているのか
- JSON 自体はあるが項目が足りないのか
- markdown なら十分読めるのか

がすぐ分かります。

LLM を挟んだアプリでは、**失敗時のログは例外メッセージだけでは足りない**です。

最終的な生成物そのものを見られるようにしておかないと、設計を変えるべきか、prompt を調整するべきか、ツール入力を変えるべきかの判断が遅れます。

# まとめ

今回の PoC でいちばん面白かったのは、「Copilot SDK を使って何か作れた」ことよりも、**Copilot SDK を組み込んだアプリの設計で何を先に固定すべきか**がかなりはっきり見えたことでした。

特に次の 4 つは、今後も再利用できる知見だと思っています。

- Copilot SDK は CLI を含めた実行構成として設計する
- Docker 構成は認証主体から逆算する
- MCP はツール単体で直接確認できるようにしておく
- PoC 初期は strict JSON より markdown の方が速くて壊れにくい

GitHub Copilot SDK は、単に「AI に文章を書かせる」より、**既存のデータソースやツールをどう安全に組み合わせるか**を考えるときに面白いと感じました。

今回の題材は不動産の住所チェックでしたが、同じ考え方は社内ツールや調査支援にもそのまま持ち込めそうです。

次にやるなら、

- markdown レポートに軽い deterministic 要約を足す
- 住所候補の選択 UI を入れる
- PDF 出力を追加する

あたりを進めたいと思っています。

# 参考リンク

- Zenn 記事投稿コンテスト「GitHub Copilot 活用選手権」  
  https://zenn.dev/contests/github-2026-spring
- GitHub Copilot SDK docs  
  https://docs.github.com/en/copilot/how-tos/copilot-sdk
- Copilot SDK と MCP  
  https://docs.github.com/en/copilot/how-tos/copilot-sdk/use-copilot-sdk/mcp-servers
- GitHub OAuth で Copilot SDK を使う構成  
  https://docs.github.com/en/copilot/how-tos/copilot-sdk/set-up-copilot-sdk/github-oauth
- bundled CLI  
  https://docs.github.com/en/copilot/how-tos/copilot-sdk/set-up-copilot-sdk/bundled-cli
- `mlit-geospatial-mcp`  
  https://github.com/chirikuuka/mlit-geospatial-mcp
