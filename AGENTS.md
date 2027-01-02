# Repository Guidelines

## Project Structure & Module Organization
Runtime code lives under `cmd/casemd/` for the CLI entrypoint, `internal/app/` for use-case orchestration, `internal/core/` for domain rules (e.g., `domain` and `parser`), and `internal/interfaces/` for adapters (`cli`, `web`, and `googleapi`).
Add new adapters under `internal/interfaces/<name>`, avoid cross-layer imports from inner to outer layers, and keep `cmd/casemd/`, `internal/core/`, and `internal/app/` free of direct `git` and GitHub API dependencies.
Shared test fixtures live in the root `testdata/` directory (package-local `testdata/` directories may also be added alongside packages when appropriate), dogfooding scenarios live under `scenarios/`, and agent skills live under `skills/`.
Durable project documentation (ADRs, research notes, glossary, guides, and references) lives under `docs/`, the published documentation site lives under `website/`, and top-level entry and policy files (`README.md`, `AGENTS.md`, `PRINCIPLES.md`, `GOALS.md`, `SECURITY.md`, `CHANGELOG.md`) remain in the repository root.

## Design Principles, Goals, and Research
Consult [`PRINCIPLES.md`](PRINCIPLES.md) before proposing options on architectural or product tradeoffs; link to it rather than copying rules elsewhere.
Measure outcomes and guardrails against [`GOALS.md`](GOALS.md) when planning or validating changes.
Review accepted decisions in [`docs/adr/`](docs/adr/) and record empirical evaluations with a single verdict (`adopt`, `adapt`, `reject`, or `ask`) citing `P<n>`/`G<n>` IDs in [`docs/research/`](docs/research/).
Changes to `PRINCIPLES.md` or project-level goals in `GOALS.md` require explicit human approval.

## Build, Test, and Development Commands
Prepare Go 1.27.3 or later using the toolchain manager or package distribution appropriate for the development environment.
The `go` directive in `go.mod` is the minimum supported toolchain; the Go command automatically selects a newer toolchain when needed.
Run `hk install` once after cloning (or `hk install --global`) so the `hk` commit hook runs the repository check defined in `hk.pkl` (`go-fmt`).
Run tests and other checks manually during development: use `go build ./cmd/casemd` to verify the CLI compiles, `go test ./... -cover` for local feedback, `go vet ./...` for static analysis, `go mod tidy` to keep module files clean, `typos` to validate documentation spelling, and `gitleaks` to check for secrets.
When editing GitHub Actions workflows, run `actionlint` and `zizmor .github/workflows` locally; when changing `docs/` or `website/`, verify the documentation site builds with `hugo --source website --gc --minify` (deployed via `.github/workflows/hugo.yml`).
CI measures code metrics and reports coverage using `octocov`, and validates GitHub Actions workflows with `actionlint` and `zizmor`.

## Coding Style & Naming Conventions
Always format Go code with `gofmt`; the pre-commit hook rewrites staged `.go` files automatically.
Keep packages small and focused, and favor dependency injection to protect clean-architecture boundaries.
Use idiomatic lowercase Go package names without underscores (e.g., `parser`, `googleapi`) and PascalCase for exported types, while CLI flags remain kebab-case (e.g., `--input`).
Use American English spelling in English Markdown files to satisfy the `typos` spell check.
Follow `docs/README.md` for ADR naming (`NNNN-decision-title.md`), research note naming (`docs/research/YYYY-MM-DD-<slug>.md`), and decision history management.

## Testing Guidelines
Co-locate tests with their packages (e.g., `internal/core/parser/parser_test.go`).
Prefer table-driven cases for parsing, validation, diffing, and conversion logic, assert on observable outputs (CSV, XLSX, Google Sheets, PR checklist Markdown/JSON, diagnostics, or HTTP responses), and extend coverage for each bug fix.
Capture filesystem and external-service behavior behind interfaces or use temporary directories in tests.
Document intentional gaps in pull request descriptions.

## Commit & Pull Request Guidelines
Write imperative, present-tense commit subjects under 72 characters (e.g., `Add heading parser`).
Squash micro-fixes before review and keep unrelated changes out of the same pull request.
Each pull request should describe the motivation, outline architectural impacts, and link tracking issues.
Attach terminal output or screenshots when behavior changes, run `go test ./...` locally, and ensure the `hk` commit hook passes to avoid CI churn.

## Security & Configuration Tips
Do not commit credentials; keep `gitleaks` checks passing locally and in CI.
For GitHub Actions workflows, keep `actionlint` and `zizmor` clean, pin actions by full commit SHA, use least-privilege `permissions` with `persist-credentials: false`, and do not use `pull_request_target`.
If a devcontainer is added, keep its Go toolchain at or above the minimum in `go.mod`.
Keep GitHub Actions toolchains at or above that minimum as well.

