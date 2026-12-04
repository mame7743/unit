# 単位変換ライブラリ・CLI テストケース案

数値と単位記号を受け取り、SI 接頭語を判定して、同じ次元の単位へ変換する。まず下記の期待値をテストにし、失敗を確認してから最小限の実装を追加する。言語・公開 API・CLI の引数形式は未確定。

## MVP：構造解析で使う材料物性

線形弾性の静解析・動解析で使う材料物性を優先する。**`N–m–kg–s` 系と `N–mm–t–s` 系の間で弾性率・密度・無次元量を変換し、温度・温度差・割合も扱えること**を初回リリースの受け入れ条件にする。降伏応力・引張強さも弾性率と同じ圧力次元として変換できることを確認する。

| ID | 物性・確認項目 | 入力 | 期待結果 |
| --- | --- | --- | --- |
| M01 | ヤング率 | `210 GPa → N/mm^2` | `210000 N/mm^2` |
| M02 | せん断弾性率 | `80 GPa → MPa` | `80000 MPa` |
| M03 | 体積弾性率 | `160 GPa → Pa` | `1.6e11 Pa` |
| M04 | 降伏応力・引張強さ | `250 MPa → N/mm^2`、`400 MPa → Pa` | `250 N/mm^2`、`4e8 Pa` |
| M05 | 密度（材料データシートから SI へ） | `7.85 g/cm^3 → kg/m^3` | `7850 kg/m^3` |
| M06 | 密度（mm ベースのモデルへ） | `7850 kg/m^3 → t/mm^3` | `7.85e-9 t/mm^3` |
| M07 | 密度の逆変換と質量単位の取り違え防止 | `7.85e-9 t/mm^3 → kg/m^3`、`7850 kg/m^3 → kg/mm^3` | `7850 kg/m^3`、`7.85e-6 kg/mm^3`。`t/mm^3` と `kg/mm^3` の数値は `1000` 倍異なる |
| M08 | ポアソン比・ひずみ | `0.3 1 → 1`、`0.002 1 → 1` | `0.3`、`0.002`。`1` は無次元の記号 |
| M09 | 次元の取り違え防止 | `210 GPa → kg/m^3`、`0.3 1 → MPa` | いずれも次元不一致 |
| M10 | モデルの単位系の整合性 | `1 t*mm/s^2 → N`、`1 N/mm^2 → MPa` | `1 N`、`1 MPa` |
| M11 | CLI での材料データ変換 | `unit '7,850' 'kg/m^3' 't/mm^3'`、`unit 2.1E2 GPa 'N/mm^2'` | 終了コード `0`、それぞれ `7.85e-9 t/mm^3`、`210000 N/mm^2` を表す値を出力する |

MVP では `m`、`s`、`kg`、`g`、`t`、`N`、`Pa`、`1` と、上表に必要な接頭語・複合単位を扱う。`t`（トン）は SI 単位ではないが、`1 t = 1000 kg` として MVP に含める。物性値の妥当性（ポアソン比の範囲など）や、材料モデル自体の検証は単位変換とは分ける。

### 温度・温度差・割合

単独の `°C` と `K` は温度、`Δ°C` と `ΔK` は温度差として扱う。複合単位中の `K` は温度差の尺度とし、オフセットを含む `°C` は複合単位に使わない。`%`、`ppm`、`ppb` はここでは無次元比の表記とし、質量比・モル比・体積比の間の換算は行わない。

| ID | 確認項目 | 入力 | 期待結果 |
| --- | --- | --- | --- |
| M12 | 温度のオフセット | `0 °C → K`、`273.15 K → °C` | `273.15 K`、`0 °C` |
| M13 | 負の摂氏温度と絶対零度 | `-40 °C → K`、`0 K → °C` | `233.15 K`、`-273.15 °C` |
| M14 | 温度差にオフセットを適用しない | `20 Δ°C → ΔK`、`-20 ΔK → Δ°C` | `20 ΔK`、`-20 Δ°C` |
| M15 | 温度と温度差を混同しない | `20 °C → ΔK`、`20 Δ°C → K` | いずれも拒否する |
| M16 | 線膨張係数と複合単位 | `12 ppm/K → 1/K`、`12 ppm/K → 1/Δ°C`、`12 ppm/°C → 1/K` | 順に `1.2e-5 1/K`、`1.2e-5 1/Δ°C`、オフセット単位を含む式として拒否 |
| M17 | 割合の変換 | `1 ppm → 1`、`500 ppm → %`、`1 % → ppm`、`1 ppm → ppb` | `1e-6`（無次元）、`0.05 %`、`10000 ppm`、`1000 ppb` |
| M18 | 割合と濃度の区別 | `1 ppm → kg/m^3` | 次元不一致。無次元比を質量濃度（`kg/m^3` や `mg/L`）として扱わない |
| M19 | CLI での温度と割合 | `unit 20 '°C' K`、`unit 500 ppm '%'` | 終了コード `0`、それぞれ `293.15 K`、`0.05 %` を表す値を出力する |

