# unit

[![CI](https://github.com/mame7743/unit/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/mame7743/unit/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/mame7743/unit.svg)](https://pkg.go.dev/github.com/mame7743/unit)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A lightweight library for physical unit conversion and dimensional analysis, focused on engineering and CAE applications.

構造解析で使う材料物性（ヤング率・降伏応力・密度・ポアソン比・線膨張係数）の
単位変換を最小構成で扱う。SI 接頭語、複合単位、温度と温度差、割合（ppm）に対応する。

```console
$ unit 210 GPa N/mm^2
210000 N/mm^2

$ unit '7,850' kg/m^3 t/mm^3
7.85e-9 t/mm^3

$ unit 20 °C K
293.15 K

$ unit --si 210 GPa
2.1e+11 Pa

$ unit --si-base 1 N
1 kg*m/s^2
```

## インストール

[Go](https://go.dev/dl/) 1.27.1 以降が必要です（最低バージョンは [`go.mod`](go.mod) を参照）。

```console
$ go install github.com/mame7743/unit/cmd/unit@latest
```

Go ライブラリとして使う場合は `go get github.com/mame7743/unit` で追加できます。

## CLI

```console
$ unit <value> <from> <to>
$ unit <value+unit>
$ unit --si <value> <from>
$ unit --si <value+unit>
$ unit --si-base <value> <from>
$ unit --quantity <unit>
$ unit --constant <key> [<to>]
$ unit --constants
$ unit normalize <value+unit> --property <key> [--json]
$ unit normalize --batch [--json]
$ unit properties [--json]
```

数値は `1000`、`1.0E6`、`1,000` の形で書ける。カンマは整数部の 3 桁区切りに限る。
成功時は `<変換結果> <変換先の単位>` を標準出力に書き、失敗時は標準エラー出力に
理由を書いて非ゼロで終了する。

### 値と単位を連結した入力

`1.32MPa` や `1,000K` のように値と単位を連結してもよい。値だけを渡すと、その
値と単位をそのまま表示する。

```console
$ unit 1.32MPa        # 1.32 MPa
$ unit '1,000K'       # 1000 K
$ unit -2.5e-3mm      # -0.0025 mm
$ unit --si 1.32MPa   # 1.32e+6 Pa
```

### SI 基本単位・SI 組立単位への変換

変換先を省略すると、SI 基本単位だけの形、または対応する SI 組立単位へ変換する。

```console
$ unit --si 210 GPa        # 2.1e+11 Pa
$ unit --si 1 N/mm^2       # 1e+6 Pa
$ unit --si-base 7.85 g/cm^3   # 7850 kg/m^3
$ unit --si-base 12 ppm/K  # 1.2e-5 1/K
```

`--si` は物理量の表から次元が一致する一貫した SI 単位（`N` `Pa` `J` `W` `Hz`
`Pa*s` `W/(m*K)` など）を選び、該当がなければ基本単位で表す。`--si-base` は常に
`kg` `m` `s` `A` `K` `mol` `cd` だけで表す。基本単位の表記順は `kg`, `m`, `s`, ... で、
分母が複数なら `kg/(m*s^2)` と括弧でくくる。

### 物理量

```console
$ unit --quantity GPa          # pressure (Pa)
$ unit --quantity Pa*s         # dynamic viscosity (Pa*s)
$ unit --quantity J/(kg*K)     # specific heat capacity (J/(kg*K))
$ unit --quantity m^5          # unknown physical quantity
```

### 定数

```console
$ unit --constant g0           # 9.80665 m/s^2
$ unit --constant g0 mm/s^2    # 9806.65 mm/s^2
$ unit --constant c km/s       # 299792.458 km/s
$ unit --constants             # 一覧
```

値は定義値の十進表記で保持し、`big.Rat` を経由して変換する。

### 物性値の正規化

資料から抽出した物性値を、物性ごとの期待次元で検証して保存単位へ変換する。
物性名の判定は AI や取り込み側が行い、CLI は次元の検証と変換だけを担う。
値は十進文字列で返すため、JSON を読む側で意図せず丸められない。

```console
$ unit normalize '210GPa' --property youngs_modulus
youngs_modulus = 210000000000 Pa

$ unit normalize '≥ 250 MPa' --property proof_stress_0_2 --json
{"property":"proof_stress_0_2","name":"0.2% proof stress","qualifier":"gte","values":["250000000"],"unit":"Pa","raw":"≥ 250 MPa"}

$ unit normalize '210 GPa' --property density
unit: dimension mismatch: "210 GPa" (L^-1*M*T^-2) is not density (L^-3*M)

$ unit normalize '7.85 g/cm³' --property density --to-unit 't/mm^3'
density = 0.00000000785 t/mm^3

$ unit properties --json
```

- **質**: `≥` `≤` `>` `<` `~` を qualifier として保持し、範囲 `190–210` は下限と上限を別々に返す。平均や代表値に置き換えない。
- **単位の補完**: 表の列見出しにだけ単位がある場合は `--from-unit 'g/cm^3'` で補う。本文にも単位があれば衝突として拒否する。
- **表記**: `N/mm²`、`kg·m⁻³`、`s⁻¹`、`−40 °C` のようなデータシート表記を読める。
- **バッチ**: `unit normalize --batch` は標準入力の JSON 行を処理し、失敗行は `"error":{"code":...}` を返して残りを継続する（失敗が 1 件でもあれば終了コード `1`）。

```console
$ printf '%s\n' '{"id":"a","value":"210GPa","property":"youngs_modulus"}' \
    '{"id":"b","value":"210 GPa","property":"density"}' | unit normalize --batch
{"id":"a","property":"youngs_modulus",...,"unit":"Pa","raw":"210GPa"}
{"id":"b","error":{"code":"dimension_mismatch",...}}
```

```console
$ unit 1 km m          # 1000 m
$ unit 1 N/mm^2 MPa    # 1 MPa
$ unit 0 K °C          # -273.15 °C
$ unit 12 ppm/K 1/K    # 1.2e-5 1/K
$ unit 1 kg/(m*s^2) Pa # 1 Pa
$ unit 1 m s           # dimension mismatch
$ unit 1 foo m         # unknown unit
```

## ライブラリ

```go
import "github.com/mame7743/unit"

unit.Convert(210, "GPa", "N/mm^2")   // 210000
unit.Convert(7.85, "g/cm^3", "kg/m^3") // 7850
unit.Convert(0, "°C", "K")           // 273.15

value, u, err := unit.ParseQuantity("1.32MPa") // 1.32, MPa
exact, u, err := unit.ParseQuantityRat("1,000K") // 1000（有理数）, K

u, err := unit.Parse("N/mm^2")       // 次元と倍率を取り出す
u.Dim, u.Scale                       // {1,1,-2,0,0,0,0}, 1e6

base, err := unit.SIBaseUnit(u)      // kg/(m*s^2)
derived, err := unit.SIDerivedUnit(u) // Pa

q, ok := unit.QuantityOf(u.Dim)      // {pressure Pa ...}
all := unit.Quantities()             // 物理量の対応表

g0, ok := unit.LookupConstant("g0")  // 9.80665 m/s^2
v, err := g0.Convert("mm/s^2")       // 9806.65

v, err := unit.ParseValue("1,000")   // 1000
```

十進の入力を丸めずに変換したい場合は `ParseValueRat` と `ConvertRat` を使う。
`Convert` は float64 を受け取るため、`-40 °C` のような十進の意図は
呼び出し側の丸めに従う。

```go
v, _ := unit.ParseValueRat("-40")
k, _ := unit.ConvertRat(v, "°C", "K") // 233.15
```

エラーは `errors.Is` で判定できる。

| エラー | 意味 |
| --- | --- |
| `ErrUnknownUnit` | 未登録の単位記号 |
| `ErrSyntax` | 単位式の構文が不正（`errors.Is(err, ErrUnknownUnit)` でも真） |
| `ErrDimensionMismatch` | 次元が異なる |
| `ErrOffsetUnit` | 絶対温度単位を複合単位に使った |
| `ErrTemperatureMode` | 温度と温度差を取り違えた |
| `ErrInvalidNumber` | 数値として解釈できない |
| `ErrOutOfRange` | float64 で表現できない |
| `ErrUnknownQuantity` | 次元に対応する物理量がない |
| `ErrUnknownConstant` | 定数の表にない名前 |
| `ErrUnknownProperty` | 物性の表にないキー |
| `ErrConflictingUnit` | 測定値の単位と指定した単位が衝突 |

`unit.ErrorCode(err)` は、これらのエラーを `unknown_unit` `dimension_mismatch` `invalid_number` `conflicting_units` などのコードに変換する。

## 実装構成

```
.
├── ライブラリ本体（モジュールルート）
│   ├── unit.go      公開 API（Unit, Parse, 構文木の評価）
│   ├── convert.go   次元・温度モードの検証と有理数による変換
│   ├── value.go     数値文字列の解釈と表示
│   ├── si.go        SI 基本単位・SI 組立単位への変換
│   ├── quantity.go  次元 ↔ 物理量 ↔ SI 単位の対応表
│   ├── constant.go  物理定数と変換
│   └── errors.go    エラー定義
├── cmd/unit/        CLI のエントリポイント（薄いラッパー）
├── internal/
│   ├── cli/         CLI の引数処理と出力
│   ├── dim/         SI 基本単位の指数ベクトル
│   ├── lexer/       字句解析（トークン列）
│   ├── parser/      再帰下降パーサー（構文木とエラー位置）
│   ├── property/    物性の期待次元と保存単位
│   └── registry/    単位記号と SI 接頭語の対応表
├── test/            外部テスト（公開 API とビルドした CLI を検証）
└── docs/            テストケース一覧
```

ライブラリのテストは `test/` に置き、公開 API だけを使って検証する。内部の
字句解析・構文解析・レジストリは `internal/*` のパッケージ内でテストする。

単位式は字句解析 → 構文解析 → 評価の 3 段で処理する。

| パッケージ | 役割 |
| --- | --- |
| `internal/lexer` | 字句解析。数値リテラル、単位記号、演算子、括弧を返す。`1/K` は無次元の単位記号、`1K` は値 1 + 単位 K として読む |
| `internal/parser` | `unit := factor (("*" \| "/") factor)*` / `factor := SYMBOL ("^" INTEGER)?` を `Expr` に組み立て、エラーには位置を含める |
| `unit.go` | `Expr` を次元と倍率に評価して `Unit` を返す |
| `si.go` | 次元から SI 基本単位の式を組み立て、物理量の表から一貫した SI 単位を選ぶ |
| `quantity.go` | 次元 → 物理量 → SI 単位の対応表（面積・速度・粘度・熱伝導率など） |
| `constant.go` | 物理定数（`g0`, `c`, `atm`, `h`, `k`, `NA`, `e`, `R`, `sigma`）と変換 |
| `internal/registry` | 単位記号と接頭語 1 段の解決。倍率は正確な `*big.Rat` |
| `internal/property` | 物性キー・期待次元・保存単位の対応表 |
| `measure.go` | qualifier（`≥` など）と範囲の解釈 |
| `normalize.go` | 次元検証、保存単位への変換、エラーコード |
| `internal/cli` | 引数・フラグの解釈と出力。`Run(args, stdin, stdout, stderr) int` で終了コードを返す |
| `cmd/unit` | `os.Exit(cli.Run(...))` だけのエントリポイント |
| `internal/dim` | 次元ベクトルの加減・累乗・表示 |
| `convert.go` | 次元と温度モードの検証、有理数による変換 |
| `value.go` | 数値文字列の解釈と表示 |

## 対応単位

| 分類 | 記号 |
| --- | --- |
| SI 基本単位 | `m` `kg` `g` `s` `A` `K` `mol` `cd` |
| SI 組立単位 | `N` `Pa` `J` `W` `Hz` |
| 非 SI（工学） | `t`（1 t = 1000 kg） |
| 温度 | `K` `°C`（絶対温度）、`ΔK` `Δ°C`（温度差） |
| 無次元 | `1` `%` `ppm` `ppb` |

SI 接頭語は `Q R Y Z E P T G M k h da d c m µ n p f a z y r q` に対応する
（`µ` と `μ` の両方を受け付ける）。接頭語は 1 つだけ付けられ、`kg` と `t` には付けられない。

複合単位は `*`（積）、`/`（商）、`^`（整数指数）、`(` `)`（括弧）で書く。
括弧の中の因子には外側の `/` と指数が配られる。

```
$ unit 1 mm^2 m^2          # 1e-6 m^2
$ unit 1 m/ms m/s          # 1000 m/s
$ unit 1 t*mm/s^2 N        # 1 N
$ unit 1 'kg/(m*s^2)' Pa   # 1 Pa
$ unit 1 '(m/s)^-1' s/m    # 1 s/m
$ unit 1 '1/(1/s)' s       # 1 s
```

## 設計上の注意

- 倍率計算は `math/big.Rat` で行う。10 の累乗は二進小数で表せないため、
  float64 の倍率を掛けると `500 ppm → %` が `0.049999999999999996` になる。
- `1e300 Qm → Rm` のように float64 の中間値では桁あふれする変換も、
  最終結果が表現できれば成功する。
- 温度と温度差は相互変換しない。`°C` は複合単位に使えない。
- `ppm` は無次元比であり、質量濃度（`kg/m^3` など）への変換は次元不一致として拒否する。

## テスト・CI

[GitHub Actions](https://github.com/mame7743/unit/actions/workflows/ci.yml) は `main` への push・プルリクエストで、Linux・macOS・Windows 上のテストを実行します。Linux では `gofmt`、`go vet`、レース検出も実行します。カバレッジは各実行の Summary に表示され、Artifacts の `go-coverage` からプロファイルを取得できます。

ローカルで確認するには、リポジトリのルートで以下を実行します。`gofmt -l .` は未整形ファイルがなければ何も表示しません。

```console
$ gofmt -l .
$ go vet ./...
$ go test ./...
$ go test ./test -run TestMaterialProperties -v  # 材料物性のケースだけ
```

Linux の CI と同じ方法でレース検出とカバレッジを確認するには、レース検出に対応した環境で次を実行します。

```console
$ go test -race -covermode=atomic -coverpkg=./... -coverprofile=coverage.out ./...
$ go tool cover -func=coverage.out
```

テストは次の 3 層に分かれている。

| 置き場所 | 対象 |
| --- | --- |
| `test/` | 公開 API の変換・数値・SI・物理量・定数・正規化、ビルドした CLI の結合テスト |
| `internal/*` | 字句解析・構文解析・レジストリ・次元の内部挙動 |
| `internal/cli` | フラグ・引数・終了コード・出力 |

テストケースの一覧は [docs/test-cases.md](docs/test-cases.md) にある。

## ライセンス

[MIT License](LICENSE)。
