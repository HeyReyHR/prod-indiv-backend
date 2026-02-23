package utils

import "fmt"

func AddWhere[T any](whereClauses *[]string, args *[]interface{}, argCount *int, column string, value *T) {
	if value != nil {
		*whereClauses = append(*whereClauses, fmt.Sprintf("%s = $%d", column, *argCount))
		*args = append(*args, *value)
		*argCount++
	}
}

func AddSet[T any](setClauses *[]string, args *[]interface{}, argCount *int, column string, value *T) {
	if value != nil {
		*setClauses = append(*setClauses, fmt.Sprintf("%s = $%d", column, *argCount))
		*args = append(*args, *value)
		*argCount++
	}
}