MVP には `°C`、`K`、`Δ°C`、`ΔK`、`%`、`ppm`、`ppb` と、上表の線膨張係数の変換を追加する。華氏、`µε`、減衰・粘弾性、応力–ひずみ曲線の一括変換、インチ・ポンド系は次の候補とする。以下のテスト一覧には MVP の先に広げる候補も含む。

## 1. 単位記号・SI 接頭語の判定

| ID | 入力 | 期待結果 |
| --- | --- | --- |
| U01 | `m`, `kg`, `s`, `A`, `K`, `mol`, `cd` | SI 基本単位として認識し、それぞれ長さ・質量・時間・電流・熱力学温度・物質量・光度を返す |
| U02 | `g`, `mg`, `kg` | すべて質量。kg に対する倍率は順に `10^-3`, `10^-6`, `1` |
| U03 | `m`, `mm`, `ms`, `mol` | `m` はメートル、`mm` はミリメートル、`ms` はミリ秒、`mol` はモル。登録済み記号との完全一致を先に判定する |
| U04 | `Pa`, `kPa`, `MPa`, `mPa`, `daPa` | 同じ圧力単位。Pa に対する倍率は順に `1`, `10^3`, `10^6`, `10^-3`, `10^1` |
| U05 | `µm`, `μm` | マイクロ記号 `µ` とギリシャ文字 `μ` はどちらも `10^-6 m` として扱う（提案） |
| U06 | `kkg`, `mkg`, `kmm` | 拒否する。`kg` に接頭語を追加できず、接頭語も重ねられない |
| U07 | `pa`, `KPa`, `foo`, 空文字 | 不正または未登録の単位として拒否する。記号の大文字・小文字を区別する |
| U08 | `N`, `Pa`, `J`, `W`, `Hz` | SI 組立単位として認識し、順に力・圧力・エネルギー・仕事率・周波数の次元を返す |

接頭語は下表をデータ駆動テストにし、各記号に `m` を付けた単位が期待倍率になることを確認する。接頭語なしの `m` は倍率 `1`。

| 記号 | 10 の指数 | 記号 | 10 の指数 |
| --- | ---: | --- | ---: |
| `Q` | 30 | `q` | -30 |
| `R` | 27 | `r` | -27 |
| `Y` | 24 | `y` | -24 |
| `Z` | 21 | `z` | -21 |
| `E` | 18 | `a` | -18 |
| `P` | 15 | `f` | -15 |
| `T` | 12 | `p` | -12 |
| `G` | 9 | `n` | -9 |
| `M` | 6 | `µ` | -6 |
| `k` | 3 | `m` | -3 |
| `h` | 2 | `c` | -2 |
| `da` | 1 | `d` | -1 |

## 2. ライブラリの変換

| ID | 入力 | 期待結果 |
| --- | --- | --- |
| C01 | `1 km → m`, `1 m → km` | `1000 m`, `0.001 km` |
| C02 | `2.5 m → cm`, `1 kg → mg` | `250 cm`, `1000000 mg` |
| C03 | `1 MPa → kPa`, `1 mPa → Pa` | `1000 kPa`, `0.001 Pa` |
| C04 | `3.5 A → A`, `0 mm → m`, `-2 kN → N` | `3.5 A`, `0 m`, `-2000 N` |
| C05 | `1 Qm → m`, `1 qm → m` | `10^30 m`, `10^-30 m`。極小値をゼロ扱いしない |
| C06 | `1 m → s`, `0 Pa → N` | どちらも次元不一致。値がゼロでも次元を検証する |
| C07 | `1 foo → m`, `1 m → foo`, `1 foo → foo` | 未登録単位のエラー。同じ記号への変換でも単位を検証する |
| C08 | `NaN`, 正・負の無限大 | 非有限な入力として拒否する（公開 API で渡せる場合） |
| C09 | `2.3 mm → m → mm` | 元の `2.3 mm` に許容誤差内で戻る |

浮動小数点を採用する場合、近似値は許容誤差付きで比較する。`10^-30` のような期待値には、ゼロでも通ってしまう固定の絶対許容誤差を使わない。

## 3. 工学・CAE 向けの複合単位

記法は `*`（積）、`/`（商）、`^`（整数指数）、`(` `)`（括弧）を使う。括弧の中の因子には外側の `/` と指数が配られ、`1/(1/s)` は `s` になる。Unicode 上付き文字は対象外。

