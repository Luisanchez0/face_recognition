package executor

import (
	"database/sql"
)

func EjecutarConsulta(db *sql.DB, query string) ([]map[string]interface{}, error) {

	rows, err := db.Query(query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	columns, _ := rows.Columns()

	var resultados []map[string]interface{}

	for rows.Next() {

		values := make([]interface{}, len(columns))
		pointers := make([]interface{}, len(columns))

		for i := range values {
			pointers[i] = &values[i]
		}

		rows.Scan(pointers...)

		fila := map[string]interface{}{}

		for i, col := range columns {

			val := values[i]

			// Convertir []byte a string
			if b, ok := val.([]byte); ok {
				fila[col] = string(b)
			} else {
				fila[col] = val
			}
		}

		resultados = append(resultados, fila)
	}

	return resultados, nil
}
