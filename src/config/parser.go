package config

import (
	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

var tokens = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "space", Pattern: `\s+`},
	{Name: "Number", Pattern: `-?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?`},
	{Name: "Name", Pattern: `[a-zA-Z][_a-zA-Z0-9]*`},
	{Name: "Punct", Pattern: `[][{},=]`},
})

var parser = participle.MustBuild[value](participle.Lexer(tokens))

type value struct {
	Number string      `parser:"  @Number"`
	Array  *array      `parser:"| @@"`
	Dict   *dictionary `parser:"| @@"`
}

type array struct {
	Items []*value `parser:"'[' ( @@ ( ',' @@ )* )? ']'"`
}

type dictionary struct {
	Fields []*field `parser:"'{' @@* '}'"`
}

type field struct {
	Pos   lexer.Position
	Name  string `parser:"@Name '='"`
	Value *value `parser:"@@"`
}
