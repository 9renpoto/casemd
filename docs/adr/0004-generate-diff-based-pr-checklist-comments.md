# ADR-0004: Generate Diff-Based GitHub PR Checklist Comments

- Status: Accepted
- Date: 2026-12-01

## Context

`casemd` manages scenario test specifications in Markdown and exports one-way derived artifacts for manual execution.
When teams review pull requests, spreadsheets are useful for formal sign-off, but reviewers also need a lightweight way to record manual verification evidence directly on a pull request.
Posting every unchanged case from a large specification would create excessive noise, while coupling `casemd` directly to `git` or the GitHub API would violate its clean-architecture boundary and complicate local testing.

## Decision drivers

- Keep scenario parsing, diffing, and test-case business logic inside `casemd` so local CLI usage and CI automation share one contract.
- Keep `casemd` free of direct `git` and GitHub API dependencies so inputs remain pure, deterministic, and easy to test.
- Minimize pull request noise by surfacing only test cases added or modified relative to the base branch.
- Preserve completed manual verification marks across subsequent commits when a test case has not changed.
- Prevent silent loss of test evidence when platform limits are exceeded.

## Decision

### Responsibility boundary

`casemd` owns scenario validation, base-versus-head diff extraction, existing-comment checkbox state merging, and PR checklist Markdown or JSON generation.
External callers, such as a dedicated GitHub Action, own fetching base-branch files, locating existing pull request comments, enforcing platform limits, and creating or updating comments via the GitHub API.

### Case-level diff semantics

Base and head inputs are matched by relative source path and `Major > Medium > Minor` hierarchy key.
A file absent from the base input is treated as newly added so all of its cases are included.
Whenever a case is added or its steps or checkpoints change, the entire case—all validation steps and all checkpoints—is exported so testers verify the full scenario.
Unchanged cases and deleted cases are omitted from the checklist.

### Checkbox state preservation and initial state

Newly exported checkpoints always render unchecked (`- [ ]`), even when the source Markdown contains `* [x]`.
Each rendered case includes a hidden deterministic case fingerprint (`<!-- casemd:case hash="..." -->`).
When an existing comment is provided, unchanged cases with a matching fingerprint retain their checked (`[x]`) states while modified cases reset to unchecked (`[ ]`).

### Comment layout, zero-diff handling, and length guard

One invocation aggregates all inputs into a single comment identified by `<!-- casemd:pr-comment:v1 key="<key>" -->`.
The comment contains a progress summary, per-file sections, case hierarchy headings, ordered steps, and task-list checkboxes.
When there are no added or modified cases, `casemd` reports `has_diff: false` and emits a marker-preserving no-diff body.
Callers skip creating a comment when none exists and update an existing comment in place rather than deleting it.
Callers must fail explicitly if the rendered comment exceeds GitHub's 65,536-character comment limit instead of silently truncating test evidence.

### CLI contract (`casemd pr-comment`)

Provide a dedicated `casemd pr-comment` subcommand accepting repeatable `--input <relative-path>`, optional `--base-dir <dir>` (omitting `--base-dir` treats all inputs as new), optional `--existing-comment <file>`, optional `--key <key>` (default `"default"`), optional `--output <file>` (default standard output), and `--json` (emitting `{has_diff, case_count, checkpoint_count, checked_count, body}`).
Both head inputs and existing base inputs must pass `casemd` v1 validation before output is generated.

### Out of scope and caller guardrails

Merge-blocking status checks or check-run gates for unchecked items are out of scope for v1.
Callers operating on GitHub pull requests use `pull_request` with `contents: read` and `pull-requests: write`, reject fork pull requests explicitly rather than silently skipping, and avoid `pull_request_target`.

## Consequences

Local preview and CI automation share identical diff and rendering semantics while keeping `casemd` free of VCS or GitHub API coupling.
Testers retain completed checkboxes on unrelated cases across commits without re-running unaffected scenarios.

Callers must supply base-branch files and existing comment bodies and enforce the 65,536-character limit.
Renaming a heading changes the `Major > Medium > Minor` identity and resets that case's checkboxes.
Very large specifications may require splitting inputs across multiple comment keys.

<details>
<summary>日本語</summary>

# ADR-0004: 差分ベースの GitHub PR チェックリストコメントを生成する

- 状態: Accepted
- 日付: 2026-12-01

## コンテキスト

`casemd` は Markdown でシナリオテスト仕様を管理し、手動実施向けの一方向の派生成果物を出力します。
プルリクエストのレビュー時には、正式な承認記録としてのスプレッドシートに加えて、プルリクエスト上で手動確認の証跡を軽量に記録する手段も求められます。
仕様内の未変更ケースをすべて投稿するとノイズが過大になり、一方で `casemd` 本体を `git` や GitHub API に直接結合するとクリーンアーキテクチャの境界とテスト容易性が損なわれます。

