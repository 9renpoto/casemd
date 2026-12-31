# casemd

[![CI](https://github.com/9renpoto/casemd/actions/workflows/ci.yml/badge.svg)](https://github.com/9renpoto/casemd/actions/workflows/ci.yml)
[![Coverage](https://9renpoto.github.io/casemd/badges/coverage.svg)](https://github.com/9renpoto/casemd/actions/workflows/ci.yml)

Convert structured Markdown inspection checklists into CSV files, Excel workbooks, and Google Spreadsheets.
The Japanese reading of casemd is **ケースエムディー**.

The Markdown files are the source of truth for inspection cases.
Each output is a generated artifact that can be shared with a testing or operations team.

<details>
<summary>日本語</summary>

構造化した Markdown の点検チェックリストを、CSV ファイル、Excel ブック、Google スプレッドシートに変換します。

点検ケースの正本は Markdown ファイルです。
各出力は生成物として、テストチームや運用チームと共有できます。

</details>

## Install

### Homebrew

Install the latest released version with Homebrew:

```sh
brew install 9renpoto/tap/casemd
```

Verify the installed version:

```sh
casemd --version
```

### From source

#### Requirements

- Go 1.27.3 or later.
  The Go command automatically selects a newer toolchain when needed.
- An OAuth access token with the `https://www.googleapis.com/auth/spreadsheets` scope when creating Google Spreadsheets.

Install the CLI with Go:

```sh
go install github.com/9renpoto/casemd/cmd/casemd@latest
```

You can also run it directly from a checkout with `go run ./cmd/casemd`.

<details>
<summary>日本語</summary>

### 必要条件

- Go 1.27.3 以降。
  必要な場合は Go コマンドが新しい toolchain を自動選択します。
- Google スプレッドシートを作成する場合は、`https://www.googleapis.com/auth/spreadsheets` スコープを持つ OAuth アクセストークン。

Go で CLI をインストールします。

```sh
go install github.com/9renpoto/casemd/cmd/casemd@latest
```

チェックアウトしたリポジトリから `go run ./cmd/casemd` で直接実行することもできます。

</details>

## Documentation

The README is the project entry point.
Detailed guides, design decisions, and shared terminology live in [`docs/`](docs/).
The documentation site is generated from that directory.

For the v1 validation, XLSX-generation, visual-verification, and execution-record workflow, read the [scenario workflow guide](docs/guides/v1-scenario-workflow.md).

<details>
<summary>日本語</summary>

## ドキュメント

README はプロジェクトの入口です。
詳細なガイド、設計判断、共通用語は [`docs/`](docs/) に置きます。
ドキュメントサイトはこのディレクトリから生成します。

v1 の検証、XLSX 生成、表示確認、実施記録のワークフローは、[シナリオワークフローガイド](docs/guides/v1-scenario-workflow.md) を参照してください。

</details>

## Web UI scenario tests

The manual scenario checklist for the Web UI is maintained in [`scenarios/web-ui.md`](scenarios/web-ui.md) in Japanese.
It is limited to browser-visible behavior such as page loading, preview conversion, error display, keyboard interaction, and responsive layout.
The sample cases intentionally mix full-width Japanese characters with half-width Latin characters, numbers, symbols, and long text for layout dogfooding.

After a change is merged into `main`, CI converts this Markdown file to `web-ui-scenarios.xlsx` and publishes it as the `web-ui-scenarios` workflow artifact.
Execution results, test dates, testers, and notes can be recorded in the generated workbook.

## Releases

The `Bump version` workflow runs every Tuesday and can also be dispatched manually for the intended SemVer increment.
It calculates the next tag version and includes that increment in the generated release commit.
If no GitHub Release exists yet, a `minor` bump bootstraps `v0.1.0`.
It creates a draft pull request from the `release` branch containing the generated CHANGELOG entry.

Review the draft pull request's version, release notes, labels, and milestone, then merge it after CI succeeds.
The version calculation reserves every existing semantic-version Git tag, even when a previous release attempt did not create a GitHub Release.
After the merge, make sure the GitHub Actions secret `HOMEBREW_TAP_GITHUB_TOKEN` has `contents: write` permission for `9renpoto/homebrew-tap`, and tag the merged commit with its CHANGELOG version:
The release preflight verifies this permission by creating an unreferenced Git blob, without changing a branch or file in the tap repository.

```sh
git checkout main
git pull --ff-only
git tag --annotate vX.Y.Z --message "Release vX.Y.Z"
git push origin vX.Y.Z
```

Push the tag only; do not publish a GitHub Release manually.
Do not move or reuse a tag after pushing it; prepare the next version if a release attempt has already published any artifact.
Pushing the tag triggers the release workflow, which uses the reviewed CHANGELOG entry as the Release body, uploads Darwin and Linux archives with `checksums.txt`, updates the Homebrew tap, and then publishes the GitHub Release.
The container workflow applies the same tag-to-CHANGELOG check before publishing an image.

After it completes, verify the published install path in a clean environment:

```sh
brew install 9renpoto/tap/casemd
casemd --version
```

## Usage

Show the available flags:

```sh
casemd --help
```

Validate Markdown files before converting them:

```sh
casemd validate --input notes.md
casemd validate --input notes.md --input follow-up.md
```

Validation produces no output artifacts, reports success and the input file count on standard output, and exits with code `0` when all inputs are valid.
Invalid inputs exit with code `1` and report the file, line number, validation rule, and suggested correction to standard error.
The validator checks heading titles and hierarchy, supported heading levels, and the presence of ordered steps and task-list checkpoints in each case.
Use `casemd validate --help` to see the available flags.

Convert one Markdown file to CSV and XLSX:

```sh
casemd \
  --input notes.md \
  --csv-output build/notes.csv \
  --spreadsheet-output build/notes.xlsx
```

Pass `--input` more than once to combine files into one workbook.
Each input file becomes a separate worksheet in the workbook.

```sh
casemd \
  --input notes.md \
  --input follow-up.md \
  --spreadsheet-output build/all-notes.xlsx
```

Create a Google Spreadsheet by providing an access token:

```sh
GOOGLE_SHEETS_ACCESS_TOKEN=ya29.example-token \
  casemd \
  --input notes.md \
  --google-spreadsheet-title "Inspection Sheet Export"
```

Start the local preview web UI on port 3000:

```sh
casemd serve
```

Set `CASEMD_WEB_ADDR` or pass an address as the second argument to change the bind address.
The web UI exposes `GET /healthz` and `POST /api/preview` in addition to the browser interface.

Generate a diff-based GitHub PR checklist comment:

```sh
casemd pr-comment \
  --base-dir /tmp/base \
  --input scenarios/web-ui.md \
  --json
```

See the [PR comment reference](docs/reference/pr-comment.md) for `--existing-comment`, `--key`, `--output`, and the JSON output schema.

<details>
<summary>日本語</summary>

利用できるフラグを表示します。

```sh
casemd --help
```

変換前に Markdown ファイルの形式を検証します。

```sh
casemd validate --input notes.md
casemd validate --input notes.md --input follow-up.md
```

すべての入力が正しい場合は成功メッセージと入力ファイル数を標準出力に表示し、終了コード `0` で終了します。
入力に問題がある場合は終了コード `1` で終了し、ファイル名、行番号、検証ルール、修正案を標準エラー出力に表示します。
見出しのタイトルと階層、対応する見出しレベル、各ケースの番号付き手順とタスクリストのチェックポイントを検証します。
検証では成果物を生成しません。
利用できるフラグは `casemd validate --help` で確認できます。

Markdown ファイルを CSV と XLSX に変換します。

```sh
casemd \
  --input notes.md \
  --csv-output build/notes.csv \
  --spreadsheet-output build/notes.xlsx
```

`--input` を複数回指定すると、ファイルを 1 つのブックにまとめられます。
入力ファイルごとにブック内のワークシートが 1 枚作成されます。

アクセストークンを指定して Google スプレッドシートを作成します。

```sh
GOOGLE_SHEETS_ACCESS_TOKEN=ya29.example-token \
  casemd \
  --input notes.md \
  --google-spreadsheet-title "Inspection Sheet Export"
```

ポート 3000 でローカルのプレビュー Web UI を起動します。

```sh
casemd serve
```

バインドアドレスを変更するには `CASEMD_WEB_ADDR` を設定するか、第 2 引数にアドレスを指定します。
ブラウザー画面に加えて、`GET /healthz` と `POST /api/preview` を提供します。

差分ベースの GitHub PR チェックリストコメントを生成します。

```sh
casemd pr-comment \
  --base-dir /tmp/base \
  --input scenarios/web-ui.md \
  --json
```

`--existing-comment`、`--key`、`--output`、JSON 出力スキーマの詳細は [PR コメントリファレンス](docs/reference/pr-comment.md) を参照してください。

</details>

## Input format

For the exact accepted notation and text handling, read the [input format reference](docs/reference/input-format.md).

Use headings to define the inspection hierarchy and lists to define execution details:

| Markdown element | Meaning | Output column |
| --- | --- | --- |
| `#` heading | Optional document title | — |
| `##` heading | Major item | Major Item |
| `###` heading | Medium item | Medium Item |
| `####` heading | Individual inspection case | Minor Item |
| Ordered list such as `1.` | Validation steps | Validation Steps |
| Task list such as `* [ ]` | Checkpoints | Checkpoints |

The generated table also contains blank `Result`, `Test Date`, `Tester`, and `Notes` columns for execution records.
Each checkpoint becomes a separate row so its execution record is independent.
Validation steps retain their order and line breaks on every checkpoint row.
Inline code written with backticks, such as `` `user@example.com` ``, is exported without its delimiters and shown in a monospace font in Excel and Google Sheets.
An unmatched backtick delimiter remains literal so no scenario text is silently lost.

Example:

```markdown
# Inspection Sheet

## Setup
### Environment
#### Dependencies

1. Install required packages
2. Confirm default configurations
* [ ] Packages installed successfully
* [ ] Defaults match specification
```

The repository includes [`notes.md`](notes.md) and [`follow-up.md`](follow-up.md) as working examples.

<details>
<summary>日本語</summary>

正確な記法と文字列の扱いは[入力形式リファレンス](docs/reference/input-format.md)を参照してください。

見出しで点検階層を定義し、リストで実行内容を定義します。

| Markdown 要素 | 意味 | 出力列 |
| --- | --- | --- |
| `#` 見出し | 任意のドキュメントタイトル | — |
| `##` 見出し | 大項目 | Major Item |
| `###` 見出し | 中項目 | Medium Item |
| `####` 見出し | 個別の点検ケース | Minor Item |
| `1.` などの番号付きリスト | 検証手順 | Validation Steps |
| `* [ ]` などのタスクリスト | チェックポイント | Checkpoints |

生成される表には、実行記録用に `Result`、`Test Date`、`Tester`、`Notes` の空列も含まれます。
チェックポイントは 1 件ずつ行へ展開されるため、個別に実施記録を残せます。
検証手順は各チェックポイント行で順序と改行を保持します。
`` `user@example.com` `` のようなバッククォートによるインラインコードは、区切り記号を除いて Excel と Google スプレッドシートでは等幅フォントで表示します。
閉じていないバッククォートは、シナリオ本文を失わないようリテラルのまま出力します。

リポジトリには実行例として [`notes.md`](notes.md) と [`follow-up.md`](follow-up.md) が含まれています。

</details>

## eval-spec-maker compatibility

casemd is inspired by [`ryuta46/eval-spec-maker`](https://github.com/ryuta46/eval-spec-maker), but it is not a drop-in compatible replacement.

Read [`ADR-0002`](docs/adr/0002-define-eval-spec-maker-compatibility-boundary.md) before migrating existing eval-spec-maker specifications or depending on v1 compatibility details.

Project design decisions and terminology are documented in [`docs/`](docs/), with ADRs under [`docs/adr/`](docs/adr/).

## API

The preview server provides the following HTTP endpoints when `casemd serve` is running:

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/` | Open the Markdown-to-CSV preview UI. |
| `GET` | `/healthz` | Return `{"status":"ok"}` when the server is ready. |
| `POST` | `/api/preview` | Convert a JSON body containing `name` and `markdown` into CSV. |

Example request:

```sh
curl --fail \
  -H 'Content-Type: application/json' \
  -d '{"name":"notes.md","markdown":"## Setup\n### Environment\n#### Dependencies\n1. Install required packages\n* [ ] Packages installed successfully"}' \
  http://localhost:3000/api/preview
```

## Container Image

The web UI is published as a small multi-architecture image at `ghcr.io/9renpoto/casemd`.

The image supports Linux `amd64` and `arm64` and listens on port `3000`.

Only two tags are published for each release: `latest` and the exact Git tag name, such as `v0.1.0`.
The image label and the `casemd --version` output inside the image use that same tag name.

Use a version tag in production when you need reproducible deployments.

```sh
docker pull ghcr.io/9renpoto/casemd:latest
docker run --detach --name casemd --publish 3000:3000 ghcr.io/9renpoto/casemd:latest

# Check the service
curl --fail http://localhost:3000/healthz
```

Push a version tag such as `v0.1.0` to publish `latest` and `v0.1.0`.

## Development

Install the Git commit hooks with [`hk`](https://hk.jdx.dev/):

```sh
hk install
```

Run focused checks during development:

```sh
go build ./cmd/casemd
go test ./... -cover
go vet ./...
typos
```

The project follows clean-architecture boundaries.
Application orchestration lives in `internal/app`, domain parsing lives in `internal/core`, and interface adapters live in `internal/interfaces`.

## Contributing

Bug reports and pull requests are welcome.
Please keep changes focused, add or update tests for behavior changes, run `go test ./...` locally, ensure the `hk` commit hook passes, and describe architectural impact in the pull request.

## Security

Please report security issues according to [`SECURITY.md`](SECURITY.md).

## Acknowledgments

The Markdown inspection-sheet format is inspired by [`ryuta46/eval-spec-maker`](https://github.com/ryuta46/eval-spec-maker).

## License

[MIT](LICENSE) © 2026 9renpoto

<details>
<summary>日本語</summary>

## API

`casemd serve` の起動中は、次の HTTP エンドポイントを利用できます。

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` | `/` | Markdown から CSV へのプレビュー UI を開きます。 |
| `GET` | `/healthz` | サーバーが準備できている場合に `{"status":"ok"}` を返します。 |
| `POST` | `/api/preview` | `name` と `markdown` を含む JSON を CSV に変換します。 |

## 開発

[`hk`](https://hk.jdx.dev/) で Git のコミットフックをインストールします。

```sh
hk install
```

## コントリビューション

バグ報告とプルリクエストを歓迎します。
変更は小さく保ち、動作を変更する場合はテストを追加または更新し、ローカルで `go test ./...` を実行して `hk` コミットフックが通ることを確認してください。

## セキュリティ

セキュリティ上の問題は [`SECURITY.md`](SECURITY.md) に従って報告してください。

## 謝辞

Markdown の点検シート形式は [`ryuta46/eval-spec-maker`](https://github.com/ryuta46/eval-spec-maker) に着想を得ています。

## ライセンス

[MIT](LICENSE) © 2026 9renpoto

</details>
