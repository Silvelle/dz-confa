package tests

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/Silvelle/dz-confa/src/config"
	"go.yaml.in/yaml/v3"
)

func checkYAML(t *testing.T, input string, want any) {
	t.Helper()
	var out bytes.Buffer
	if err := config.Translate(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	var got any
	if err := yaml.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s: got %#v, want %#v", input, got, want)
	}
}

func TestNumbers(t *testing.T) {
	checkYAML(t, "-9007199254740993", -9007199254740993)
	checkYAML(t, "[0, 012, -004, .5, -.125, 12., -1.2e-3, 7E+2, .2e1, 1.e2]",
		[]any{0, 12, -4, .5, -.125, 12.0, -.0012, 700.0, 2.0, 100.0})
}

func TestNestedCollections(t *testing.T) {
	checkYAML(t, "{A_9 = [[1], [], {}] true = {null = -2} a_9 = 3}", map[string]any{
		"A_9":  []any{[]any{1}, []any{}, map[string]any{}},
		"true": map[string]any{"null": -2},
		"a_9":  3,
	})
}

func TestConstants(t *testing.T) {
	input := `(define rate_1 .25)
	(define pair [^(rate_1), 8])
	(define entry {data = ^(pair)})
	(define copy ^(entry))
	{items = [^(entry), ^(copy)] rate = ^(rate_1)}`
	entry := map[string]any{"data": []any{.25, 8}}
	checkYAML(t, input, map[string]any{"items": []any{entry, entry}, "rate": .25})
	checkYAML(t, "(define a 1) (define A 2) ^(A)", 2)
}

func TestInvalidInput(t *testing.T) {
	cases := []string{
		"", "1 2", "+2", ".", "1.e", "2E+", "1.2.3", "word",
		"[1 2]", "[,1]", "[1,]", "[[1]", "[{x = [1,]}]",
		"{_key = 0}", "{1x = 0}", "{x: 0}", "{x = 1, y = 2}", "{x = 1 x = 2}",
		"(define x 1)", "(define _x 0) 0", "(define x [2] ^(x)", "(let x 4) 2",
		"(define x 1) (define x 2) ^(x)", "(define x ^(x)) 1", "(define x ^(y)) (define y 1) ^(x)",
		"^(missing)", "{outer = [^(missing)]}", "(define x 1) ^x", "(define x 1) ^(x",
	}
	for _, input := range cases {
		t.Run(input, func(t *testing.T) {
			var out bytes.Buffer
			err := config.Translate(strings.NewReader(input), &out)
			if err == nil || !strings.Contains(err.Error(), "stdin:") {
				t.Fatalf("expected error with input location, got %v", err)
			}
			if out.Len() != 0 {
				t.Fatalf("unexpected partial YAML: %s", out.String())
			}
		})
	}
}
