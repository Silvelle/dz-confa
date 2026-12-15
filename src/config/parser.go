package config

import (
	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

var tokens = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "space", Pattern: `\s+`},
	{Name: "Number", Pattern: `-?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?`},
	{Name: "Name", Pattern: `[a-zA-Z][_a-zA-Z0-9]*`},
	{Name: "Punct", Pattern: `[][{},=()^]`},
})

var parser = participle.MustBuild[document](participle.Lexer(tokens))

type document struct {
	Definitions []*definition `parser:"@@*"`
	Root        *value        `parser:"@@"`
}

type definition struct {
	Pos   lexer.Position
	Name  string `parser:"'(' 'define' @Name"`
	Value *value `parser:"@@ ')'"`
}

type value struct {
	Pos    lexer.Position
	Number string      `parser:"  @Number"`
	Array  *array      `parser:"| @@"`
	Dict   *dictionary `parser:"| @@"`
	Ref    string      `parser:"| '^' '(' @Name ')'"`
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
