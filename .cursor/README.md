# Cursor Subagents — Go + Echo / SvelteKit Static SPA

対象: Go、Echo、Svelte 5、SvelteKit 2、TypeScript、Tailwind CSS v3、daisyUI v4。adapter-static の成果物を Echo で配信し、同じサーバーがAPIも提供する構成。

## growlink の構成（添付manifest時点）
- Go 1.27.4、`github.com/labstack/echo/v5` v5.4.6、echo-jwt/v5 v5.0.2、golang-jwt/jwt/v5 v5.3.1、GORM v1.31.1 + PostgreSQL driver v1.6.0、go-ldap/v3 v3.4.14、testify v1.12.1、go.uber.org/mock v0.6.0。
- Svelte ^5.33.0、Kit ^2.21.0、adapter-static ^4.0.0、TS ^5.9.3、Vite ^6.3.5、Tailwind 3.4.17、daisyUI 4.12.24。Alpine.js 3.15.10 + persist ^3.17.4、D3 ^7.9.0、@dnd-kit-svelte/svelte ^0.2.0、@dnd-kit/collision / helpers ^0.5.3、lucide-svelte ^0.487.0。
- 宣言値は参考スナップショット。実行時は現在の manifest、lockfile、インストール済みソースを優先し、依存の存在だけで利用機能や認証方式を断定しない。
- package.json のあるディレクトリを起点に `bun run build`（CSS → Kit）。開発時は Node.js の監視スクリプトも使用。CSS は `../static/css/output.css`、Alpine vendor は `../static/vendor/` に出力される。Kit の出力先・Go 配信設定は別途確認する。
- `check` / `lint` / `test` scripts と svelte-check、Vitest、Playwright は提供された package.json に宣言なし。利用可能と仮定せず、依存追加・更新を勝手に行わない。

## v2で追加・強化した内容

- database-reviewer を追加。GORMのゼロ値更新、transaction、PostgreSQL制約・競合・index・migrationを担当。
- Echo v5、LDAP/JWT、既存mock、Alpine/D3/DnD、CSS/vendor生成を各Agentへ反映。
- Verifierは実在するBunビルドを優先し、未宣言の型検査・lint・テストを成功扱いしない。
- モデル・readonly・backgroundの既定値は前回のまま。

## 導入

1. `.cursor/agents/` の9ファイルをプロジェクトルートの `.cursor/agents/` に配置する（隠しディレクトリに注意）。既存 go-reviewer.md / svelte-reviewer.md は差分を確認して置換する。他のファイルは消さない。
2. Cursorのチャットで `Use the go-reviewer subagent to review the current Go changes.` 等と明示的に委譲し、Agentが認識されることを確認する。対応するクライアントでは `/go-reviewer` 等でも呼び出せる。
3. 自動委譲の共通方針を追加したい場合だけ、`optional/agent-workflow.mdc` を `.cursor/rules/agent-workflow.mdc` に配置する。alwaysApplyなので既存Rulesとの重複を確認する。

## Agent一覧

| 名前 | 権限 | 呼び出し条件 |
| --- | --- | --- |
| go-reviewer | 読み取り専用 | Go/Echo変更 |
| svelte-reviewer | 読み取り専用 | Svelte/TS/CSS変更 |
| api-contract-reviewer | 読み取り専用 | API、DTO、fetch変更 |
| architecture-reviewer | 読み取り専用 | 設計、依存方向の変更 |
| database-reviewer | 読み取り専用 | GORM、PostgreSQL、SQL、transaction、schema |
| security-reviewer | 読み取り専用 | 認証・認可・入力・機密データ |
| build-deploy-reviewer | 読み取り専用 | static build、Echo配信、CI |
| verifier | 書き込み可能（指示上ソース編集禁止） | テスト・ビルド・実配信検証 |
| test-writer | 書き込み可能（指示上テスト関連に限定） | テスト作成の明示依頼 |

`model: inherit` は親Agentのモデルを引き継ぐ設定。従来の `grok-4.6[effort=medium,fast=false]` を使いたければ、利用可能なモデルIDであることを確認した上で各定義のmodelを変更する。全Agentを `is_background: false` とし、結果を待つ構成を既定とした。独立した読み取り専用レビューを親Agentが並列委譲することは可能。backgroundをtrueにする場合は親Agentに完了待ちを明示する。

readonly: false のAgentに対するファイル編集制限はプロンプトによる運用上の制限であり、OSレベルの強制ではない。権限・承認・隔離はCursorの設定で別途管理すること。

## 呼び出し例（親Agentへの指示）

```text
現在の差分をレビューしてください。
Go変更は go-reviewer、Svelte変更は svelte-reviewer を使用してください。
API契約が変わっていれば api-contract-reviewer、配信設定が変わっていれば
build-deploy-reviewer、DB変更があれば database-reviewer、認証変更があれば
security-reviewer を選択し、結果が揃ってから修正してください。
必要な回帰テストは test-writer に委譲し、最後に verifier で検証してください。
未確認事項やFAIL/BLOCKEDは明示してください。
```

小規模な変更では該当Reviewerと必要な検証だけを使う。すべてを毎回実行するとコンテキストとコストが増える。

## 既存Reviewerからの変更

- Go: description追加。Echoバージョン、Context寿命、Bind/validation、HTTP応答、transactionとrows.Err、タイムアウトなどを追加。既存のエラー、並行処理、Goイディオム、テーブル駆動テストを維持。
- Svelte: fallback名を設定から特定。runtime依存とbuild時prerenderを区別。Runesを新規コードの基本とし、legacyとの共存を一律禁止しない。Tailwind v3/daisyUI v4、型安全、a11y、通信競合を追加・強化。
- 共通: severityはCritical/Warning/Nitを維持し、根拠・発生条件・検証状況・回帰テスト案・判定を追加。読み取り専用レビューとビルド実行を分離。

## 前提と制約

添付のgo.modとpackage.jsonを反映したgrowlink向け改訂版。svelte.config、Echo router、lockfile、DB schema、CI、実際のソースは未確認。API prefix、fallback名、Kit出力先、embedの有無、認証方式、実際のアーキテクチャは推測せず調査する。DDDの依存方向は採用済みの場合のみ推奨し、他プロジェクトの設計を強制しない。

YAML frontmatterとZIPの構文・構成確認のみ実施。Cursor上での実行・自動委譲・実プロジェクトへのレビュー精度は未検証。

参考資料:
- https://cursor.com/docs/context/subagents （確認時にGrok Buildのドキュメントへリダイレクトされたため、利用中のCursorクライアントでも設定を確認すること）
- https://svelte.dev/docs/kit/adapter-static
- https://svelte.dev/docs/kit/single-page-apps
- https://echo.labstack.com/docs/middleware/static
- https://v3.tailwindcss.com/docs/content-configuration

- https://echo.labstack.com/guide/quickstart/
- https://gorm.io/docs/update.html
- https://gorm.io/docs/error_handling.html
- https://gorm.io/docs/transactions.html
