package util

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

func GetFieldsToReturn(newEntry interface{}) []string {

	fieldsToReturn := []string{}

	val := reflect.ValueOf(newEntry)
	for i := 0; i < val.Type().NumField(); i++ {
		fieldsToReturn = append(fieldsToReturn, val.Type().Field(i).Tag.Get("json"))
	}

	return fieldsToReturn
}

func PrepareInsertQuery(tableName string, pkFields []string, fieldsAndValues map[string]interface{}) (string, []interface{}) {
	argumentCounter := 1
	first_el := true
	valuesString := "("
	values := []interface{}{}

	primaryKeys := strings.Join(pkFields, ",")
	keysString := "("
	updateString := ""

	keys := []string{}
	for k := range fieldsAndValues {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		if !first_el {
			valuesString = valuesString + ", "
			keysString = keysString + ", "
			updateString = updateString + ", "

		}
		keysString = keysString + k
		values = append(values, fieldsAndValues[k])

		valuesString = fmt.Sprintf("%s$%d", valuesString, argumentCounter)
		updateString = fmt.Sprintf("%s%s = $%d", updateString, k, argumentCounter)
		first_el = false
		argumentCounter++
	}
	valuesString = valuesString + ")"
	keysString = keysString + ")"

	query := fmt.Sprintf("INSERT INTO %s %s VALUES %s", tableName, keysString, valuesString)

	query += fmt.Sprintf(" RETURNING %s;", primaryKeys)

	return query, values
}
