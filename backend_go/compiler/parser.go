package compiler

type Query struct {
	Columns []string
	Table   string
}

func Parse(tokens []Token) (*Query, error) {

	if tokens[0].Type != SELECT {
		return nil, ErrSyntax("expected SELECT")
	}

	var columns []string

	switch tokens[1].Type {
	case ASTERISK:

		columns = []string{"*"}

	case IDENTIFIER:

		columns = []string{tokens[1].Value}

	default:

		return nil, ErrSyntax("expected column or * after SELECT")
	}

	if tokens[2].Type != FROM {
		return nil, ErrSyntax("expected FROM")
	}

	table := tokens[3].Value

	q := Query{
		Columns: columns,
		Table:   table,
	}

	return &q, nil
}
