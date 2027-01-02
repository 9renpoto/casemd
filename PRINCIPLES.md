# Design Principles

The durable decision rules for this project, in priority order. When two
principles conflict, the earlier one wins. Agents: load this file before
proposing options on any tradeoff. Humans approve changes to this file.

## P1 — Markdown Is the Single Source of Truth (One-Way Derivation)

**Rule:** When editing convenience in spreadsheets or PR comments conflicts with keeping Markdown authoritative, we choose one-way derivation from Git-managed Markdown over bidirectional synchronization.
**Because:** Keeping specifications in Markdown lets teams review scenario changes alongside source code in Pull Requests, while reverse sync mixes test definitions with ephemeral execution records and creates unresolvable conflicts.
**Example:** Reject proposals such as `casemd import --xlsx` or writing checked PR checklist states back into `.md` files ([ADR-0001](docs/adr/0001-manage-scenario-test-specifications-in-markdown.md)).

## P2 — Fail Explicitly Rather Than Silently Losing Test Evidence

**Rule:** When producing partial output, silent skipping, or automatic truncation conflicts with explicit failure, we choose an explicit diagnostic error over a degraded artifact.
**Because:** Missing checkpoints or silently skipped checks create false confidence that unverified behavior passed.
**Example:** Reject emitting partial CSV/XLSX files when validation fails, and reject truncating PR checklist comments that exceed GitHub's 65,536-character limit ([ADR-0001](docs/adr/0001-manage-scenario-test-specifications-in-markdown.md), [ADR-0004](docs/adr/0004-generate-diff-based-pr-checklist-comments.md)).

## P3 — Keep Core Pure and Decoupled from Platform, VCS, and AI Runtimes

**Rule:** When implementation speed via direct `git`, GitHub API, LLM/agent SDK, or third-party dependencies inside `internal/core`, `internal/app`, or `cmd/casemd` conflicts with keeping core logic pure and stdlib-only, we choose isolating external integrations in thin outer adapters or callers over coupling the core.
**Because:** A pure, deterministic core keeps local CLI execution, CI automation, and unit tests fast, reproducible, and vendor-neutral.
**Example:** Reject calling `git diff` or the GitHub API directly from `casemd pr-comment`, and reject embedding an LLM SDK inside `casemd` ([ADR-0004](docs/adr/0004-generate-diff-based-pr-checklist-comments.md), [skills/casemd-pr-verify/SKILL.md](skills/casemd-pr-verify/SKILL.md)).

## P4 — Protect Human-Readable Execution UX Over External Tool Compatibility

**Rule:** When full compatibility with external tools such as `eval-spec-maker` or lossless Markdown round-trips conflicts with readable, editable human execution sheets, we choose casemd's own v1 execution-record contract over strict compatibility.
**Because:** Testers depend on clear cells, preserved line breaks, and independent checkpoint rows during execution; inheriting another tool's constraints or runtime weakens that core value.
**Example:** Reject adding a compatibility mode that turns repeated `#` headings into separate worksheets or taking Java/Gradle build dependencies ([ADR-0002](docs/adr/0002-define-eval-spec-maker-compatibility-boundary.md)).

## P5 — Minimize PR Noise and Stale Sign-Offs Over Preserving Full History in Place

**Rule:** When showing every unchanged case or automatically carrying checkboxes forward after edits conflicts with surfacing only what needs re-verification, we choose diff-based extraction and explicit reset on change over preserving full history in place.
**Because:** Large lists of unchanged cases cause review fatigue, and stale checkmarks on modified scenarios hide unverified changes.
**Example:** Reject posting unchanged scenarios on every PR comment update, and reset modified cases to unchecked instead of carrying stale checkmarks forward ([ADR-0004](docs/adr/0004-generate-diff-based-pr-checklist-comments.md)).

## P6 — Enforce Safe CI Boundaries Over Zero-Friction Automation

**Rule:** When zero-configuration automatic execution across all PRs (including forks) conflicts with least-privilege permissions and untrusted-input isolation, we choose opt-in triggers and explicit rejection of unsafe contexts over zero-friction automation.
**Because:** Running privileged workflows or AI agents on untrusted fork PRs risks secret exposure and unauthorized write actions.
**Example:** Reject using `pull_request_target` for checklist updates or AI verification, and reject silently skipping fork PRs instead of failing explicitly ([ADR-0004](docs/adr/0004-generate-diff-based-pr-checklist-comments.md)).

## P7 — Keep the v1 Input Schema Minimal Until Real Usage Proves an Extension

**Rule:** When speculative metadata (IDs, tags, priorities, preconditions) or dedicated helper CLI commands conflict with keeping the v1 syntax and CLI surface small, we choose deferring extensions until real-world usage proves a concrete gap over adding them up front.
**Because:** Every new field or command multiplies authoring friction and maintenance cost across CSV, XLSX, Google Sheets, and PR checklist outputs.
**Example:** Reject requiring case IDs or tags in v1 Markdown ([ADR-0001](docs/adr/0001-manage-scenario-test-specifications-in-markdown.md)), and defer a dedicated checkbox-editing CLI helper until real-world editing errors justify it ([skills/casemd-pr-verify/SKILL.md](skills/casemd-pr-verify/SKILL.md)).

## Changelog

- 2027-01-01 — Initial set (P1–P7), agreed with maintainer.

<details>
<summary>日本語</summary>

### 設計原則

このプロジェクトで長期的に適用する意思決定ルールを優先順位順にまとめたものです。2 つの原則が競合する場合は、より前にある原則が優先されます。エージェントはトレードオフの選択肢を提案する前にこのファイルを読み込みます。このファイルの変更には人間の承認が必要です。

### P1 — Markdown を単一の正本とする（一方向派生）

