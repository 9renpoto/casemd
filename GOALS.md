# Project Goals

How success is measured, overall and per subsystem. Every goal has a metric,
a baseline, a target, and a guardrail. Ordering = priority when goals conflict.

## Project goals

### G1 — Deterministic, High-Confidence Scenario Validation and Conversion

- **Metric:** Unit and integration test pass rate and total Go statement coverage across all packages (`%` of statements).
- **Baseline:** 100% pass (42 `Test*` functions across 7 packages), 82.9% total statement coverage (measured 2027-01-01).
- **Target:** 100% pass rate and >= 85.0% total statement coverage by v0.2.0 (standard: never drop below 80.0%).
- **Guardrail:** `go vet ./...` reports 0 warnings, and full `go test ./...` completes in <= 10s on a developer machine (~2.4s wall time on 2027-01-01).
- **Method:** `go test ./... -coverprofile=coverage.out -covermode=atomic && go tool cover -func=coverage.out | tail -n 1 && go vet ./...`

### G2 — Zero External Runtime Coupling in Core and Application Layers

- **Metric:** Count of non-stdlib, non-module imports in `internal/core/...` and `internal/app/...` (plus zero `git` or GitHub API imports in `cmd/casemd`, `internal/core`, and `internal/app`).
- **Baseline:** 0 external imports in `internal/core/...`, `internal/app/...`, `internal/interfaces/cli`, and `internal/interfaces/googleapi`; 2 direct external deps in `go.mod` (`gofiber/fiber/v2`, `gofiber/template/html/v2`, confined to `internal/interfaces/web`) (measured 2027-01-01).
- **Target:** Maintain 0 external imports in `internal/core/...` and `internal/app/...` (standard).
- **Guardrail:** `go build ./cmd/casemd` succeeds (18 MB binary on 2027-01-01) and all 4 valid repository fixtures (`testdata/human-first-scenario.md`, `scenarios/web-ui.md`, `notes.md`, `follow-up.md`) pass `casemd validate` with exit code `0`.
- **Method:** `go list -f '{{.ImportPath}} -> {{.Imports}}' ./internal/core/... ./internal/app/... && go build -o /tmp/casemd ./cmd/casemd && /tmp/casemd validate --input testdata/human-first-scenario.md --input scenarios/web-ui.md --input notes.md --input follow-up.md`

### G3 — Actionable Diff-Scoped PR Checklists and Human-Ready Artifacts

- **Metric:** Fixture validation/conversion pass rate and dogfooded PR checklist workflow readiness.
- **Baseline:** 4/4 valid fixtures pass `casemd validate`, 1/1 invalid fixture (`testdata/eval-spec-maker-multiple-categories.md`) fails with structured diagnostics, `scenarios/web-ui.md` exports to XLSX in CI, and GitHub Action PR checklist dogfooding is 0/1 (not yet configured) (measured 2027-01-01).
- **Target:** 100% fixture validation/conversion pass rate and live GitHub Action PR checklist dogfooding enabled for `scenarios/web-ui.md` (1/1) by v0.2.0.
- **Guardrail:** Generated PR comments stay within GitHub's 65,536-character limit or fail explicitly, and `domain`/`app`/`cli` PR-comment, diff, validation, and spreadsheet tests maintain a 100% pass rate.
- **Method:** `go test ./internal/core/domain ./internal/app ./internal/interfaces/cli -v -run 'Test.*(PRComment|Diff|Validate|Spreadsheet)'`

### G4 — Continuously Clean Security, Supply-Chain, and Documentation Hygiene

- **Metric:** Total findings across `typos`, `actionlint`, `zizmor`, and `gitleaks`.
- **Baseline:** 0 findings (`typos`: 0, `actionlint`: 0, `zizmor`: 0 across 12 workflows, `gitleaks`: 0 leaks across 199 commits) (measured 2027-01-02).
- **Target:** Maintain 0 findings across all four checks on every pull request (standard).
- **Guardrail:** Minimum Go toolchain in `go.mod` and CI stays at or above the patched security floor (`go 1.27.3` per ADR-0003), and updated docs retain aligned English and Japanese `<details>` content.
- **Method:** `typos && actionlint && zizmor .github/workflows && gitleaks git --no-banner`

## Subsystem goals

### Core Domain & Parser (internal/core/domain, internal/core/parser) → serves G1, G2