<details>
<summary>日本語</summary>

## プロジェクト構成とモジュール配置
実行時コードは CLI エントリポイントの `cmd/casemd/`、ユースケース調整の `internal/app/`、ドメインルール（`domain`・`parser` など）の `internal/core/`、およびアダプタ（`cli`・`web`・`googleapi`）の `internal/interfaces/` に配置する。
新しいアダプタは `internal/interfaces/<name>` 配下へ追加し、内側の層から外側の層へのインポートを避け、`cmd/casemd/`・`internal/core/`・`internal/app/` に `git` や GitHub API への直接依存を持たせない。
共有のテストフィクスチャはリポジトリ直下の `testdata/` に置き（必要に応じてパッケージ配下の `testdata/` も利用できる）、ドッグフーディング用のシナリオは `scenarios/`、エージェントスキルは `skills/` に配置する。
永続的なプロジェクトドキュメント（ADR・検証ノート・用語集・ガイド・リファレンス）は `docs/`、公開ドキュメントサイトは `website/` に置き、トップレベルの入口およびポリシー文書（`README.md`、`AGENTS.md`、`PRINCIPLES.md`、`GOALS.md`、`SECURITY.md`、`CHANGELOG.md`）をリポジトリ直下に配置する。

## 設計原則・目標・検証ノート
設計やプロダクト上のトレードオフで選択肢を提案する前に [`PRINCIPLES.md`](PRINCIPLES.md) を参照し、ルールを他所へ複製せずリンクで参照する。
変更の計画や検証では [`GOALS.md`](GOALS.md) の指標とガードレールで成果を判断する。
採択済みの決定は [`docs/adr/`](docs/adr/) を確認し、実証評価は `P<n>` / `G<n>` の ID を引用した単一の verdict（`adopt`、`adapt`、`reject`、`ask`）とともに [`docs/research/`](docs/research/) に記録する。
`PRINCIPLES.md` および `GOALS.md` のプロジェクトレベル目標の変更には人間の明示的な承認が必要である。

## ビルド・テスト・開発コマンド
開発環境に適したツールチェーン管理ツールまたはパッケージ配布物を使い、Go 1.27.3 以上を準備する。
`go.mod` の `go` ディレクティブはサポート対象の最小ツールチェーンであり、必要な場合は Go コマンドが新しいツールチェーンを自動選択する。
クローン後に一度 `hk install`（または `hk install --global`）を実行し、`hk.pkl` に定義されたリポジトリチェック（`go-fmt`）を `hk` のコミットフックに任せる。
テストやその他の確認は手動で実行する。CLI のビルド検証に `go build ./cmd/casemd`、テストに `go test ./... -cover`、静的解析に `go vet ./...`、モジュール整合性の確認に `go mod tidy`、ドキュメントのスペルチェックに `typos`、シークレット検出に `gitleaks` を使用する。
GitHub Actions ワークフローを変更する場合はローカルで `actionlint` と `zizmor .github/workflows` を実行し、`docs/` や `website/` を変更する場合は `hugo --source website --gc --minify` でドキュメントサイトのビルドを確認する（`.github/workflows/hugo.yml` でデプロイされる）。
CI では `octocov` によるメトリクス計測・カバレッジ報告に加え、`actionlint` と `zizmor` による GitHub Actions ワークフロー検証を実行する。

## コーディングスタイルと命名規約
Go コードは常に `gofmt` で整形する（プリコミットフックがステージ済みの `.go` ファイルを自動で整形する）。
パッケージは小さく責務を絞り、クリーンアーキテクチャの境界を保つために依存性注入を優先する。
Go パッケージ名はアンダースコアなしの慣例的な小文字（例: `parser`、`googleapi`）、エクスポートされる型は PascalCase、CLI フラグは kebab-case（例: `--input`）を使用する。
英語の Markdown ファイルでは、`typos` スペルチェックを満たすためアメリカ英語の綴りを使用する。
ADR の命名（`NNNN-decision-title.md`）、検証ノートの命名（`docs/research/YYYY-MM-DD-<slug>.md`）、および決定履歴の運用は `docs/README.md` に従う。

## テスト指針
テストは対象パッケージと同じ場所に配置する（例: `internal/core/parser/parser_test.go`）。
パース・バリデーション・差分抽出・変換ロジックにはテーブル駆動テストを優先し、観測可能な出力（CSV、XLSX、Google Sheets、PR チェックリストの Markdown/JSON、診断メッセージ、HTTP レスポンス）を検証して、バグ修正ごとにカバレッジを拡張する。
ファイルシステムや外部サービスの振る舞いはインタフェースの背後に隔離するか、テスト用一時ディレクトリを使用する。
意図的な未対応範囲はプルリクエストの説明に明記する。

