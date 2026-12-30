# ADR-0005: Deliver GitHub Actions PR checklist integration

- Status: Proposed
- Date: 2026-12-30

## Context

[ADR-0004](0004-generate-diff-based-pr-checklist-comments.md) delegates publication to callers of [`casemd pr-comment`](../reference/pr-comment.md).
#179–182 request one reusable publisher so workflows share the same handling of base files, progress and history.

## Decision drivers

Keep rendering deterministic, preserve manual work on reruns and retain evidence when scenarios change.

## Decision requested in #179–182

A thin root composite `action.yml` accepts `files`, `key`, `github-token` and `version`.
Only the dedicated Go runner `cmd/casemd-action` coordinates Git and GitHub calls, keeping these dependencies out of `cmd/casemd`, `internal/core` and `internal/app`.
Use `pull_request` with `contents: read` and `pull-requests: write`, reject forks explicitly and avoid `pull_request_target`.
Resolve newline-separated paths or globs against the head and stage matching base files at the same relative paths in a temporary directory.
Run `casemd pr-comment --json` with repeated `--input`, `--base-dir` and `--key`, omitting `--existing-comment` so every replacement starts unchecked.
Fail before mutation if rendering fails or the body exceeds 65,536 characters.

Find the latest non-minimized PR issue comment with the matching `<!-- casemd:pr-comment:v1 key="<key>" -->` marker.
With no active comment, post only if `has_diff` is true.
Leave identical scenarios untouched, including repeated zero diff.
On change, including a transition to zero diff, minimize the old comment via GraphQL `minimizeComment` with `OUTDATED`, then post the new body, retaining the marker even at zero diff.

## Proposals for review

- Pin both PR SHAs and read repository files as data without executing head code or following links outside the workspace.
  Treat a confirmed missing base path as new and fail on retrieval errors to avoid false additions.
  Decide how to distinguish deletion of every input from an incorrect glob because the CLI requires an input.
- Bind the key to an expected publisher identity and paginate comments because anyone can copy a marker.
  Stop for reconciliation if multiple trusted comments are active instead of hiding evidence automatically.
- Ignore only rendered checkbox states and the checked numerator of `Progress:` when comparing bodies.
  Keep totals, order, text and fingerprints significant so a changed checkpoint triggers rotation.
- Serialize publishers by repository, PR and key and recheck both SHAs and active state before each write.
  Stop on drift or failed minimization and rediscover after uncertain writes before retrying to avoid duplicates.
  If posting fails after minimization, report the old ID and pending replacement and fail the run.
  Decide whether to persist a recovery record or require manual repair because a zero-diff retry with no active comment would otherwise skip publication.
- Write `has-diff`, `case-count`, `checkpoint-count`, `checked-count`, `comment-id` and `comment-url` to `GITHUB_OUTPUT` only after confirming the result.
  Confirm whether consumers should receive the active comment's actual counts and numeric ID on a no-op, with zero counts and empty ID and URL when absent.
  The CLI always reports zero checked items without prior state, and `has-diff` describes scenarios, independent of publication.

## Consequences

Rotation preserves history but resets even unchanged cases in a replaced checklist.
Review the Action-specific exception to ADR-0004's in-place zero-diff update and record the partial supersession on acceptance.

For #181, include `action.yml` in `actions-check.yml` coverage for `actionlint` and `zizmor`.
First verify both binaries in each supported archive and its SHA-256 entry in `checksums.txt` with `goreleaser release --snapshot --clean --skip=publish`.
Enable #182 dogfooding on `scenarios/web-ui.md` only once a real tag supplies those assets.
Pin the Action revision and compatible release version separately and verify the selected archive against that release's manifest before execution.
Decide whether to pin the manifest digest independently because replacing both files defeats a same-release checksum check.

<details>
<summary>日本語</summary>

# ADR-0005: GitHub Actions で PR チェックリストを提供する

- 状態: 提案中
- 日付: 2026-12-30

## 背景

[ADR-0004](0004-generate-diff-based-pr-checklist-comments.md) は投稿を [`casemd pr-comment`](../reference/pr-comment.md) の呼び出し側に委ねている。
#179–182 は各ワークフローで比較元ファイル、進捗、履歴の扱いを統一するため、再利用可能な投稿処理を求めている。