- **Metric:** Go statement coverage and external import count for `internal/core/domain` and `internal/core/parser`.
- **Baseline:** `domain` 100.0%, `parser` 98.9%, external imports 0 (measured 2027-01-01).
- **Target:** Maintain >= 95.0% statement coverage in both packages (standard).
- **Guardrail:** 0 external imports and 0 `go vet` warnings across `internal/core/...`.
- **Method:** `go test ./internal/core/... -cover && go list -f '{{.ImportPath}} -> {{.Imports}}' ./internal/core/... && go vet ./internal/core/...`

### Application Use-Cases & Converters (internal/app) → serves G1, G3

- **Metric:** Go statement coverage and table-driven test pass rate for `internal/app`.
- **Baseline:** 87.1% statement coverage, 100% test pass rate, external imports 0 (measured 2027-01-01).
- **Target:** Maintain >= 85.0% (standard) and reach >= 90.0% statement coverage by v0.2.0.
- **Guardrail:** 0 external imports and 100% pass rate on CSV, XLSX, validation, and PR comment tests.
- **Method:** `go test ./internal/app -cover && go list -f '{{.ImportPath}} -> {{.Imports}}' ./internal/app`

### Interface Adapters & CLI (cmd/casemd, internal/interfaces/*) → serves G1, G3

- **Metric:** Go statement coverage per adapter package (`cli`, `googleapi`, `web`, `cmd/casemd`).
- **Baseline:** `cli` 73.6%, `googleapi` 81.8%, `web` 56.5%, `cmd/casemd` 50.0% (measured 2027-01-01).
- **Target:** `cli` >= 80.0% and `web` >= 70.0% by v0.2.0; maintain `googleapi` >= 80.0% (standard).
- **Guardrail:** No adapter-to-adapter imports, and 0 third-party dependencies added to `internal/interfaces/cli` or `internal/interfaces/googleapi`.
- **Method:** `go test ./cmd/casemd ./internal/interfaces/... -cover && go list -f '{{.ImportPath}} -> {{.Imports}}' ./cmd/casemd ./internal/interfaces/...`

## Met goals

- (none yet)

<details>
<summary>日本語</summary>

#### プロジェクト目標

成功を全体およびサブシステム単位でどのように計測するかを定義します。各目標は指標・ベースライン・ターゲット・ガードレール・計測方法を持ち、競合時は記載順が優先順位になります。

#### 全体目標

**G1 — 決定論的で信頼性の高いシナリオ検証・変換**

- **指標:** 全パッケージのユニット／統合テスト通過率および Go ステートメントカバレッジ（`%`）。
- **ベースライン:** 通過率 100%（7 パッケージ・42 件の `Test*` 関数）、全体カバレッジ 82.9%（2027-01-01 実測）。
- **ターゲット:** v0.2.0 までに通過率 100% かつ全体カバレッジ 85.0% 以上（標準: 80.0% 未満にしない）。
- **ガードレール:** `go vet ./...` の警告 0 件、開発環境で `go test ./...` 全体が 10 秒以内に完了（2027-01-01 時点の実測 約 2.4 秒）。
- **計測方法:** `go test ./... -coverprofile=coverage.out -covermode=atomic && go tool cover -func=coverage.out | tail -n 1 && go vet ./...`

**G2 — コア・アプリケーション層の外部ランタイム結合ゼロ**

- **指標:** `internal/core/...` と `internal/app/...` の標準ライブラリ・自モジュール以外のインポート数（および `cmd/casemd`・`internal/core`・`internal/app` の `git` / GitHub API インポート 0）。
- **ベースライン:** `internal/core/...`・`internal/app/...`・`internal/interfaces/cli`・`internal/interfaces/googleapi` の外部インポート 0、`go.mod` の直接外部依存 2 件（`internal/interfaces/web` に閉じた `gofiber/fiber/v2` と `gofiber/template/html/v2`）（2027-01-01 実測）。
- **ターゲット:** `internal/core/...` および `internal/app/...` の外部インポート 0 を常時維持（標準）。
- **ガードレール:** `go build ./cmd/casemd` が成功（2027-01-01 時点で 18 MB バイナリ）し、正常フィクスチャ 4 件（`testdata/human-first-scenario.md`、`scenarios/web-ui.md`、`notes.md`、`follow-up.md`）がすべて `casemd validate` で終了コード `0` を返す。
- **計測方法:** `go list -f '{{.ImportPath}} -> {{.Imports}}' ./internal/core/... ./internal/app/... && go build -o /tmp/casemd ./cmd/casemd && /tmp/casemd validate --input testdata/human-first-scenario.md --input scenarios/web-ui.md --input notes.md --input follow-up.md`