## 決定要因

- ローカル CLI と CI 自動化で同一の契約を共有できるよう、シナリオ解析、差分抽出、テストケースに関する業務ロジックを `casemd` 内に保つこと。
- 入力を純粋・決定論的・テスト容易に保つため、`casemd` を `git` や GitHub API への直接依存から切り離すこと。
- ベースブランチから追加・変更されたテストケースだけを提示し、プルリクエスト上のノイズを最小化すること。
- テストケースに変更がない限り、後続コミットでも実施済みのチェック状態を維持すること。
- プラットフォームの上限を超えた場合にテスト証跡が暗黙に欠落しないようにすること。

## 決定

### 責務の境界

`casemd` はシナリオ検証、ベースとヘッドの差分抽出、既存コメントからのチェック状態マージ、PR チェックリスト用 Markdown および JSON の生成を担当します。
専用の GitHub Action などの外部呼び出し元は、ベースブランチのファイル取得、既存プルリクエストコメントの検索、プラットフォーム上限の検証、GitHub API によるコメントの作成・更新を担当します。

### ケース単位の差分仕様

ベース入力とヘッド入力は、相対ソースパスおよび `Major > Medium > Minor` の階層キーで対応付けます。
ベース入力に存在しないファイルは新規追加として扱い、含まれるすべてのケースを対象にします。
ケースが追加された場合、または手順やチェックポイントが変更された場合は、テスターが一連のシナリオを再確認できるようケース全体（すべての手順とすべてのチェックポイント）を出力します。
未変更のケースと削除されたケースはチェックリストから除外します。

### チェック状態の保持と初期状態

新規に出力するチェックポイントは、元の Markdown に `* [x]` が書かれていても常に未チェック（`- [ ]`）で出力します。
出力される各ケースには、非表示の決定論的なケースフィンガープリント（`<!-- casemd:case hash="..." -->`）を埋め込みます。
既存コメントが渡された場合、フィンガープリントが一致する未変更ケースはチェック済み（`[x]`）の状態を引き継ぎ、変更されたケースは未チェック（`[ ]`）へ戻します。

### コメント構成・差分なし時の扱い・文字数上限

1 回の実行で全入力を `<!-- casemd:pr-comment:v1 key="<key>" -->` で識別される単一コメントへ集約します。
コメントには進捗サマリー、ファイル別セクション、ケース階層見出し、番号付き手順、タスクリスト形式のチェックボックスを含めます。
追加・変更ケースが 0 件の場合、`casemd` は `has_diff: false` を返し、識別マーカーを保持した差分なし本文を出力します。
呼び出し元は、既存コメントがなければ新規投稿をスキップし、既存コメントがあれば削除せず差分なしの内容へ更新します。
出力コメントが GitHub の 65,536 文字上限を超えた場合、呼び出し元はテスト証跡を途中切り捨てせず明示的にエラー終了します。

### CLI 契約（`casemd pr-comment`）

専用の `casemd pr-comment` サブコマンドを提供し、繰り返し指定可能な `--input <relative-path>`、任意の `--base-dir <dir>`（未指定時は全入力を新規扱い）、任意の `--existing-comment <file>`、任意の `--key <key>`（既定値 `"default"`）、任意の `--output <file>`（既定値は標準出力）、および `--json`（`{has_diff, case_count, checkpoint_count, checked_count, body}` を出力）を受け付けます。
出力生成前に、ヘッド入力と存在するベース入力の双方が `casemd` v1 検証に合格する必要があります。

### スコープ外とガードレール

未チェック項目によるマージブロック用のステータスチェックやチェックランゲートは v1 のスコープ外とします。
GitHub プルリクエストで動作する呼び出し元は、`contents: read` と `pull-requests: write` を持つ `pull_request` イベントを使用し、フォークからのプルリクエストは暗黙スキップせず明示的に拒否し、`pull_request_target` は使用しません。

## 結果

ローカルでの確認と CI 自動化で同一の差分・出力仕様を共有しつつ、`casemd` を VCS や GitHub API への依存から独立させられます。
テスターは、無関係なケースを再テストすることなく後続コミットでもチェック済み状態を維持できます。

一方で、呼び出し元はベースファイルと既存コメントの受け渡し、および 65,536 文字上限のチェックを担う必要があります。
見出し名を変更すると `Major > Medium > Minor` の識別子が変わり、そのケースのチェック状態はリセットされます。
非常に大規模な仕様では、複数のコメントキーへ入力を分割する運用が必要になる場合があります。

</details>