**ルール:** スプレッドシートや PR コメント上での編集利便性と Markdown の正本性が衝突するとき、双方向同期ではなく Git 管理下の Markdown からの一方向生成を選ぶ。
**理由:** Markdown で仕様を管理すれば Pull Request 上でコードと並べてレビューできる一方、派生成果物からの逆同期はテスト定義と一時的な実施記録を混在させ、解消困難な競合を生むため。
**例:** `casemd import --xlsx` や PR コメントのチェック状態を `.md` へ書き戻す提案を却下する（[ADR-0001](docs/adr/0001-manage-scenario-test-specifications-in-markdown.md)）。

### P2 — テスト証跡を暗黙に失うより明示的に失敗する

**ルール:** 部分出力・暗黙スキップ・自動切り捨てと明示的な失敗が衝突するとき、劣化した成果物ではなく診断付きの明示的なエラーを選ぶ。
**理由:** チェックポイントの欠落や暗黙のスキップは、未検証の動作が合格したという誤認を生むため。
**例:** 検証エラー時に部分的な CSV/XLSX を出力する提案や、GitHub の 65,536 文字上限を超えた PR チェックリストコメントを切り詰める提案を却下する（[ADR-0001](docs/adr/0001-manage-scenario-test-specifications-in-markdown.md)、[ADR-0004](docs/adr/0004-generate-diff-based-pr-checklist-comments.md)）。

### P3 — コアを純粋に保ちプラットフォーム・VCS・AI ランタイムから分離する

**ルール:** `internal/core`・`internal/app`・`cmd/casemd` に `git`・GitHub API・LLM/エージェント SDK・サードパーティ依存を直接持ち込む実装速度と、コアの純粋性・標準ライブラリ完結が衝突するとき、外部連携を薄い外側アダプタや呼び出し元へ分離することを選ぶ。
**理由:** 純粋で決定論的なコアにより、ローカル CLI 実行・CI 自動化・ユニットテストを高速かつ再現可能でベンダー中立に保てるため。
**例:** `casemd pr-comment` 内から `git diff` や GitHub API を直接呼ぶ設計や、`casemd` 本体に LLM SDK を組み込む設計を却下する（[ADR-0004](docs/adr/0004-generate-diff-based-pr-checklist-comments.md)、[skills/casemd-pr-verify/SKILL.md](skills/casemd-pr-verify/SKILL.md)）。

### P4 — 外部ツール互換性より人間が読みやすい実施 UX を守る

**ルール:** `eval-spec-maker` などの外部ツールとの完全互換や無損失 Markdown ラウンドトリップと、人間が読んで編集しやすい実施シート UX が衝突するとき、厳密な互換性ではなく casemd 独自の v1 実施記録契約を選ぶ。
**理由:** テスターが依存するのは読みやすいセル・改行保持・独立したチェックポイント行であり、他ツールの制約やランタイムを引き継ぐと本質的な価値が弱まるため。
**例:** 複数の `#` 見出しを別ワークシートにする互換モードの追加や、Java/Gradle のビルド依存導入を却下する（[ADR-0002](docs/adr/0002-define-eval-spec-maker-compatibility-boundary.md)）。

### P5 — 全履歴の同一箇所維持より PR ノイズと古い承認の最小化を優先する

**ルール:** 未変更ケースの常時全件表示や編集後の自動チェック引き継ぎと、再確認が必要な対象のみを明示することが衝突するとき、全履歴の同一箇所維持ではなく差分ベース抽出と変更時の明示的リセットを選ぶ。
**理由:** 大量の未変更ケースはレビュー疲労を招き、変更されたシナリオに残った古いチェックマークは未検証変更の見落としにつながるため。
**例:** PR コメント更新のたびに未変更シナリオを全件投稿する提案を却下し、変更されたケースは古いチェックマークを引き継がず未チェックへリセットする（[ADR-0004](docs/adr/0004-generate-diff-based-pr-checklist-comments.md)）。

### P6 — 摩擦ゼロの自動化より安全な CI 境界を強制する

**ルール:** フォークを含む全 PR での無設定自動実行と、最小権限および非信頼入力の隔離が衝突するとき、摩擦ゼロの自動化ではなくオプトイン起動と非安全コンテキストの明示的拒否を選ぶ。
**理由:** 非信頼フォーク PR で権限付きワークフローや AI エージェントを実行すると、シークレット漏洩や意図しない書き込み操作のリスクがあるため。
**例:** チェックリスト更新や AI 検証に `pull_request_target` を使う提案や、フォーク PR を明示エラーにせず暗黙スキップする提案を却下する（[ADR-0004](docs/adr/0004-generate-diff-based-pr-checklist-comments.md)）。

### P7 — 実運用が拡張を必要と証明するまで v1 入力スキーマを最小に保つ

**ルール:** 先行的なメタデータ（ID・タグ・優先度・事前条件）や専用補助 CLI コマンドの追加と、v1 記法および CLI 表面積の簡潔さが衝突するとき、先行追加ではなく実運用で具体的な課題が証明されるまで拡張を見送ることを選ぶ。
**理由:** 項目やコマンドが増えるほど、記述負担と CSV・XLSX・Google Sheets・PR チェックリスト全出力の保守コストが乗算的に増えるため。
**例:** v1 Markdown でケース ID やタグを必須化する提案を却下し（[ADR-0001](docs/adr/0001-manage-scenario-test-specifications-in-markdown.md)）、チェックボックス編集用 CLI ヘルパーは実運用上の編集ミスが正当化するまで見送る（[skills/casemd-pr-verify/SKILL.md](skills/casemd-pr-verify/SKILL.md)）。

### 変更履歴

- 2027-01-01 — メンテナー合意のもと初期セット（P1–P7）を作成。

</details>