**G3 — 実用的な差分ベース PR チェックリストと人間向け成果物**

- **指標:** フィクスチャ検証／変換の通過率および PR チェックリストのドッグフーディング稼働状況。
- **ベースライン:** 正常フィクスチャ 4/4 件が `casemd validate` 通過、異常フィクスチャ 1/1 件（`testdata/eval-spec-maker-multiple-categories.md`）が構造化診断付きで失敗、`scenarios/web-ui.md` の XLSX 出力が CI で稼働中、GitHub Action による PR チェックリストのドッグフーディングは 0/1（未構成）（2027-01-01 実測）。
- **ターゲット:** v0.2.0 までにフィクスチャ検証／変換通過率 100%、および `scenarios/web-ui.md` での GitHub Action PR チェックリストのドッグフーディング稼働（1/1）。
- **ガードレール:** 生成 PR コメントが GitHub の 65,536 文字上限内に収まるか明示失敗し、`domain`/`app`/`cli` の PR コメント・差分・検証・スプレッドシート関連テストが通過率 100% を維持する。
- **計測方法:** `go test ./internal/core/domain ./internal/app ./internal/interfaces/cli -v -run 'Test.*(PRComment|Diff|Validate|Spreadsheet)'`

**G4 — セキュリティ・サプライチェーン・ドキュメント健全性の常時クリーン維持**

- **指標:** `typos`、`actionlint`、`zizmor`、`gitleaks` の指摘合計数。
- **ベースライン:** 指摘 0 件（`typos`: 0、`actionlint`: 0、`zizmor`: 12 ワークフローで 0、`gitleaks`: 199 コミットで 0）（2027-01-02 実測）。
- **ターゲット:** 全 PR で 4 チェックすべての指摘 0 件を維持（標準）。
- **ガードレール:** `go.mod` および CI の最小 Go ツールチェーンをパッチ済み下限以上（ADR-0003 により `go 1.27.3`）に保ち、更新ドキュメントの日英 `<details>` 整合を維持する。
- **計測方法:** `typos && actionlint && zizmor .github/workflows && gitleaks git --no-banner`

#### サブシステム目標

**Core Domain & Parser (`internal/core/domain`, `internal/core/parser`) → G1, G2**

- **指標:** `internal/core/domain` および `internal/core/parser` のステートメントカバレッジと外部インポート数。
- **ベースライン:** `domain` 100.0%、`parser` 98.9%、外部インポート 0（2027-01-01 実測）。
- **ターゲット:** 両パッケージでステートメントカバレッジ 95.0% 以上を維持（標準）。
- **ガードレール:** `internal/core/...` 全体で外部インポート 0、`go vet` 警告 0 件。
- **計測方法:** `go test ./internal/core/... -cover && go list -f '{{.ImportPath}} -> {{.Imports}}' ./internal/core/... && go vet ./internal/core/...`

**Application Use-Cases & Converters (`internal/app`) → G1, G3**

- **指標:** `internal/app` のステートメントカバレッジとテーブル駆動テスト通過率。
- **ベースライン:** ステートメントカバレッジ 87.1%、テスト通過率 100%、外部インポート 0（2027-01-01 実測）。
- **ターゲット:** 85.0% 以上を維持（標準）し、v0.2.0 までに 90.0% 以上へ引き上げる。
- **ガードレール:** 外部インポート 0、CSV・XLSX・検証・PR コメントテスト通過率 100%。
- **計測方法:** `go test ./internal/app -cover && go list -f '{{.ImportPath}} -> {{.Imports}}' ./internal/app`

**Interface Adapters & CLI (`cmd/casemd`, `internal/interfaces/*`) → G1, G3**

- **指標:** アダプタ別パッケージ（`cli`、`googleapi`、`web`、`cmd/casemd`）のステートメントカバレッジ。
- **ベースライン:** `cli` 73.6%、`googleapi` 81.8%、`web` 56.5%、`cmd/casemd` 50.0%（2027-01-01 実測）。
- **ターゲット:** v0.2.0 までに `cli` 80.0% 以上、`web` 70.0% 以上、`googleapi` 80.0% 以上を維持（標準）。
- **ガードレール:** アダプタ間インポート禁止、`internal/interfaces/cli` および `internal/interfaces/googleapi` へのサードパーティ依存追加 0。
- **計測方法:** `go test ./cmd/casemd ./internal/interfaces/... -cover && go list -f '{{.ImportPath}} -> {{.Imports}}' ./cmd/casemd ./internal/interfaces/...`

#### 達成済み目標

- （まだなし）

</details>