| ID | 入力 | 期待結果 |
| --- | --- | --- |
| D01 | `1 N → kg*m/s^2`, `1 Pa → N/m^2` | いずれも倍率 `1`。組立単位と展開形の次元が一致する |
| D02 | `1 J → N*m`, `1 W → J/s`, `1 Hz → s^-1` | いずれも倍率 `1` |
| D03 | `1 mm^2 → m^2`, `1 cm^3 → m^3` | `10^-6 m^2`, `10^-6 m^3`。接頭語の倍率にも指数を適用する |
| D04 | `1 m/ms → m/s`, `1 ms^-1 → s^-1` | `1000 m/s`, `1000 s^-1`。分母の倍率を逆数にする |
| D05 | `1 N/mm^2 → MPa`, `1 g/cm^3 → kg/m^3` | `1 MPa`, `1000 kg/m^3` |
| D06 | `1 mm/mm → 1` | `1`。単位が相殺されて無次元になる |
| D07 | `1 m^2 → m`, `1 N*m → Pa` | 次元不一致 |
| D08 | `m/`, `m**s`, `m^`, `m^1.5` | 不正な単位式として拒否する |
| D09 | `1 kg/(m*s^2) → Pa`, `1 N/(m^2) → Pa`, `1 (m/s)^2 → m^2/s^2` | いずれも倍率 `1`。括弧の中の因子に外側の `/` と指数が配られる |
| D10 | `1 (mm)^2 → m^2`, `1 (m/s)^-1 → s/m`, `1 1/(1/s) → s`, `1 (J/s) → W` | `10^-6 m^2`, `1 s/m`, `1 s`, `1 W` |
| D11 | `(m`, `m)`, `m/()`, `(m)^`, `(m)^1.5`, `)m(` | 括弧の対応が取れない、または指数が整数でないため拒否する |

## 4. 数値文字列の入力

CLI は通常の十進表記、科学表記（`e` / `E`）、3 桁区切りのカンマ付き表記を受け付ける。小数点は `.` とし、カンマは整数部の桁区切りに限る。桁区切りを検証してからカンマを除去し、入力全体を数値として解釈する。ライブラリの変換 API は数値を受け取り、文字列の解釈は変換処理と分けてテストする。

| ID | 入力 | 期待結果 |
| --- | --- | --- |
| V01 | `1000`, `1000.0`, `+1000`, `-1000` | 順に `1000`, `1000`, `1000`, `-1000` |
| V02 | `1.0E6`, `1e+6`, `1E-6`, `-2.5e-3` | 順に `1000000`, `1000000`, `0.000001`, `-0.0025` |
| V03 | `1,000`, `1,234,567`, `-1,234.56` | 順に `1000`, `1234567`, `-1234.56` |
| V04 | `1,00`, `12,34,567`, `1234,567`, `1,,000`, `1,000,` | 整数部の桁区切りが不正なため拒否する |
| V05 | `1.234,56`, `1,5` | カンマを小数点としては扱わず拒否する |
| V06 | `1E`, `1E+`, `1E2x`, `1_000`, 空文字 | 不正な数値文字列として拒否する |
| V07 | `NaN`, `Infinity`, `-Infinity` | 有限な十進数ではないため拒否する |
| V08 | `1,000E3` | 初回は桁区切りと科学表記の併用をサポートせず、拒否する（提案） |
| V09 | `0`, `+0`, `-0.0`, `0e-6` | すべて数値として受理し、CLI では `0` と表示する |
| V10 | `.5`, `-.5`, `1.`, `0008` | 順に `0.5`, `-0.5`, `1`, `8`。小数点の片側の省略を許可し、先頭のゼロがあっても十進数として扱う（提案） |
| V11 | `.`, `+.`, `+`, `--1`, `1.2.3` | 数字の欠落、符号の重複、小数点の重複として拒否する |
| V12 | ` 1`, `1 `, `1 000`, `1\t000` | 引数内の空白・タブは数値の一部として受け付けない（`\t` は実際のタブ文字） |
| V13 | `１２３`, `１，０００`, `−1`, `1 000` | 全角数字・全角カンマ・Unicode マイナス・細いノーブレークスペースによる表記は初回は拒否する（提案） |
| V14 | `0x10`, `0b10`, `1/3`, `2×10^3`, `50%` | 十進数リテラルではないため拒否する。式の評価や割合からの変換は行わない |

### 数値範囲・丸め（IEEE 754 binary64 を採用する場合の案）

