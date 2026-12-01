# Glossary

## Source of truth

The authoritative representation of a test definition. In casemd, this is the Markdown file managed in Git.

## Derived artifact

An output generated from the source of truth.
CSV, XLSX, Google Sheets, and PR checklist comments are derived artifacts and are not synchronized back to Markdown.

## Checkpoint

An individual task-list item representing a result to verify. Each checkpoint becomes its own spreadsheet row so execution records remain independent.

## Execution record

Information captured while performing a checkpoint: result, test date, tester, and notes.

## Rich Markdown

Inline notation in a scenario definition that conveys presentation meaning, such as marking text as code.

## PR checklist comment

A derived Markdown comment posted on a pull request to record manual verification progress as interactive task-list checkboxes.

## Case fingerprint

A deterministic content identifier for a test case used to detect changes and preserve existing checkbox states across comment updates.

<details>
<summary>日本語</summary>

# 用語集

## 正本 / Source of truth

テスト定義の正式な表現です。casemdではGitで管理するMarkdownファイルを指します。

## 派生成果物 / Derived artifact

正本から生成される出力です。
CSV、XLSX、Google Sheets、PR チェックリストコメントは派生成果物であり、Markdown へ逆同期しません。

## チェックポイント / Checkpoint

確認する結果を表す個別のタスクリスト項目です。実施記録を独立させるため、各チェックポイントはスプレッドシートの1行になります。

## 実施記録 / Execution record

チェックポイントの実行時に記録する結果、実施日、担当者、備考です。

## Rich Markdown

コードとしての強調など、表示上の意味を伝えるシナリオ定義内のインライン記法です。

## PR チェックリストコメント / PR checklist comment

手動確認の進捗を対話的なタスクリストのチェックボックスとして記録するため、プルリクエストへ投稿する派生 Markdown コメントです。

## ケースフィンガープリント / Case fingerprint

テストケースの変更を検出し、コメント更新時に既存のチェック状態を維持するために使う決定論的な内容識別子です。

</details>