## コミットとプルリクエストの指針
コミットの件名は命令形・現在時制で 72 文字以内にする（例: `Add heading parser`）。
細かい修正コミットはレビュー前に整理し、無関係な変更を同じプルリクエストに混ぜない。
各プルリクエストでは動機、アーキテクチャへの影響を説明し、関連する Issue をリンクする。
挙動が変わる場合はターミナル出力やスクリーンショットを添付し、CI のやり直しを防ぐためローカルで `go test ./...` を実行して `hk` コミットフックが通ることを確認する。

## セキュリティと設定の注意点
認証情報をコミットしない。ローカルと CI の双方で `gitleaks` チェックを通過させる。
GitHub Actions ワークフローでは `actionlint` と `zizmor` を通過させ、アクションを完全なコミット SHA でピン留めし、`persist-credentials: false` と最小権限の `permissions` を使用し、`pull_request_target` を使用しない。
devcontainer を追加する場合は、その Go ツールチェーンを `go.mod` の最小バージョン以上に保つ。
GitHub Actions のツールチェーンも同様に最小バージョン以上に保つ。

</details>

<!-- shared-agents:start -->
## Documentation and GitHub language

Write repository documentation and GitHub pull-request and issue content in
English as the primary text. Include a matching Japanese translation in a closed-by-default
`<details>` block with `<summary>日本語</summary>`. Keep the English and
Japanese versions aligned when the content changes.

GitHub content includes pull-request and issue titles, descriptions, comments,
reviews, implementation notes, test reports, and follow-up items. For titles,
use English; put the Japanese translation in the corresponding description.
Keep technical names, commands, links, and code identifiers unchanged between
languages where possible.

Chat messages are outside this bilingual requirement. Use the language preferred
by the user; a matching translation or `<details>` block is not required in chat.

Keep source-code comments in English. Do not add Japanese comments to
production code or tests; explain Japanese-specific behavior in the bilingual
documentation or code-review text instead.

## Code Review Rules

### Review language

Write every authored GitHub review finding, review summary, and follow-up in
English, followed by a matching Japanese translation in that same comment's
closed-by-default `<details>` block with `<summary>日本語</summary>`. Apply this
to each inline comment individually; a bilingual PR description or a separate
summary does not substitute for translating the comment itself.

Keep finding titles in English and include their Japanese translation inside
the corresponding details block. Preserve the same severity, trigger, impact,
recommended action, code identifiers, and links in both languages. Before
submitting a review, check each authored comment and summary for both versions,
including a written no-findings summary. Do not invent findings to satisfy the
language format.

<details>
<summary>日本語</summary>

## ドキュメントとGitHubの言語

リポジトリのドキュメントとGitHubのプルリクエスト・Issueの内容は、英語を本文
として記載する。対応する日本語訳は、初期状態で閉じた`<details>`ブロック
内に`<summary>日本語</summary>`を付けて記載する。内容を変更した場合は、
英語と日本語を同時に更新する。

GitHubの内容には、プルリクエスト・Issueのタイトル、説明、コメント、レビュー、
実装メモ、テスト結果、フォローアップ項目を含める。タイトルは英語とし、
対応する日本語訳は説明本文に記載する。技術用語、コマンド、
リンク、コード識別子は、可能な限り両言語で変更せずに維持する。

チャット上のメッセージは、この日英併記ルールの対象外とする。ユーザーが希望する
言語を使い、チャットでは対応する翻訳や`<details>`ブロックを要求しない。

ソースコードのコメントは英語で残す。本番コードやテストに日本語のコメント
を追加せず、日本語固有の挙動は日英併記のドキュメントまたはコードレビュー
本文で説明する。

## コードレビュー規則

### レビューの言語

GitHubに投稿する各レビュー指摘・総評・追記は英語を本文とし、同じコメントの
初期状態で閉じた`<details>`ブロック（`<summary>日本語</summary>`）に対応する
日本語訳を付ける。各インラインコメントに個別に適用し、PR本文や別の総評が
日英併記であっても、そのコメント自身の翻訳の代わりにはしない。

指摘のタイトルは英語とし、対応するdetailsブロック内に日本語訳を含める。
重要度・発生条件・影響・推奨対応・コード識別子・リンクは両言語で揃える。
レビュー投稿前に、指摘なしと記述する総評も含め、各投稿コメントと総評に
両言語があることを確認する。言語形式を満たすために指摘を作り出さない。

</details>
<!-- shared-agents:end -->