| ID | 入力 | 期待結果 |
| --- | --- | --- |
| V15 | 数値入力 `1e308` と `1e309` | 前者は有限値として受理し、後者は範囲外エラー（無限大を返さない） |
| V16 | 数値入力 `1e-320`、`1e-400`、`0e-400` | 非ゼロの非正規化数は受理する。非ゼロの入力が丸めでゼロになる場合は範囲外エラーとし、真のゼロは受理する |
| V17 | `1e308 km → m`、`1e-320 Qm → qm` | 前者は変換結果が範囲外でエラー。後者は表現可能な非ゼロの結果（約 `10^-260 qm`）を返す |
| V18 | `1e-320 qm → Qm` | 非ゼロの変換結果が丸めでゼロになるため範囲外エラー |
| V19 | `1e300 Qm → Rm`、`1e-300 qm → rm` | 順に `10^303 Rm` と `10^-303 rm` を許容誤差内で返す。最終結果が表現可能なら、SI 基準単位を経由した中間値の桁あふれやゼロへの丸めで失敗しない |
| V20 | `0.3 m → mm`、`9007199254740993 m → m` | 前者は `300 mm` を許容誤差内で返す。後者は binary64 で整数精度を保証できない境界例。受理して丸めるか、精度不足をエラーにするかは数値型の決定時に確定する |

## 5. CLI

暫定構文は `unit <値> <変換元> <変換先>`。出力には既定で桁区切りを付けず、入力の表記も引き継がない。表示桁数や指数表記への切替条件を固定する前は、数値と単位を分けて検証する。

| ID | コマンド | 期待結果 |
| --- | --- | --- |
| L01 | `unit 1 km m` | 終了コード `0`、標準出力に `1000 m`、標準エラー出力は空 |
| L02 | `unit -2.5e-3 m mm` | 終了コード `0`、標準出力は `-2.5 mm`。負の値をオプションと誤認しない |
| L03 | `unit 1 'N/mm^2' MPa` | 終了コード `0`、標準出力に `1 MPa`（複合単位対応後） |
| L04 | `unit nope m cm`, `unit 1abc m cm`, `unit NaN m cm` | 非ゼロ終了。標準エラー出力に数値エラー。標準出力に変換結果を出さない |
| L05 | `unit 1 foo m`, `unit 1 m s` | 非ゼロ終了。標準エラー出力で未登録単位と次元不一致をそれぞれ説明する |
| L06 | `unit 1 m`, `unit 1 m cm extra` | 非ゼロ終了。標準エラー出力に引数エラーと使い方を表示する |
| L07 | `unit --help` | 終了コード `0`、標準出力に使い方と変換例を表示する |
| L08 | `unit 1.0E6 mm m`, `unit '1,000' km m` | 終了コード `0`、順に `1000 m`, `1000000 m` を表す値を出力する |
| L09 | `unit '1,00' mm m`, `unit 1E+ mm m` | 非ゼロ終了。標準エラー出力に数値エラー。標準出力に変換結果を出さない |

## 6. SI 基本単位・SI 組立単位への変換

変換先を指定せずに、SI 基本単位（`kg`, `m`, `s`, `A`, `K`, `mol`, `cd`）だけで表した形、または対応する SI 組立単位（`N`, `Pa`, `J`, `W`, `Hz`）で表した形へ変換する。基本単位の表記順は `kg`, `m`, `s`, `A`, `K`, `mol`, `cd` とし、分母が複数なら括弧でくくる。

| ID | 入力 | 期待結果 |
| --- | --- | --- |
| S01 | `SIBaseUnit(N)` | `kg*m/s^2` |
| S02 | `SIBaseUnit(Pa)` | `kg/(m*s^2)` |
| S03 | `SIBaseUnit(J)`, `SIBaseUnit(W)`, `SIBaseUnit(Hz)` | `kg*m^2/s^2`, `kg*m^2/s^3`, `1/s` |
| S04 | `SIBaseUnit(g/cm^3)`, `7.85 g/cm^3` の変換 | `kg/m^3`、`7850` |
| S05 | `SIBaseUnit(km)`, `SIBaseUnit(t)` | `m`, `kg` |
| S06 | `SIBaseUnit(1/K)` | `1/K` |
| S07 | `SIBaseUnit(ppm)` | `1` |
| S08 | `SIBaseUnit(°C)`, `SIBaseUnit(Δ°C)` | `K`, `ΔK` |
| S09 | `SIDerivedUnit(N*m)`, `SIDerivedUnit(kg*m/s^2)`, `SIDerivedUnit(1/s)` | `J`, `N`, `Hz` |
| S10 | `SIDerivedUnit(MPa)`, `SIBaseUnit(MPa)` | `Pa`, `kg/(m*s^2)` |
| S11 | `SIDerivedUnit(g/cm^3)` | `kg/m^3`（対応する組立単位がないので基本単位へ） |
| S12 | `1 N/mm^2` を組立単位へ、`210 GPa` を組立単位へ | 順に `1e6 Pa`、`2.1e11 Pa` |
| S13 | `SIBaseUnit` / `SIDerivedUnit` に未初期化の `Unit{}` | エラー（`Parse` を通していない単位） |

