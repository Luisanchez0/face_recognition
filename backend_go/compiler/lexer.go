package compiler

import (
	"strings"
	"unicode"
)

func Lexer(input string) []Token {

	var tokens []Token
	i := 0

	input = strings.TrimSpace(input)

	for i < len(input) {

		ch := rune(input[i])

		// espacios
		if unicode.IsSpace(ch) {
			i++
			continue
		}

		// palabras clave o identificadores
		if unicode.IsLetter(ch) {

			start := i

			for i < len(input) && (unicode.IsLetter(rune(input[i])) || input[i] == '_') {
				i++
			}

			word := input[start:i]
			upper := strings.ToUpper(word)

			switch upper {

			case "SELECT":
				tokens = append(tokens, Token{SELECT, word})

			case "FROM":
				tokens = append(tokens, Token{FROM, word})

			case "WHERE":
				tokens = append(tokens, Token{WHERE, word})

			case "AND":
				tokens = append(tokens, Token{AND, word})

			case "OR":
				tokens = append(tokens, Token{OR, word})

			default:
				tokens = append(tokens, Token{IDENTIFIER, word})
			}

			continue
		}

		// números
		if unicode.IsDigit(ch) {

			start := i

			for i < len(input) && unicode.IsDigit(rune(input[i])) {
				i++
			}

			number := input[start:i]

			tokens = append(tokens, Token{NUMBER, number})
			continue
		}

		// strings
		if ch == '\'' {

			i++
			start := i

			for i < len(input) && rune(input[i]) != '\'' {
				i++
			}

			str := input[start:i]
			i++

			tokens = append(tokens, Token{STRING, str})
			continue
		}

		// operadores
		if ch == '>' || ch == '<' || ch == '=' {

			tokens = append(tokens, Token{OPERATOR, string(ch)})
			i++
			continue
		}

		// *
		if ch == '*' {
			tokens = append(tokens, Token{ASTERISK, "*"})
			i++
			continue
		}

		// ,
		if ch == ',' {
			tokens = append(tokens, Token{COMMA, ","})
			i++
			continue
		}

		i++
	}

	tokens = append(tokens, Token{EOF, ""})

	return tokens
}
