// Package cli は unit コマンドの引数処理と出力を担う。
package cli

import (
	"fmt"
	"io"
	"math/big"
	"strings"

	"github.com/mame7743/unit"
)

const usage = `usage: unit <value> <from> <to>
       unit <value+unit>
       unit --si <value> <from>
       unit --si <value+unit>
       unit --si-base <value> <from>
       unit --quantity <unit>
       unit --constant <key> [<to>]
       unit --constants
       unit normalize <value+unit> --property <key> [--json]
       unit normalize --batch [--json]
       unit properties [--json]

Convert a value between compatible units.

  --si        convert to the matching SI derived unit (N, Pa, J, W, Hz, Pa*s, ...)
  --si-base   convert to SI base units (kg, m, s, A, K, mol, cd)
  --quantity  print the physical quantity of a unit
  --constant  print a physical constant, optionally converted
  --constants list the known constants

normalize options:
  --property <key>  property key that defines the expected dimension
  --from-unit <u>   unit for values taken from a table header
  --to-unit <u>     output unit (for example N/mm^2 or t/mm^3)
  --json            print JSON instead of text
  --batch           read JSON lines from stdin

Examples:
  unit 1 km m            -> 1000 m
  unit 1.32MPa           -> 1.32 MPa
  unit '1,000K'          -> 1000 K
  unit 210 GPa N/mm^2    -> 210000 N/mm^2
  unit '7,850' kg/m^3 t/mm^3
  unit 20 °C K           -> 293.15 K
  unit 500 ppm %
  unit --si 210 GPa      -> 2.1e+11 Pa
  unit --si-base 1 N     -> 1 kg*m/s^2
  unit --quantity GPa    -> pressure (Pa)
  unit --constant g0     -> 9.80665 m/s^2
  unit --constant g0 'mm/s^2'
  unit normalize '210GPa' --property youngs_modulus
  unit normalize '>= 250 MPa' --property yield_strength --json
  unit properties --json

Values may be written as 1000, 1.0E6, or 1,000.
`

const (
	modeDirect = iota
	modeSI
	modeSIBase
	modeQuantity
	modeConstant
	modeConstants
)

// Run は CLI を 1 回実行し、終了コードを返す。
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if len(args) > 0 {
		switch args[0] {
		case "normalize":
			return runNormalize(args[1:], stdin, stdout, stderr)
		case "properties":
			return runProperties(args[1:], stdout, stderr)
		}
	}

	mode := modeDirect
	for len(args) > 0 && strings.HasPrefix(args[0], "--") {
		switch args[0] {
		case "--si":
			mode = modeSI
		case "--si-base":
			mode = modeSIBase
		case "--quantity":
			mode = modeQuantity
		case "--constant":
			mode = modeConstant
		case "--constants":
			mode = modeConstants
		case "--help":
			fmt.Fprint(stdout, usage)
			return 0
		default:
			fmt.Fprintf(stderr, "unit: unknown flag %q\n\n%s", args[0], usage)
			return 2
		}
		args = args[1:]
	}

	switch mode {
	case modeDirect:
		return convertDirect(args, stdout, stderr)
	case modeSI, modeSIBase:
		return convertSI(args, mode, stdout, stderr)
	case modeQuantity:
		return printQuantity(args, stdout, stderr)
	case modeConstant:
		return printConstant(args, stdout, stderr)
	default:
		return listConstants(args, stdout, stderr)
	}
}

func convertDirect(args []string, stdout, stderr io.Writer) int {
	// 引数が 1 つの場合は "1.32MPa" のように値と単位が連結されている。
	if len(args) == 1 {
		value, u, err := unit.ParseQuantityRat(args[0])
		if err != nil {
			return fail(stderr, err)
		}
		f, _ := value.Float64()
		fmt.Fprintf(stdout, "%s %s\n", unit.FormatValue(f), u.Symbol)
		return 0
	}
	if len(args) != 3 {
		return usageError(stderr)
	}
	value, code := parseValue(args[0], stderr)
	if code != 0 {
		return code
	}
	result, err := unit.ConvertRat(value, args[1], args[2])
	if err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "%s %s\n", unit.FormatValue(result), args[2])
	return 0
}

func convertSI(args []string, mode int, stdout, stderr io.Writer) int {
	var (
		value *big.Rat
		from  unit.Unit
		err   error
	)
	switch len(args) {
	case 2:
		var code int
		value, code = parseValue(args[0], stderr)
		if code != 0 {
			return code
		}
		from, err = unit.Parse(args[1])
	case 1:
		// "1.32MPa" のように値と単位が連結されている。
		value, from, err = unit.ParseQuantityRat(args[0])
	default:
		return usageError(stderr)
	}
	if err != nil {
		return fail(stderr, err)
	}
	var target unit.Unit
	if mode == modeSIBase {
		target, err = unit.SIBaseUnit(from)
	} else {
		target, err = unit.SIDerivedUnit(from)
	}
	if err != nil {
		return fail(stderr, err)
	}
	result, err := unit.ConvertRat(value, from.Symbol, target.Symbol)
	if err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "%s %s\n", unit.FormatValue(result), target.Symbol)
	return 0
}

func printQuantity(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		return usageError(stderr)
	}
	// "210GPa" のように値が付いていても単位部分だけで判定する。
	_, u, err := unit.ParseQuantityRat(args[0])
	if err != nil {
		return fail(stderr, err)
	}
	q, ok := unit.QuantityOf(u.Dim)
	if !ok {
		return fail(stderr, fmt.Errorf("%w: %q", unit.ErrUnknownQuantity, args[0]))
	}
	fmt.Fprintf(stdout, "%s (%s)\n", q.Name, q.SI)
	return 0
}

func printConstant(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 && len(args) != 2 {
		return usageError(stderr)
	}
	c, ok := unit.LookupConstant(args[0])
	if !ok {
		return fail(stderr, fmt.Errorf("%w: %q", unit.ErrUnknownConstant, args[0]))
	}
	if len(args) == 1 {
		fmt.Fprintln(stdout, c)
		return 0
	}
	value, err := c.Convert(args[1])
	if err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "%s %s\n", unit.FormatValue(value), args[1])
	return 0
}

func listConstants(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		return usageError(stderr)
	}
	for _, c := range unit.Constants() {
		fmt.Fprintf(stdout, "%-8s %-30s %s %s\n", c.Key, c.Name, c.Value, c.Unit)
	}
	return 0
}

func parseValue(s string, stderr io.Writer) (*big.Rat, int) {
	value, err := unit.ParseValueRat(s)
	if err != nil {
		return nil, fail(stderr, err)
	}
	return value, 0
}

func usageError(stderr io.Writer) int {
	fmt.Fprint(stderr, usage)
	return 2
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "unit: %v\n", err)
	return 1
}