| ID | コマンド | 期待結果 |
| --- | --- | --- |
| L10 | `unit --si 210 GPa` | `2.1e+11 Pa` |
| L11 | `unit --si-base 1 N` | `1 kg*m/s^2` |
| L12 | `unit --si-base 7.85 g/cm^3` | `7850 kg/m^3` |
| L13 | `unit --si 0 °C` | `273.15 K` |
| L14 | `unit --si 500 ppm` | `0.0005 1` |
| L15 | `unit --si 1 m cm`, `unit --si-base 1 m cm` | 非ゼロ終了。`--si` / `--si-base` は 2 引数（値と単位）または連結表記 1 引数だけを受け付ける |
| L16 | `unit --foo 1 m` | 非ゼロ終了。未知のフラグとして標準エラー出力に表示する |

## 7. 物理量の対応

次元から物理量（量の種類）と、その一貫した SI 単位を引けるようにする。`SIDerivedUnit` はこの表を使って単位式を選ぶ。同じ次元を複数の量が共有する場合（圧力と応力、周波数と放射能、エネルギーとトルクなど）は代表 1 件だけを登録し、代表でない名前は API では返さない。

| ID | 入力 | 期待結果 |
| --- | --- | --- |
| Q01 | `QuantityOf(L)`, `QuantityOf(M)`, `QuantityOf(Θ)` | 順に `length (m)`, `mass (kg)`, `thermodynamic temperature (K)` |
| Q02 | `QuantityOf(力)`, `QuantityOf(圧力)`, `QuantityOf(エネルギー)`, `QuantityOf(仕事率)`, `QuantityOf(周波数)` | `force (N)`, `pressure (Pa)`, `energy (J)`, `power (W)`, `frequency (Hz)` |
| Q03 | `QuantityOf(L^2)`, `QuantityOf(L^3)`, `QuantityOf(L^4)` | `area (m^2)`, `volume (m^3)`, `second moment of area (m^4)` |
| Q04 | `QuantityOf(L/T)`, `QuantityOf(L/T^2)`, `QuantityOf(L^2/T)` | `velocity (m/s)`, `acceleration (m/s^2)`, `kinematic viscosity (m^2/s)` |
| Q05 | `QuantityOf(M/L^3)`, `QuantityOf(M/(L*T))`, `QuantityOf(M/T^2)` | `density (kg/m^3)`, `dynamic viscosity (Pa*s)`, `surface tension (N/m)` |
| Q06 | `QuantityOf(1/Θ)`, `QuantityOf(M*L/(T^3*Θ))`, `QuantityOf(L^2/(T^2*Θ))`, `QuantityOf(M/(T^3*Θ))` | `thermal expansion coefficient (1/K)`, `thermal conductivity (W/(m*K))`, `specific heat capacity (J/(kg*K))`, `heat transfer coefficient (W/(m^2*K))` |
| Q07 | `QuantityOf(L^5)` | 見つからない（`false`） |
| Q08 | `Quantities()` | 表のコピーを返す。呼び出し側で要素を書き換えても表は変わらない |
| Q09 | `SIDerivedUnit(Pa*s)`, `SIDerivedUnit(W/(m*K))`, `SIDerivedUnit(J/(kg*K))`, `SIDerivedUnit(N/m)`, `SIDerivedUnit(1/K)` | 順に `Pa*s`, `W/(m*K)`, `J/(kg*K)`, `N/m`, `1/K` |
| Q10 | `SIDerivedUnit(M^2)` など表にない次元 | 基本単位の式（`m^2`） |
| Q11 | `QuantityOf(温度)` と `SIDerivedUnit(Δ°C)` | 量は `thermodynamic temperature`、SI 表現は温度差なので `ΔK` |
| Q12 | `QuantityOf(無次元)` | `dimensionless (1)` |

| ID | コマンド | 期待結果 |
| --- | --- | --- |
| L17 | `unit --quantity GPa` | `pressure (Pa)` |
| L18 | `unit --quantity 'Pa*s'` | `dynamic viscosity (Pa*s)` |
| L19 | `unit --quantity 'm/s'` | `velocity (m/s)` |
| L20 | `unit --quantity 'm^5'` | 非ゼロ終了。未知の物理量として標準エラー出力に表示する |
| L21 | `unit --quantity m cm` | 非ゼロ終了。`--quantity` は単位 1 つだけを取るため引数エラー |
| L22 | `unit --si 1 'N*s/m^2'` | `1 Pa*s`（動粘度ではなく動力粘度の次元に一致する） |
| L23 | `unit --si-base 1 'Pa*s'` | `1 kg/(m*s)` |
| L24 | `unit --si 1 'W/(m*K)'` | `1 W/(m*K)` |

