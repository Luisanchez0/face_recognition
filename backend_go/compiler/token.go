package compiler

type TokenType string

const (
	SELECT = "SELECT"
	FROM   = "FROM"
	WHERE  = "WHERE"
	AND    = "AND"
	OR     = "OR"

	IDENTIFIER = "IDENTIFIER"
	NUMBER     = "NUMBER"
	STRING     = "STRING"

	OPERATOR = "OPERATOR"

	ASTERISK = "*"
	COMMA    = ","
	EOF      = "EOF"
)

type Token struct {
	Type  TokenType
	Value string
}
