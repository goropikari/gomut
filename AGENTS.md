# AGENTS.md

## Purpose

`gomut` は Go 向けの mutation testing CLI です。エージェント作業では、主に次を前提に扱います。

- `gomut ./sample` のような位置引数で単一パッケージを対象化できる
- `gomut ./...` でリポジトリ内の Go パッケージを対象化できる
- `diff` サブコマンドで git 差分に含まれる対象を走査できる
- mutation ごとに `go test` を実行し、結果を分類する
- 結果は JSON Lines で出力できる

## Output Contract

- `stdout` は JSON Lines の出力先
- `--jsonl` 単体なら stdout に出力する
- `--jsonl` にファイルパスを指定した場合のみ、そのファイルに書き込む
- 集計サマリや補助メッセージは `stderr` に出す
- JSONL の `mutation` には少なくとも次を含める
  - `file`
  - `line`
  - `kind`
  - `original`
  - `replacement`
  - `result`
  - `message`
- `LIVED` を拾いやすいように、各レコードには対象情報と集計情報も含める

## Preconditions

- mutation 実行前に baseline の `go test` が通ること
- Go 1.26 以上を前提にする
- `diff` では git が利用可能であること

## Current Scope

初版で扱う mutation は次の範囲。

- 比較演算子
- 論理演算子
- 算術演算子
- guard clause の単純な return 変異

未実装のものは将来追加できる。

## Testing

テスト方針の要点。

- `testify` を使う
- AAA パターンで書く
- `t.Run` を常に使う
- テーブル駆動テストは原則使わない
- テスト関数名は `Test{対象関数名}` を基本にする

## Development

- 全体テスト: `go test ./...`
- format: `make fmt`
- lint: `make lint`
- コードを編集したら `make fmt` と `make lint` でエラーが出ないことも確認する
- 変更後は、必要なら `go run ./cmd/gomut ./sample --jsonl` や `./gomut ./...` で挙動確認する

## Pull Requests

- PR を作るときは `.github/pull_request_template.md` に必ず従う
- PR 本文は GitHub Markdown として正しい記法で書く
- issue 由来の PR では、`Fixes #<issue number>` または `Closes #<issue number>` を PR 本文に含め、merge 時に GitHub が issue を自動 close するようにする

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

When the user types `/graphify`, use the installed graphify skill or instructions before doing anything else.

Rules:

- For codebase questions, first run `graphify query "<question>"` when graphify-out/graph.json exists. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- Dirty graphify-out/ files are expected after hooks or incremental updates; dirty graph files are not a reason to skip graphify. Only skip graphify if the task is about stale or incorrect graph output, or the user explicitly says not to use it.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `graphify update .` to keep the graph current (AST-only, no API cost).