## 8. 定数の対応

単位変換で使う定義値と、CAE で参照する物理定数を表にする。値は定義値そのもの（十進の文字列）で保持し、`big.Rat` を経由して変換するため、`g0` を `mm/s^2` に直しても 9806.65 のように誤差なく表示できる。

| ID | 入力 | 期待結果 |
| --- | --- | --- |
| K01 | `LookupConstant("c")` | `speed of light`、`299792458 m/s`。`km/s` へ変換すると `299792.458` |
| K02 | `LookupConstant("g0")` | `standard gravity`、`9.80665 m/s^2`。`mm/s^2` へ変換すると `9806.65` |
| K03 | `LookupConstant("atm")` | `standard atmosphere`、`101325 Pa`。`kPa` へ変換すると `101.325` |
| K04 | `LookupConstant("h")` | `Planck constant`、`6.62607015e-34 J*s` |
| K05 | `LookupConstant("k")` | `Boltzmann constant`、`1.380649e-23 J/K` |
| K06 | `LookupConstant("NA")` | `Avogadro constant`、`6.02214076e23 1/mol` |
| K07 | `LookupConstant("e")` | `elementary charge`、`1.602176634e-19 A*s`（`C` は登録していないため等価な `A*s` で表す） |
| K08 | `LookupConstant("R")` | `molar gas constant`、`8.31446261815324 J/(mol*K)` |
| K09 | `LookupConstant("sigma")` | `Stefan-Boltzmann constant`、`5.670374419e-8 W/(m^2*K^4)` |
| K10 | `LookupConstant("nope")`, `LookupConstant("")` | 見つからない（`false`）。キーは大文字・小文字を区別する |
| K11 | `Constants()` | 表のコピーを返す。呼び出し側で要素を書き換えても表は変わらない |
| K12 | `g0` を `Pa` へ変換 | 次元不一致で拒否する |

| ID | コマンド | 期待結果 |
| --- | --- | --- |
| L25 | `unit --constant g0` | `9.80665 m/s^2` |
| L26 | `unit --constant g0 'mm/s^2'` | `9806.65 mm/s^2` |
| L27 | `unit --constants` | 終了コード `0`、標準出力に `g0` と `standard gravity` を含む |
| L28 | `unit --constant nope`, `unit --constant g0 Pa` | 非ゼロ終了（未知の定数、次元不一致） |
| L29 | `unit --constants g0` | 非ゼロ終了。`--constants` は引数を取らない |

## 9. 値と単位を連結した表記

`1,000K` や `1.32MPa` のように値と単位を連結した文字列から、値と単位を取り出す。数値の直後が単位の始まりなら数値、直後が演算子か終端なら無次元単位 `1` として読む。`1/K` は単位式、`1K` は 1 ケルビンになる。

| ID | 入力 | 期待結果 |
| --- | --- | --- |
| P01 | `ParseQuantity("1,000K")` | 値 `1000`、単位 `K` |
| P02 | `ParseQuantity("1.32MPa")` | 値 `1.32`、単位 `MPa` |
| P03 | `ParseQuantity("210GPa")` | 値 `210`、単位 `GPa` |
| P04 | `ParseQuantity("-2.5e-3mm")` | 値 `-0.0025`、単位 `mm` |
| P05 | `ParseQuantity("1e3Pa")` | 値 `1000`、単位 `Pa` |
| P06 | `ParseQuantity("2.5mm^2")` | 値 `2.5`、単位 `mm^2` |
| P07 | `ParseQuantity("1 N/mm^2")`, `ParseQuantity("1.32 MPa")` | 値と単位の間の空白を許す（`1`, `N/mm^2` / `1.32`, `MPa`） |
| P08 | `ParseQuantity("7,850kg/m^3")` | 値 `7850`、単位 `kg/m^3` |
| P09 | `ParseQuantity("9.80665m/s^2")` | 値 `9.80665`、単位 `m/s^2` |
| P10 | `ParseQuantity("1/K")`, `ParseQuantity("1")` | 値 `1`、単位 `1/K` / 値 `1`、単位 `1`。数値ではなく無次元単位として読む |
| P11 | `ParseQuantity("1000")` | 値 `1000`、単位 `1`（単位なし） |
| P12 | `ParseQuantity("20°C")` を `K` へ | 値 `20`、単位 `°C`。`K` へ変換すると `293.15` |
| P13 | `ParseQuantityRat("-2.5e-3mm")` | 正確な有理数 `-1/400` |
| P14 | `ParseQuantity("1,00K")`, `ParseQuantity("1eK")`, `ParseQuantity("K1")`, `ParseQuantity("1 000K")`, `ParseQuantity("")` | 不正な数値は `ErrInvalidNumber`、未登録の単位は `ErrUnknownUnit`、空白区切りの数値や空入力は `ErrSyntax` |

