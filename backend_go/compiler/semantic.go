package compiler

var validColumns = map[string]bool{
	"filename":         true,
	"age":              true,
	"gender":           true,
	"dominant_emotion": true,
	"race":             true,
}

func ValidateColumns(cols []string) error {

	if cols[0] == "*" {
		return nil
	}

	for _, c := range cols {

		if !validColumns[c] {
			return ErrSemantic("invalid column: " + c)
		}
	}

	return nil
}
