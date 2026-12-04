package unit

// Constant は定義値を持つ物理定数。Value は SI 単位での十進表記。
//
// 値を文字列で持つのは、g0 を mm/s^2 へ直したときに 9806.65 のような
// 見た目の値を保つため。変換は big.Rat を経由する。
type Constant struct {
	Key   string // 短い名前（"g0"）
	Name  string // 英語名（"standard gravity"）
	Value string // SI 単位での値（十進文字列）
	Unit  string // SI 単位の式
}

var constants = []Constant{
	{"c", "speed of light", "299792458", "m/s"},
	{"g0", "standard gravity", "9.80665", "m/s^2"},
	{"atm", "standard atmosphere", "101325", "Pa"},
	{"h", "Planck constant", "6.62607015e-34", "J*s"},
	{"k", "Boltzmann constant", "1.380649e-23", "J/K"},
	{"NA", "Avogadro constant", "6.02214076e23", "1/mol"},
	{"e", "elementary charge", "1.602176634e-19", "A*s"},
	{"R", "molar gas constant", "8.31446261815324", "J/(mol*K)"},
	{"sigma", "Stefan-Boltzmann constant", "5.670374419e-8", "W/(m^2*K^4)"},
}

// Constants は定数の対応表のコピーを返す。
func Constants() []Constant {
	out := make([]Constant, len(constants))
	copy(out, constants)
	return out
}

// LookupConstant はキーまたは英語名で定数を引く。大文字・小文字は区別する。
func LookupConstant(key string) (Constant, bool) {
	for _, c := range constants {
		if c.Key == key {
			return c, true
		}
	}
	for _, c := range constants {
		if c.Name == key {
			return c, true
		}
	}
	return Constant{}, false
}

// Float は SI 単位での値を float64 で返す。
func (c Constant) Float() (float64, error) {
	v, err := ParseValueRat(c.Value)
	if err != nil {
		return 0, err
	}
	f, _ := v.Float64()
	return f, nil
}

// Convert は定数を to 単位で表した値を返す。
func (c Constant) Convert(to string) (float64, error) {
	v, err := ParseValueRat(c.Value)
	if err != nil {
		return 0, err
	}
	return ConvertRat(v, c.Unit, to)
}

// String は "値 単位" を返す。
func (c Constant) String() string { return c.Value + " " + c.Unit }