| ID | コマンド | 期待結果 |
| --- | --- | --- |
| L30 | `unit '1.32MPa'` | `1.32 MPa` |
| L31 | `unit '1,000K'` | `1000 K` |
| L32 | `unit --si '1.32MPa'` | `1.32e+6 Pa` |
| L33 | `unit --si-base '1,000K'` | `1000 K` |
| L34 | `unit --quantity '210GPa'` | `pressure (Pa)`（値付きでも単位部分で判定する） |
| L35 | `unit '1,00K'`, `unit 'K1'` | 非ゼロ終了（数値エラー、未登録単位） |

## 10. 物性値の正規化（`normalize`）

資料から抽出した「物性名・値・単位」を、物性ごとの期待次元で検証して保存単位へ変換する。物性名の判定は AI や取り込み側が行い、CLI は次元の検証と変換だけを担う。数値は十進文字列で返し、JSON を読む側で意図せず丸められないようにする。

| ID | 入力 | 期待結果 |
| --- | --- | --- |
| N01 | `ParseMeasurement("210GPa")` | 値 `210`、単位 `GPa`、qualifier `exact` |
| N02 | `ParseMeasurement("≥ 250 MPa")`, `ParseMeasurement(">=250MPa")` | qualifier `gte`、値 `250`、単位 `MPa` |
| N03 | `ParseMeasurement("<= 5 mm")`, `ParseMeasurement("> 0.2")` | 順に qualifier `lte`（`mm`）、`gt`（無次元） |
| N04 | `ParseMeasurement("190–210 GPa")`, `ParseMeasurement("190-210GPa")`, `ParseMeasurement("190 - 210 GPa")` | qualifier `range`、下限 `190`、上限 `210`、単位 `GPa` |
| N05 | `ParseMeasurement("-40 °C")`, `ParseMeasurement("1e-3m")` | 範囲ではなく単一値（負数・指数の `-` を範囲と誤認しない） |
| N06 | `ParseMeasurement("−40 °C")` | Unicode マイナス `−` を `-` として読む |
| N07 | `ParseMeasurement("kg·m⁻³")` | 値 `1`、単位 `kg/m^3`（Unicode の中黒と上付き指数） |
| N08 | `ParseMeasurement("N/mm²")` | 値 `1`、単位 `N/mm^2` |
| N09 | `ParseMeasurement("≥")`, `ParseMeasurement("190-")`, `ParseMeasurement("")` | 不正な測定値として拒否する |
| N10 | `Normalize("210 GPa", youngs_modulus)` | `210000000000 Pa` |
| N11 | `Normalize("250 MPa", yield_strength)`, `Normalize("0.3", poisson_ratio)` | `250000000 Pa`、`0.3 1` |
| N12 | `Normalize("7.85 g/cm³", density)` | `7850 kg/m^3` |
| N13 | `Normalize("210 GPa", density)` | 次元不一致で拒否する（単位から物性名は決めない） |
| N14 | `Normalize("0.3 MPa", poisson_ratio)` | 次元不一致で拒否する |
| N15 | `Normalize("190-210 GPa", youngs_modulus)` | 範囲として下限 `190000000000`、上限 `210000000000` を返す（平均にしない） |
| N16 | `Normalize("≥ 250 MPa", proof_stress_0_2)` | qualifier `gte` を保持する |
| N17 | `NormalizeTo("7.85 g/cm³", density, "t/mm^3")` | `0.00000000785 t/mm^3`（CAE 系への出力） |
| N18 | `NormalizeTo("210 GPa", youngs_modulus, "N/mm^2")` | `210000 N/mm^2` |
| N19 | `Normalize("1420 °C", melting_point)` | `1693.15 K`（絶対温度のオフセット） |
| N20 | `Normalize("12e-6 1/K", thermal_expansion)` | `0.000012 1/K` |
| N21 | `LookupProperty("youngs_modulus")` | 次元 `L^-1*M*T^-2`、保存単位 `Pa` |
| N22 | `Properties()` | 表のコピーを返す。すべての保存単位が解釈でき、次元が一致する |
| N23 | `Normalize` に `--from-unit` 相当（単位なしの値 + 列見出しの単位） | 単位を補って変換する。本文にも単位がある場合は衝突として拒否する |

