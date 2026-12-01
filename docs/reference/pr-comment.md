# PR Checklist Comments

Use `casemd pr-comment` to generate a diff-based GitHub pull request checklist comment from v1 Markdown scenario files.
Each added or modified case is rendered as a checklist item so reviewers and testers can record manual verification progress directly on the pull request.

## CLI usage

```sh
casemd pr-comment \
  --base-dir /tmp/base \
  --input scenarios/web-ui.md \
  --existing-comment /tmp/existing-comment.md \
  --key default \
  --json
```

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--input <path>` | — | Path to the Markdown source file (repeatable). |
| `--base-dir <dir>` | `""` | Directory containing base-branch files resolved at the same relative `--input` paths. |
| `--existing-comment <file>` | `""` | Existing PR comment Markdown file used to preserve checked states on unchanged cases. |
| `--key <key>` | `"default"` | Identifier embedded in the comment marker (`<!-- casemd:pr-comment:v1 key="..." -->`). |
| `--output <file>` | standard output | Destination file path; creates parent directories if needed. |
| `--json` | `false` | Emit JSON metadata and the rendered body instead of raw Markdown. |

When `--base-dir` is specified, every `--input` path must be a relative path that does not escape `--base-dir`.
If a corresponding file is missing under `--base-dir`, all of its head cases are treated as newly added.
When `--base-dir` is omitted, every case in every `--input` file is rendered.

## Diff semantics and checkbox preservation

- Base and head cases are matched by normalized source path, `Major > Medium > Minor` heading hierarchy, and occurrence order.
- Added cases and cases with modified steps or checkpoints export their full steps and all checkpoints.
- Unchanged cases and deleted cases are omitted.
- New checkpoints always render unchecked (`- [ ]`), even when the source Markdown contains `* [x]`.
- Each rendered case includes a hidden fingerprint marker (`<!-- casemd:case hash="..." -->`).
- When `--existing-comment` is provided, unchanged cases with a matching fingerprint and checkpoint count keep their `[x]` states, while modified cases reset to `[ ]`.
- Both head inputs and existing base inputs must pass `casemd` v1 validation before any output is generated.

## JSON output schema

Passing `--json` writes an object with the following fields:

| Field | Type | Description |
| --- | --- | --- |
| `has_diff` | `boolean` | `true` when at least one added or modified case is present; `false` when zero diff. |
| `case_count` | `integer` | Number of rendered diff cases. |
| `checkpoint_count` | `integer` | Total number of checkboxes in the rendered comment. |
| `checked_count` | `integer` | Number of checkboxes preserved as `[x]` from `--existing-comment`. |
| `body` | `string` | Rendered Markdown body including the comment marker. |

<details>
<summary>日本語</summary>

# PR チェックリストコメント

`casemd pr-comment` を使うと、v1 形式の Markdown シナリオファイルから差分ベースの GitHub プルリクエスト用チェックリストコメントを生成できます。
追加または変更されたケースをチェックリスト項目として出力し、レビュアーやテスターがプルリクエスト上で手動確認の証跡を記録できるようにします。

## CLI の使い方

```sh
casemd pr-comment \
  --base-dir /tmp/base \
  --input scenarios/web-ui.md \
  --existing-comment /tmp/existing-comment.md \
  --key default \
  --json
```

### フラグ

| フラグ | 既定値 | 説明 |
| --- | --- | --- |
| `--input <path>` | — | 対象の Markdown ファイルパス（複数回指定可）。 |
| `--base-dir <dir>` | `""` | `--input` と同じ相対パスでベースブランチ側のファイルを解決するディレクトリ。 |
| `--existing-comment <file>` | `""` | 未変更ケースのチェック状態を維持するために読み込む既存 PR コメントの Markdown ファイル。 |
| `--key <key>` | `"default"` | コメント識別マーカー（`<!-- casemd:pr-comment:v1 key="..." -->`）に埋め込むキー。 |
| `--output <file>` | 標準出力 | 出力先ファイルパス。必要に応じて親ディレクトリを作成します。 |
| `--json` | `false` | 生の Markdown ではなく、JSON メタデータと生成本文を出力します。 |

`--base-dir` を指定した場合、すべての `--input` は `--base-dir` の外へ出ない相対パスである必要があります。
`--base-dir` 配下に対応するファイルが存在しない場合は新規ファイルとして扱い、含まれるすべてのケースを出力します。
`--base-dir` を省略した場合は、すべての `--input` ファイルの全ケースを出力します。

## 差分仕様とチェック状態の保持

- ベースとヘッドのケースは、正規化済みソースパス、`Major > Medium > Minor` の見出し階層、出現順で対応付けます。
- 追加されたケースおよび手順・チェックポイントが変更されたケースは、すべての手順とチェックポイントを出力します。
- 未変更のケースと削除されたケースは出力から除外します。
- 新規出力のチェックポイントは、元の Markdown に `* [x]` があっても常に未チェック（`- [ ]`）で出力します。
- 出力された各ケースには非表示のフィンガープリントマーカー（`<!-- casemd:case hash="..." -->`）を埋め込みます。
- `--existing-comment` を指定すると、フィンガープリントとチェックポイント数が一致する未変更ケースの `[x]` を維持し、変更されたケースは `[ ]` へ戻します。
- 出力を生成する前に、ヘッド入力と存在するベース入力の双方が `casemd` v1 検証に合格する必要があります。

## JSON 出力スキーマ

`--json` を指定すると、次のフィールドを持つ JSON オブジェクトを出力します。

| フィールド | 型 | 説明 |
| --- | --- | --- |
| `has_diff` | `boolean` | 追加・変更ケースが 1 件以上ある場合は `true`、差分 0 件の場合は `false`。 |
| `case_count` | `integer` | 出力された差分ケース数。 |
| `checkpoint_count` | `integer` | 出力されたチェックボックス総数。 |
| `checked_count` | `integer` | `--existing-comment` から `[x]` として引き継がれた数。 |
| `body` | `string` | コメント識別マーカーを含む生成済み Markdown 本文。 |

</details>
