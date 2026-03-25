package pgxutil

import "database/sql"

func StringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}

	result := value.String

	return &result
}

func IntPtr(value sql.NullInt32) *int {
	if !value.Valid {
		return nil
	}

	result := int(value.Int32)

	return &result
}
