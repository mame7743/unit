package unit

import "errors"

// 変換時の失敗理由。呼び出し側は errors.Is で判定できる。
var (
	// ErrUnknownUnit は未登録の単位記号に対して返る。
	ErrUnknownUnit = errors.New("unknown unit")
	// ErrSyntax は単位式の構文が不正な場合に返る。後方互換のため
	// errors.Is(err, ErrUnknownUnit) でも真になる。
	ErrSyntax = &syntaxError{}
	// ErrDimensionMismatch は次元の異なる単位への変換に対して返る。
	ErrDimensionMismatch = errors.New("dimension mismatch")
	// ErrOffsetUnit はオフセットを持つ単位を複合単位に使った場合に返る。
	ErrOffsetUnit = errors.New("offset unit cannot be used in a compound expression")
	// ErrTemperatureMode は温度と温度差を取り違えた変換に対して返る。
	ErrTemperatureMode = errors.New("temperature and temperature difference are not interchangeable")
	// ErrInvalidNumber は数値文字列や非有限値を解釈できない場合に返る。
	ErrInvalidNumber = errors.New("invalid number")
	// ErrOutOfRange は結果や入力が float64 の範囲を超える場合に返る。
	ErrOutOfRange = errors.New("out of range")
	// ErrUnknownQuantity は次元に対応する物理量がない場合に返る。
	ErrUnknownQuantity = errors.New("unknown physical quantity")
	// ErrUnknownConstant は定数の表にない名前を指定した場合に返る。
	ErrUnknownConstant = errors.New("unknown constant")
	// ErrUnknownProperty は物性の表にないキーを指定した場合に返る。
	ErrUnknownProperty = errors.New("unknown property")
	// ErrConflictingUnit は測定値の単位と指定した単位が衝突する場合に返る。
	ErrConflictingUnit = errors.New("conflicting units")
)

// syntaxError は構文エラーを表す。メッセージは "invalid unit expression"。
type syntaxError struct{}

func (*syntaxError) Error() string { return "invalid unit expression" }

// Is は ErrUnknownUnit との互換性を保つ。
func (*syntaxError) Is(target error) bool { return target == ErrUnknownUnit }
