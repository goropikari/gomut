# gomut

[![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/goropikari/gomut)

`gomut` は Go 向けの mutation testing CLI です。

ソースコードを変異させ、各 mutation ごとに `go test` を実行して、テストの弱い部分を機械的に見つけるために使います。

このリポジトリは、AI を使った vibe coding の成果物です。

英語版の README は [README.md](README.md) を参照してください。

## 機能

- 単一の Go パッケージに対して mutation testing を実行
- `./...` でリポジトリ内の全 Go パッケージを対象化
- `diff` サブコマンドで git 差分に含まれるファイルだけを走査
- 一時的なコピー上で安全に mutation testing を実行
- `--parallel` で mutation を並列実行
- AST から mutation 候補を検出
- mutation ごとに `go test` を実行して結果を分類
- `--timeout` で mutation ごとのタイムアウトを設定
- `--progress` で進捗表示を制御
- `--mode` / `--enable` / `--disable` で mutation 種別を絞り込み
- 結果を JSON Lines 形式で出力
- HTML レポートを任意で生成
- IDE 連携向けに SARIF レポートを生成

## インストール

```bash
go install ./cmd/gomut
```

## Dev Container

このリポジトリには Go 1.27 向けの dev container が含まれています。

開発用ツールが必要な場合は、次を実行してください。

```bash
make install-dev-tools
```

`codex`、`dprint`、`gitleaks` をまとめて導入します。

## 使い方

### パッケージ単位

`./sample` は 1 パッケージ、`./sample/...` は `sample/` 配下の全パッケージを対象にします。
たとえば `./sample/...` は `./sample/alpha` や `./sample/beta` のようなパッケージを拾います。

```bash
gomut ./sample
gomut ./sample/...
```

### リポジトリ内のパッケージ

```bash
gomut ./...
```

### diff モード

```bash
gomut diff HEAD~1..HEAD
gomut diff main...HEAD
gomut diff main
```

### 安全な実行

`gomut` は各 mutation を一時ディレクトリ上のコピーで実行するため、途中で止まっても作業ツリーに変更が残りません。

### 並列実行

`gomut` は `--parallel <n>` で mutation 候補を並列実行できます。

- 既定の worker 数は CPU コア数です。
- `--parallel 1` を指定すると順次実行と同じ振る舞いになります。
- 各 worker は独立した一時コピーを使い、結果をまとめてから出力するため、JSONL は壊れません。

### 1行につき1ミュータント

`--one-per-line` を指定すると、カバレッジ・mutation 種別・除外ルールで絞り込んだ候補から、ファイルごとに各行で1件をランダムに選びます。既定では、条件を満たすすべての候補を実行します。

```bash
gomut ./sample --one-per-line
gomut diff HEAD~1..HEAD --one-per-line
```

### JSON Lines 出力

```bash
gomut ./internal/gomut --jsonl
gomut ./internal/gomut --jsonl mutations.jsonl
gomut ./internal/gomut --type lived --jsonl
gomut ./internal/gomut --mode all --disable string_literal --jsonl
gomut ./internal/gomut --enable bitwise_operator --disable return --jsonl
gomut ./internal/gomut --jsonl mutations.jsonl --html report.html
```

### HTML 出力

```bash
gomut ./internal/gomut --html
gomut ./internal/gomut --html report.html
gomut ./internal/gomut --jsonl mutations.jsonl --html report.html
```

### SARIF 出力

```bash
gomut ./internal/gomut --sarif
gomut ./internal/gomut --sarif gomut.sarif
gomut ./internal/gomut --jsonl mutations.jsonl --sarif gomut.sarif
```

Neovim で使う場合は、SARIF を読めるプラグインや importer に生成ファイルを渡すと、`LIVED` の mutation を診断として表示できます。

### タイムアウト

各 mutation の実行には個別のタイムアウトがあり、デフォルトは `10s` です。

```bash
gomut ./sample --timeout 30s
```

`.gomut.yaml` にも設定できます。

```yaml
timeout: 30s
```

CLI のフラグと位置引数は config ファイルの値より優先されます。

### progress

`--progress=auto|on|off` で mutation の進捗表示を `stderr` に出すか制御できます。

```bash
gomut ./sample --jsonl mutations.jsonl --progress=on
```

`auto` が既定値です。対話的な端末では進捗を表示し、非 TTY や CI では静かに動作します。
進捗を見やすくしたい場合は、JSONL を `stdout` ではなくファイルに出してください。

`.gomut.yaml` にも設定できます。

```yaml
progress: on
```

CLI フラグは config ファイルの値より優先されます。

### config ファイル

`gomut` はカレントディレクトリの `.gomut.yaml` を優先して読みます。存在しない場合は `~/.gomut/config.yaml` を読みます。`--config` で別ファイルを指定することもできます。

```yaml
target:
  mode: package
  value: ./sample/...
timeout: 30s
progress: on
parallel: 4
jsonl: mutations.jsonl
html: report.html
sarif: report.sarif
type:
  - lived
kind:
  mode: standard
  enable:
    - bitwise_operator
  disable:
    - return
exclude:
  - "*.pb.go"
  - "*_mock.go"
  - internal/generated
isolation:
  copy_exclude:
    - tmp
    - internal/cache/**
```

`exclude` は mutation 候補を除外します。`isolation.copy_exclude` は gomut が隔離用の一時リポジトリコピーを作るときに、ファイルまたはディレクトリをコピー対象から除外します。entry 名、リポジトリ相対パス、glob パターンを指定できます。

JSON Schema は [docs/gomut-config.schema.json](docs/gomut-config.schema.json) を参照してください。

## 出力

JSON Lines はデフォルトで `stdout` に出ます。

- `--jsonl` だけを指定した場合は `stdout` に出力
- `--jsonl <path>` を指定した場合はそのファイルに出力
- `--html` だけを指定した場合は HTML レポートを `stdout` に出力
- `--html <path>` を指定した場合はそのファイルに出力
- `--html <path>` を指定して `--jsonl` を付けない場合、JSONL 出力は抑止される
- `--sarif` だけを指定した場合は SARIF レポートを `stdout` に出力
- `--sarif <path>` を指定した場合はそのファイルに出力
- 複数の path なしの機械可読出力を同時に要求した場合、`stdout` を使えるのは 1 つだけです。残りはファイル path を指定してください
- `--progress=auto|on|off` で mutation の進捗表示を `stderr` に出すか制御できる
- `--progress` の既定値は `auto` で、対話的な端末では進捗を表示し、非 TTY や CI では静かに動作する
- `--mode` は基本となる mutation kind の集合を選ぶ (`standard` または `all`)
- `--enable` で選択中の mode に kind を追加する
- `--disable` で kind を除外する。`--enable` より優先される
- `--exclude` で mutation 生成前に除外するファイルパターンを追加する
- kind フラグを省略した場合は `standard` が既定になる
- kind の選択は JSONL レコード、HTML レポート、summary のすべてに反映される
- `--type` は mutation 実行後の結果を絞り込む
- `--type` は単一指定、カンマ区切り、繰り返し指定に対応する
- `--type` は JSONL 出力と `stderr` の summary の両方に反映される
- 除外されたファイルや候補は mutation 生成前にスキップされる
- 除外理由は `stderr` に出力される

集計サマリや補助メッセージは `stderr` に出ます。

各 JSONL レコードには次の情報が入ります。

- `target`
- `started_at`
- `command`
- `summary`
- `mutation`

JSON Schema は [docs/jsonl-record.schema.json](docs/jsonl-record.schema.json) を参照してください。

`started_at` は実際の実行では RFC3339 形式の時刻になります。

`mutation` には少なくとも次が含まれます。

- `file`
- `line`
- `kind`
- `original`
- `replacement`
- `result`
- `message`

`result` の値は次のとおりです。

- `KILLED`
- `LIVED`
- `NOT COVERED`
- `TIMED OUT`
- `NOT VIABLE`

`--type` には小文字を使います。`not-covered` や `timed-out` のようなハイフン区切り、`not covered` のような空白区切りも受け付けます。

## 除外ルール

候補の探索時に、import 宣言と、`log.Printf` や `slog.Info` など標準ライブラリのパッケージレベルのログ出力関数呼び出しを引数ごと除外します。別名 import とドット import にも対応します。制御フローに影響する `log.Fatal` や `log.Panic` などは引き続き変異の対象です。

`gomut` は複数の除外ルールに対応しています。

- `.gomut.yaml` の `exclude` によるファイルパターン指定
- コマンド引数の `--exclude` によるファイルパターン指定
- `//gomut:ignore` による関数単位・行単位・ブロック単位の除外

ファイルパターンはリポジトリ相対パスに対して評価されます。フルパスにもベース名にも一致するので、たとえば次のように書けます。

```yaml
exclude:
  - "*.pb.go"
  - "*_mock.go"
  - internal/generated
```

`//gomut:ignore` は、注釈した関数・文・ブロックに適用されます。通常は除外理由を `stderr` に出しません。診断が必要なときは `--verbose` を付けると、除外理由を `stderr` に表示します。

## 対応 mutation

現在対応している mutation 種別は次のとおりです。

| 種類                    | 例                                                                             |
| ----------------------- | ------------------------------------------------------------------------------ |
| `comparison_operator`   | `==` -> `!=`、`!=` -> `==`、`<` -> `<=`、`>` -> `>=`、`<=` -> `<`、`>=` -> `>` |
| `logical_operator`      | `&&` -> \|\|、\|\| -> `&&`                                                     |
| `guard_clause`          | 単純な guard clause の return 差し替え                                         |
| `arithmetic_operator`   | `+` -> `-`、`-` -> `+`、`*` -> `/`、`/` -> `*`、`%` -> `*`                     |
| `bitwise_operator`      | `&` -> \|、\| -> `&`、`^` -> `&`、`&^` -> \|                                   |
| `shift_operator`        | `<<` -> `>>`、`>>` -> `<<`                                                     |
| `assignment_arithmetic` | `+=` -> `-=`, `-=` -> `+=`, `*=` -> `/=`, `/=` -> `*=`, `%=` -> `*=`           |
| `assignment_shift`      | `<<=` -> `>>=`、`>>=` -> `<<=`                                                 |
| `assignment_bitwise`    | `&=` -> \|=、\|= -> `&=`、`^=` -> `&=`、`&^=` -> \|=                           |
| `inc_dec`               | `++` -> `--`、`--` -> `++`                                                     |
| `control_flow`          | `if` / `for` / `switch` の条件反転                                             |
| `loop_control`          | `for` / `range` ループ内の `break` -> `continue`、`continue` -> `break`        |
| `return`                | `return true` -> `return false`、`return false` -> `return true`               |
| `nil_check`             | `== nil` -> `!= nil`、`!= nil` -> `== nil`                                     |
| `boolean_literal`       | `true` -> `false`、`false` -> `true`                                           |
| `integer_literal`       | `0` -> `1`、0 以外の整数リテラル -> `0`                                        |
| `float_literal`         | `0.0` -> `1.0`、`0.0` 以外の浮動小数点リテラル -> `0.0`                        |
| `rune_literal`          | `'a'` -> `'b'`、`'a'` 以外の rune リテラル -> `'a'`                            |
| `unary_not`             | `!x` -> `x`                                                                    |
| `unary_minus`           | `-x` -> `x`                                                                    |
| `unary_bitwise_not`     | `^x` -> `x`                                                                    |
| `string_literal`        | `""` -> `"mutated"`、空でない文字列リテラル -> `""`                            |

既定の `standard` kind セットは次のとおりです。

- `comparison_operator`
- `logical_operator`
- `arithmetic_operator`
- `guard_clause`
- `return`
- `nil_check`

## 前提条件

- mutation 実行前に baseline の `go test` が通ること
- Go 1.27 以上が必要
- `diff` では git が必要

## テスト

テスト方針は [docs/testing-guidelines.md](docs/testing-guidelines.md) にまとめています。

要点:

- `testify` を使う
- AAA パターンで書く
- `t.Run` を常に使う
- 可読性が明確に上がる場合を除いてテーブル駆動テストは避ける
- テスト関数名は `Test{対象関数名}` を基本にする

## 開発

```bash
go test ./...
```

```bash
make fmt
```

```bash
make lint
```

必要に応じて、次のコマンドで挙動確認できます。

```bash
go run ./cmd/gomut ./sample --jsonl
./gomut ./...
```
