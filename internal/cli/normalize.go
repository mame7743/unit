package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/mame7743/unit"
)

// normalizeOptions は normalize サブコマンドのフラグ。
type normalizeOptions struct {
	property string
	fromUnit string
	toUnit   string
	json     bool
	batch    bool
}

// resultLine は JSON 出力（単体・バッチ共通）の 1 レコード。
type resultLine struct {
	ID        string    `json:"id,omitempty"`
	Property  string    `json:"property,omitempty"`
	Name      string    `json:"name,omitempty"`
	Qualifier string    `json:"qualifier,omitempty"`
	Values    []string  `json:"values,omitempty"`
	Unit      string    `json:"unit,omitempty"`
	Raw       string    `json:"raw,omitempty"`
	Error     *apiError `json:"error,omitempty"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// batchRecord は --batch で読み込む JSON 行。
type batchRecord struct {
	ID       string `json:"id"`
	Value    string `json:"value"`
	Property string `json:"property"`
	FromUnit string `json:"from_unit"`
	ToUnit   string `json:"to_unit"`
}

func runNormalize(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var (
		opts       normalizeOptions
		positional []string
	)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			opts.json = true
		case arg == "--batch":
			opts.batch = true
		case arg == "--help" || arg == "-h":
			fmt.Fprint(stdout, usage)
			return 0
		case arg == "--property" || arg == "--from-unit" || arg == "--to-unit":
			if i+1 >= len(args) {
				return usageError(stderr)
			}
			i++
			setOption(&opts, arg, args[i])
		case strings.HasPrefix(arg, "--property="):
			opts.property = strings.TrimPrefix(arg, "--property=")
		case strings.HasPrefix(arg, "--from-unit="):
			opts.fromUnit = strings.TrimPrefix(arg, "--from-unit=")
		case strings.HasPrefix(arg, "--to-unit="):
			opts.toUnit = strings.TrimPrefix(arg, "--to-unit=")
		case strings.HasPrefix(arg, "--"):
			fmt.Fprintf(stderr, "unit: unknown flag %q\n\n%s", arg, usage)
			return 2
		default:
			positional = append(positional, arg)
		}
	}

	if opts.batch {
		if len(positional) != 0 {
			return usageError(stderr)
		}
		return normalizeBatch(stdin, stdout, stderr, opts)
	}
	if len(positional) != 1 || opts.property == "" {
		return usageError(stderr)
	}
	n, err := normalizeOne(positional[0], opts)
	if err != nil {
		if opts.json {
			return writeJSON(stdout, stderr, resultLine{Error: toAPIError(err)})
		}
		return fail(stderr, err)
	}
	if opts.json {
		return writeJSON(stdout, stderr, toResultLine("", n))
	}
	fmt.Fprintln(stdout, formatNormalized(n))
	return 0
}

func setOption(opts *normalizeOptions, flag, value string) {
	switch flag {
	case "--property":
		opts.property = value
	case "--from-unit":
		opts.fromUnit = value
	case "--to-unit":
		opts.toUnit = value
	}
}

func normalizeOne(text string, opts normalizeOptions) (unit.Normalized, error) {
	m, err := unit.ParseMeasurement(text)
	if err != nil {
		return unit.Normalized{}, err
	}
	if opts.fromUnit != "" {
		m, err = unit.WithUnit(m, opts.fromUnit)
		if err != nil {
			return unit.Normalized{}, err
		}
	}
	p, ok := unit.LookupProperty(opts.property)
	if !ok {
		return unit.Normalized{}, fmt.Errorf("%w: %q", unit.ErrUnknownProperty, opts.property)
	}
	if opts.toUnit == "" {
		return unit.Normalize(m, p)
	}
	return unit.NormalizeTo(m, p, opts.toUnit)
}

// formatNormalized は "youngs_modulus = 210000000000 Pa" 形式にする。
func formatNormalized(n unit.Normalized) string {
	if n.Qualifier == unit.QualifierRange && len(n.Values) == 2 {
		return fmt.Sprintf("%s %s..%s %s", n.Property.Key, n.Values[0], n.Values[1], n.Unit)
	}
	symbol := map[string]string{
		unit.QualifierExact:  "=",
		unit.QualifierGT:     ">",
		unit.QualifierGTE:    ">=",
		unit.QualifierLT:     "<",
		unit.QualifierLTE:    "<=",
		unit.QualifierApprox: "~",
	}[n.Qualifier]
	if symbol == "" {
		symbol = "="
	}
	return fmt.Sprintf("%s %s %s %s", n.Property.Key, symbol, n.Values[0], n.Unit)
}

func toResultLine(id string, n unit.Normalized) resultLine {
	return resultLine{
		ID:        id,
		Property:  n.Property.Key,
		Name:      n.Property.Name,
		Qualifier: n.Qualifier,
		Values:    n.Values,
		Unit:      n.Unit,
		Raw:       n.Raw,
	}
}

func toAPIError(err error) *apiError {
	return &apiError{Code: unit.ErrorCode(err), Message: err.Error()}
}

func writeJSON(stdout, stderr io.Writer, line resultLine) int {
	encoded, err := json.Marshal(line)
	if err != nil {
		fail(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, string(encoded))
	if line.Error != nil {
		return 1
	}
	return 0
}

// normalizeBatch は標準入力の JSON 行を 1 行ずつ処理する。
func normalizeBatch(stdin io.Reader, stdout, stderr io.Writer, opts normalizeOptions) int {
	if stdin == nil {
		return usageError(stderr)
	}
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	code := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var record batchRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			code = 1
			writeJSON(stdout, stderr, resultLine{Error: &apiError{Code: "invalid_json", Message: err.Error()}})
			continue
		}
		recordOpts := opts
		if record.Property != "" {
			recordOpts.property = record.Property
		}
		if record.FromUnit != "" {
			recordOpts.fromUnit = record.FromUnit
		}
		if record.ToUnit != "" {
			recordOpts.toUnit = record.ToUnit
		}
		if recordOpts.property == "" {
			code = 1
			writeJSON(stdout, stderr, resultLine{ID: record.ID, Error: &apiError{
				Code: unit.ErrorCode(unit.ErrUnknownProperty), Message: "missing property",
			}})
			continue
		}
		n, err := normalizeOne(record.Value, recordOpts)
		if err != nil {
			code = 1
			writeJSON(stdout, stderr, resultLine{ID: record.ID, Error: toAPIError(err)})
			continue
		}
		writeJSON(stdout, stderr, toResultLine(record.ID, n))
	}
	if err := scanner.Err(); err != nil {
		fail(stderr, err)
		return 1
	}
	return code
}

func runProperties(args []string, stdout, stderr io.Writer) int {
	jsonOut := false
	for _, arg := range args {
		switch arg {
		case "--json":
			jsonOut = true
		case "--help", "-h":
			fmt.Fprint(stdout, usage)
			return 0
		default:
			return usageError(stderr)
		}
	}

	properties := unit.Properties()
	if jsonOut {
		type propertyJSON struct {
			Key       string `json:"key"`
			Name      string `json:"name"`
			Dimension string `json:"dimension"`
			Unit      string `json:"unit"`
		}
		out := make([]propertyJSON, 0, len(properties))
		for _, p := range properties {
			out = append(out, propertyJSON{Key: p.Key, Name: p.Name, Dimension: p.Dimension.String(), Unit: p.Unit})
		}
		encoded, err := json.Marshal(out)
		if err != nil {
			fail(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, string(encoded))
		return 0
	}

	for _, p := range properties {
		fmt.Fprintf(stdout, "%-26s %-34s %-16s %s\n", p.Key, p.Name, p.Dimension, p.Unit)
	}
	return 0
}