## 判断基準

描画の再現性を保ち、再実行時は手動確認の結果を、シナリオ変更時は過去の証跡を残す。

## #179–182 が求める決定

ルートの薄い複合アクション `action.yml` は `files`、`key`、`github-token`、`version` を受け取る。
専用 Go ランナー `cmd/casemd-action` が Git と GitHub の呼び出しを担い、`cmd/casemd`、`internal/core`、`internal/app` には依存を持ち込まない。
`pull_request` で `contents: read` と `pull-requests: write` を使い、フォークは明示的にエラーとし、`pull_request_target` は使わない。
改行区切りのパスまたは glob を head で展開し、対応する base ファイルを一時ディレクトリの同じ相対パスに置く。
`casemd pr-comment --json` に複数の `--input`、`--base-dir`、`--key` を渡し、`--existing-comment` を省いて交代時は全項目を未チェックにする。
描画失敗時や本文が 65,536 文字を超えた場合は変更前にエラーとする。

`<!-- casemd:pr-comment:v1 key="<key>" -->` が一致する、最小化されていない最新の PR 通常コメントを探す。
有効なコメントがなければ `has_diff` が true の場合だけ投稿する。
差分なしが続く場合を含め、シナリオが同じなら何も変更しない。
差分が消えた場合を含め、変更時は GraphQL `minimizeComment` の `OUTDATED` で旧コメントを最小化し、差分なしでもマーカーを残した新しい本文を投稿する。

## レビュー対象の提案

- PR の base と head の SHA を固定し、head のコード実行や作業領域外へのリンク追跡を避け、ファイルをデータとして読む。
  base に存在しないと確認したパスだけを新規とし、誤検出を防ぐため取得失敗時は停止する。
  CLI は入力が必須なので、全入力の削除と glob の指定ミスの区別を決める必要がある。
- マーカーは複製できるため、キーと想定投稿者を対応付け、コメントの全ページを調べる。
  信頼する有効なコメントが複数あれば自動で証跡を隠さず調整を待つ。
- 本文比較では描画されたチェック状態と `Progress:` の完了数だけを除外する。
  総数、順序、文言、指紋を比較に含め、確認項目の変更を検出する。
- リポジトリ、PR、キーごとに投稿処理を直列化し、各書き込み前に両 SHA と有効な状態を再確認する。
  状態変化や最小化失敗時は停止し、書き込み結果が不明なら再試行前に再検索して重複を防ぐ。
  最小化後の投稿失敗時は旧 ID と未投稿の内容があることを報告し、実行を失敗とする。
  差分なしで有効なコメントがない再実行は投稿を省くため、復旧記録を永続化するか手動復旧とするか決める。
- 結果確認後に限り `has-diff`、`case-count`、`checkpoint-count`、`checked-count`、`comment-id`、`comment-url` を `GITHUB_OUTPUT` に書く。
  変更なしでは有効なコメントの実際の件数と数値 ID を返し、コメント不在では件数をゼロ、ID と URL を空にする案を確認する。
  既存状態を渡さない CLI の完了数は常にゼロで、`has-diff` は投稿有無にかかわらずシナリオ差分を表す。

## 影響

交代により履歴は残るが、同じリスト内の未変更ケースもリセットされる。
ADR-0004 の差分消滅時の上書き方針に対する Action 限定の例外を審議し、採択時に部分的な置き換えを記録する。

#181 では `actions-check.yml` の `actionlint` と `zizmor` の検査対象に `action.yml` を含める。
まず `goreleaser release --snapshot --clean --skip=publish` で対応する各アーカイブ内の両バイナリと `checksums.txt` の SHA-256 を確認する。
実タグで資産が揃ってから #182 の `scenarios/web-ui.md` での自社利用を始める。
Action のリビジョンと互換リリース版を個別に固定し、実行前にその版の一覧で対象アーカイブを検証する。
両方が差し替わると同一リリース内の照合では検出できないため、一覧のダイジェストも独立に固定するか決める。

</details>
