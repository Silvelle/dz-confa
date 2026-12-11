package config

import (
	"fmt"
	"io"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Translate reads one configuration and writes its YAML representation.
func Translate(input io.Reader, output io.Writer) error {
	root, err := parser.Parse("stdin", input)
	if err != nil {
		return err
	}
	node, err := root.resolve()
	if err != nil {
		return err
	}
	encoder := yaml.NewEncoder(output)
	encoder.SetIndent(2)
	if err := encoder.Encode(node); err != nil {
		return err
	}
	return encoder.Close()
}

func (v *value) resolve() (*yaml.Node, error) {
	switch {
	case v.Array != nil:
		return v.Array.resolve()
	case v.Dict != nil:
		return v.Dict.resolve()
	default:
		return number(v.Number), nil
	}
}

func number(text string) *yaml.Node {
	digits := strings.TrimPrefix(text, "-")
	start := len(text) - len(digits)
	for len(digits) > 1 && digits[0] == '0' && digits[1] >= '0' && digits[1] <= '9' {
		digits = digits[1:]
	}
	if len(digits)+start != len(text) {
		text = text[:start] + digits
	}
	tag := "!!int"
	if strings.ContainsAny(digits, ".eE") {
		tag = "!!float"
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: text}
}

func (a *array) resolve() (*yaml.Node, error) {
	node := &yaml.Node{Kind: yaml.SequenceNode, Content: make([]*yaml.Node, len(a.Items))}
	for i, item := range a.Items {
		child, err := item.resolve()
		if err != nil {
			return nil, err
		}
		node.Content[i] = child
	}
	return node, nil
}

func (d *dictionary) resolve() (*yaml.Node, error) {
	node := &yaml.Node{Kind: yaml.MappingNode, Content: make([]*yaml.Node, 0, 2*len(d.Fields))}
	seen := make(map[string]bool, len(d.Fields))
	for _, f := range d.Fields {
		if seen[f.Name] {
			return nil, fmt.Errorf("%s: duplicate key %q", f.Pos, f.Name)
		}
		seen[f.Name] = true
		child, err := f.Value.resolve()
		if err != nil {
			return nil, err
		}
		key := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: f.Name}
		node.Content = append(node.Content, key, child)
	}
	return node, nil
}
