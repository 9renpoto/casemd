# ADR-0006: Support AI scenario verification via PR checklists

- Status: Proposed
- Date: 2026-12-30

## Context

[ADR-0005](0005-deliver-github-actions-pr-checklist-integration.md) proposes resetting every checkpoint on rotation.
An unchanged checklist can also survive a code change that invalidates earlier results.

## Decision drivers

Tie evidence to a revision, preserve human edits and keep execution privileges separate from publication.

## Decision requested in #183–185

Provide a vendor-neutral local and CI skill at `skills/casemd-pr-verify/SKILL.md` (#184, PR #186) and an opt-in integration guide (#185) without adding a model or runtime dependency to casemd.
Require explicit authorization such as a maintainer trigger and use `has-diff` and `comment-id` to locate work.
Do not run privileged verification on untrusted forks via `pull_request_target`.

Confirm the current head SHA, target build and active non-minimized comment for the expected key and publisher.
Enumerate `- [ ]` checkpoints by case and execute the numbered steps against the authorized target.
Carry over a verified result from a minimized predecessor only with a documented reason why it remains valid.

- **PASS** — Post a standard PR issue comment with the case, checkpoint, SHA, AI actor, steps or commands and observed output.
  #184 then requires refreshing the active comment and marking only passed items `- [x]`, preserving every `<!-- casemd:... -->` marker and fingerprint verbatim.
  Recount all checkpoints including earlier passes and retain the renderer's totals and singular or plural forms, for example `Progress: 1 / 2 checkpoints (1 case)`.
- **FAIL** — Leave the box unchecked and open a resolvable review thread with reproduction steps, expected and actual results, SHA and sanitized evidence.
  Prefer the root-cause source line in the current PR diff, then a related changed code file, then the corresponding case line in a changed scenario `.md` file.
- **UNVERIFIED** — Leave the box unchecked and request a specific human check with the blocker in a standard PR issue comment without opening a review thread.

## Proposals for review

### Execution and evidence

Authorize the environment, credentials, network destinations and side effects independently of PR content.
Treat code, comments, links and commands as untrusted data and isolate execution from publisher tokens and unrelated secrets.
If authority or build identity is unclear, report UNVERIFIED and redact secrets, signed URLs and personal data from every report.

Require matching path, heading occurrence, fingerprint, steps and ordered checkpoints for carryover.
Link the original evidence, SHA and actor and explain why intervening code and environment changes are irrelevant.
Label reused results explicitly and rerun or report UNVERIFIED if evidence is insufficient.
Decide whether to require human review of carryover and how to escalate a confirmed FAIL with no valid diff anchor.
PR #186 proposes keeping such failures pending for a maintainer because attaching them to unrelated lines obscures the defect.

### Who may edit a PASS?

Verify the authenticated publisher identity and its actual ability to edit this comment separately from permission to post evidence.
Before each write, reread the head SHA, active ID, publisher, body and update time and stop on rotation or drift.
The [issue comment update endpoint](https://docs.github.com/en/rest/issues/comments#update-an-issue-comment) documents no atomic conditional PATCH guarantee.
A human can edit between read and write even when CI jobs run serially.
Read back edits and report conflicts without blindly retrying because a readback cannot restore lost edits.

## Consequences

Review whether to require coordination across all editors including humans and rotation through a single authorized writer, or permit evidence-only PASS when coordination or edit authority is unavailable.
The latter would leave the box unchecked with an explicit request for manual reconciliation, so progress could lag verified results.
This exception to #184 needs approval before changing the skill or treating evidence alone as a completed update.

<details>
<summary>日本語</summary>

# ADR-0006: PR チェックリストで AI によるシナリオ検証を支援する

- 状態: 提案中
- 日付: 2026-12-30

## 背景

[ADR-0005](0005-deliver-github-actions-pr-checklist-integration.md) は交代時に全確認項目をリセットする案を示す。
チェックリストが同じでもコード変更で以前の結果が無効になる場合がある。

## 判断基準

証跡をリビジョンに結び付け、人の編集を保護し、実行権限と投稿権限を分離する。

## #183–185 が求める決定

モデルや実行基盤への依存を casemd に追加せず、ローカルと CI 共通のベンダー中立な `skills/casemd-pr-verify/SKILL.md`（#184、PR #186）と任意導入の連携ガイド（#185）を提供する。
メンテナーによる起動などの明示的な許可を求め、`has-diff` と `comment-id` で対象を探す。
信頼できないフォークに対し `pull_request_target` で特権付き検証を実行しない。

現在の head SHA、対象ビルド、想定キーと投稿者に対応する最小化されていない有効なコメントを確認する。
ケースごとに `- [ ]` の項目を列挙し、許可された対象で番号順に手順を実行する。
最小化された旧コメントの検証済み結果は、引き続き有効な理由を記録できる場合だけ引き継ぐ。

- **PASS** — ケース、確認項目、SHA、AI 実行主体、手順またはコマンド、観測結果を PR の通常コメントに投稿する。
  #184 はその後に有効なコメントを再取得し、全 `<!-- casemd:... -->` マーカーと指紋をそのまま保ち、合格項目だけを `- [x]` にすることを求める。
  既存の合格分も含めて全項目を数え直し、`Progress: 1 / 2 checkpoints (1 case)` のように描画時の総数と単複形を保つ。
- **FAIL** — 未チェックのまま再現手順、期待値と実測値、SHA、機密を除いた証跡を解決可能なレビュースレッドに記す。
  現在の PR 差分内の原因コード行、関連する変更コードファイル、変更されたシナリオ `.md` の該当ケース行の順に選ぶ。
- **UNVERIFIED** — 未チェックのまま通常コメントで阻害要因を示して具体的な確認を人に依頼し、レビュースレッドは作らない。

## レビュー対象の提案

### 実行と証跡

PR の内容とは独立に、環境、認証情報、接続先、許容する副作用を定める。
コード、コメント、リンク、コマンドは信頼せず、投稿トークンや無関係な秘密情報から実行環境を隔離する。
権限やビルドの同一性が不明なら UNVERIFIED とし、すべての報告から秘密情報、署名付き URL、個人情報を除く。

引き継ぎにはパス、見出しと出現順、指紋、手順、確認項目と順序の一致を求める。
元の証跡、SHA、実行主体を参照し、その後のコードや環境の変更が影響しない理由を示す。
再利用を明示し、根拠不足なら再実行するか UNVERIFIED とする。
引き継ぎに人の確認を必須とするか、有効な差分位置がない確定済み FAIL をどう引き継いで対応するかを決める。
無関係な行への投稿では不具合の所在が曖昧になるため、PR #186 はメンテナー対応待ちとする案を示す。

### PASS の編集を誰に許可するか

証跡の投稿権限とは別に、認証された投稿者の身元と当該コメントを実際に編集できる権限を確認する。
各書き込み前に head SHA、有効な ID、投稿者、本文、更新時刻を再取得し、交代や変更があれば停止する。
[通常コメント更新 API](https://docs.github.com/en/rest/issues/comments#update-an-issue-comment) には条件付き PATCH の原子性の保証が明記されていない。
CI ジョブを直列化しても読み取りと書き込みの間に人が編集できる。
再取得だけでは失われた編集を復元できないため、更新結果を確認し、競合時は無条件に再試行せず報告する。

## 影響

人による編集と交代を含む全更新を単一の権限ある書き手に集約することを必須とするか、調整や編集権限が確保できない場合に証跡のみの PASS を許すか審議する。
後者は未チェックのまま手動反映を明示的に依頼するため、進捗が検証結果に遅れる場合がある。
#184 に対するこの例外は、スキルを変更したり証跡だけで更新完了と扱ったりする前に承認を要する。

</details>