| ID | コマンド | 期待結果 |
| --- | --- | --- |
| L40 | `unit normalize '210GPa' --property youngs_modulus` | `youngs_modulus = 210000000000 Pa` |
| L41 | `unit normalize '≥ 250 MPa' --property proof_stress_0_2 --json` | JSON に `"qualifier":"gte"`, `"values":["250000000"]`, `"unit":"Pa"` |
| L42 | `unit normalize '210 GPa' --property density` | 非ゼロ終了。`dimension_mismatch` を返す |
| L43 | `unit normalize '7.85' --property density --from-unit 'g/cm^3'` | `density = 7850 kg/m^3` |
| L44 | `unit normalize '210 GPa' --property density --from-unit MPa` | 非ゼロ終了。単位の衝突として拒否する |
| L45 | `unit normalize '190-210 GPa' --property youngs_modulus --json` | `"qualifier":"range"`, `"values":["190000000000","210000000000"]` |
| L46 | `unit normalize '7.85 g/cm³' --property density --to-unit 't/mm^3'` | `density = 0.00000000785 t/mm^3` |
| L47 | `unit properties`, `unit properties --json` | 物性キー・名前・次元・保存単位の一覧 |
| L48 | `unit normalize '210GPa'` | 非ゼロ終了（`--property` がない） |
| L49 | `unit normalize --batch` に JSONL 2 行（正常・異常） | 2 行の JSON を出力し、異常行は `"error":{"code":...}`。終了コードは `1` |

## 追加仕様を決めてからテストする項目

- 温度の追加仕様：華氏とその温度差、温度差記号の別表記、絶対零度未満を入力時に拒否するか。
- SI 以外の単位：`1 h → 3600 s`、`1 L → 10^-3 m^3`、`1 in → 0.0254 m` など、対応リストを決める。
- 単位の入力表記：`um` を `µm` の別名にするか、複数の `/`・Unicode 上付き文字を許すか。空白は値と単位の間、演算子の前後、`^` の後に限り許す。
- 数値型と出力：binary64 と十進数型のどちらを採用するか、正確に表現できない大きな整数の扱い、CLI の表示桁数・丸め・指数表記への切替条件。

**TDD の着手順:** `M01` の `210 GPa → 210000 N/mm^2` を最初にライブラリから CLI まで通す。次に `M05–M07` と `M10` で密度・質量・指数・単位系の整合性を確認し、`M08–M09` と数値入力の正常系・異常系を揃える。次に、倍率変換だけでは扱えない温度と温度差の区別、割合と線膨張係数を `M12–M19` で追加する。MVP の受け入れケースを満たした後、SI 基本単位や接頭語の全表へ広げる。

## 実装状況

定義済みのケースはすべてテストとして実装済み（`go test ./...` が対象）。ID とテストファイルの対応は次のとおり。

| 範囲 | ファイル |
| --- | --- |
| U01–U08, 接頭語全表 | `test/unit_test.go` |
| C01–C09, D01–D11 | `test/convert_test.go` |
| V01–V20 | `test/value_test.go`（V20 は binary64 に丸める挙動を採用） |
| M01–M10, M12–M18 | `test/mvp_test.go` |
| S01–S13 | `test/si_test.go` |
| Q01–Q12 | `test/quantity_test.go` |
| K01–K12 | `test/constant_test.go` |
| L01–L09, L10–L29, M11, M19 | `internal/cli/cli_test.go`（CLI の出力は `<値> <単位>` 形式） |
| CLI バイナリの起動 | `test/cli_smoke_test.go` |
| 字句解析・構文解析の内部 | `internal/lexer/lexer_test.go`、`internal/parser/parser_test.go`（トークン列・構文木・エラー位置） |
| 次元・レジストリの内部 | `internal/dim/dim_test.go`、`internal/registry/registry_test.go` |
| 物理量・定数 | `quantity_test.go`、`constant_test.go` |
| 測定値・正規化（N01–N23） | `test/measure_test.go`、`test/normalize_test.go` |
| 物性の定義・エラーコード | `test/normalize_test.go` |
| `normalize` / `properties` / `--json` / `--batch`（L40–L49） | `internal/cli/cli_test.go` |

実装で確定した挙動:

- 変換は `math/big.Rat` で行い、最後に float64 へ丸める。CLI は入力を十進の有理数のまま渡すため、`-40 °C → 233.15 K`、`500 ppm → 0.05 %` と表示する。
- V20 の `9007199254740993 m` は受理して binary64 の最近値に丸める（精度不足のエラーにはしない）。
- 単位式は `internal/lexer`（字句解析）→ `internal/parser`（再帰下降で構文木）→ `unit.go`（次元と倍率の評価）の 3 段で処理する。記号の解決は `internal/registry` が担当する。構文エラーは `ErrSyntax` で、`errors.Is(err, ErrUnknownUnit)` でも真になる。
- 非ゼロの結果がゼロに丸められる変換、および最終結果が無限大になる変換は `ErrOutOfRange`。
