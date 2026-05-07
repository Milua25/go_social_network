package utils

import (
	"fmt"
	"log"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

func GetFormValueAt(form map[string][]string, index int, key string) string {
	// get the values for the key
	vals := form[key]
	// if the index is less than the length of the values, return the value at the index
	if index < len(vals) {
		return vals[index]
	}
	// if the length of the values is greater than 0, return the first value
	if len(vals) > 0 {
		return vals[0]
	}

	// if the index is greater than the length of the values and the length of the values is 0, return an empty string
	// this is to handle the case where the index is greater than the length of the values and the length of the values is 0
	return ""
}

func getStructVales(model interface{}) []interface{} {
	modelValue := reflect.ValueOf(model).Elem()
	modelType := modelValue.Type()
	values := make([]interface{}, modelType.NumField())
	for i := 0; i < modelType.NumField(); i++ {
		dbTag := modelType.Field(i).Tag.Get("json")
		if dbTag != "" && dbTag != "id,omitempty" {
			values[i] = modelValue.Field(i).Interface()
		}
	}
	log.Printf("Values: %#v (type %T)\n", values, values)
	return values
}

func validateStruct(model interface{}) error {
	check := IsModelValid(model)
	if !check {
		return fmt.Errorf("model is not valid")
	}

	val := reflect.ValueOf(model).Elem()
	// log.Println("val", val)
	// log.Println("val.Type():", val.Type())
	// log.Println("val.Kind():", val.Kind())
	// log.Println("val.NumField():", val.NumField())
	modelType := val.Type()
	log.Println("modelType", modelType)
	log.Println("modelType.NumField():", modelType.NumField())
	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)
		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "id,omitempty" {
			continue
		}
		// log.Println("field:", field)
		// log.Println("field.Type.Kind():", field.Type.Kind())
		// log.Println("val.Field(i).Interface():", val.Field(i).Interface())

		if val.Field(i).Interface() == "" {
			return fmt.Errorf("field %s is required", field.Name)
		}
	}
	return nil
}

func IsValidSortParam(param string) bool {
	return param == "asc" || param == "desc"
}

func IsValidTeacherField(field string) bool {
	validFields := []string{"id", "first_name", "last_name", "email", "subject", "class", "age"}
	return slices.Contains(validFields, field)
}

func IsValidStudentField(field string) bool {
	validFields := []string{"id", "first_name", "last_name", "email", "class", "age"}
	return slices.Contains(validFields, field)
}

func IsModelValid(model interface{}) bool {
	// check if the model is nil
	if model == nil {
		return false
	}

	// check if the model is a pointer
	if reflect.TypeOf(model).Kind() != reflect.Ptr {
		return false
	}

	// get the model value
	modelValue := reflect.ValueOf(model).Elem()
	// check if the model value is a struct
	if modelValue.Kind() != reflect.Struct {
		return false
	}
	return true
}

func GenerateQuery(action string, model interface{}, table string) string {

	if action == "get" && model == nil {
		switch table {
		case "teachers":
			return "SELECT * FROM teachers WHERE 1=1"
		case "students":
			return "SELECT * FROM students WHERE 1=1"
		case "executives":
			return "SELECT * FROM executives WHERE 1=1"
		default:
			return ""
		}
	} else if action == "delete" && model == nil {
		switch table {
		case "teachers":
			return "DELETE FROM teachers WHERE 1=1"
		case "students":
			return "DELETE FROM students WHERE 1=1"
		case "executives":
			return "DELETE FROM executives WHERE 1=1"
		default:
			return ""
		}
	}

	// check if the model is nil
	check := IsModelValid(model)
	if !check {
		return ""
	}

	// get the model value
	modelValue := reflect.ValueOf(model).Elem()
	modelType := modelValue.Type()

	// build column list from model json tags (used as column names)
	var columns, placeholders string
	for i := 0; i < modelType.NumField(); i++ {
		jsonTag := modelType.Field(i).Tag.Get("json")
		trimmedTag := strings.TrimSuffix(jsonTag, ",omitempty")
		if trimmedTag == "id" || trimmedTag == "" {
			continue
		}
		if trimmedTag == "created_at" || trimmedTag == "updated_at" {
			continue
		}
		columns += trimmedTag + ", "
		placeholders += "?, "
	}
	columns = strings.TrimSuffix(columns, ", ")
	placeholders = strings.TrimSuffix(placeholders, ", ")
	if table == "" {
		return ""
	}

	switch action {
	case "insert":
		return fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, columns, placeholders)
	case "update":
		parts := strings.Split(columns, ", ")
		setParts := make([]string, 0, len(parts))
		for _, c := range parts {
			c = strings.TrimSpace(c)
			if c != "" {
				setParts = append(setParts, c+" = ?")
			}
		}
		return fmt.Sprintf("UPDATE %s SET %s WHERE id = ?", table, strings.Join(setParts, ", "))
	case "delete":
		return fmt.Sprintf("DELETE FROM %s WHERE id = ?", table)
	}
	return ""
}

// add filters to the query
func AddFilters(filter interface{}, query string) ([]interface{}, string) {
	args := []interface{}{}

	v := reflect.ValueOf(filter)
	if !v.IsValid() {
		return args, query
	}
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return args, query
		}
		v = v.Elem()
	}
	filterValue := v
	filterType := filterValue.Type()
	for i := 0; i < filterType.NumField(); i++ {
		field := filterType.Field(i)
		jsonTag := field.Tag.Get("json")
		trimmedTag := strings.TrimSuffix(jsonTag, ",omitempty")
		if trimmedTag == "" {
			continue
		}
		fv := filterValue.Field(i)
		if fv.IsZero() {
			continue
		}
		query += " AND " + trimmedTag + " = ?"
		args = append(args, fv.Interface())
	}

	// conditions := []struct {
	// 	ok    bool
	// 	query string
	// 	val   interface{}
	// }{
	// 	{ok: filter.FirstName != "", query: " AND first_name = ?", val: filter.FirstName},
	// 	{ok: filter.LastName != "", query: " AND last_name = ?", val: filter.LastName},
	// 	{ok: filter.Subject != "", query: " AND subject = ?", val: filter.Subject},
	// 	{ok: filter.Class != "", query: " AND class = ?", val: filter.Class},
	// 	{ok: filter.Email != "", query: " AND email = ?", val: filter.Email},
	// }

	// for _, condition := range conditions {
	// 	if condition.ok {
	// 		query += condition.query
	// 		args = append(args, condition.val)
	// 	}
	// }
	log.Println("Query after filters:", query)
	log.Println("Args after filters:", args)
	return args, query
}

// isValidSortField returns true if the field is allowed for sorting on the given table.
func isValidSortField(field, table string) bool {
	if table == "teachers" {
		return IsValidTeacherField(field)
	}
	return IsValidStudentField(field)
}

// AddSortParams appends ORDER BY, LIMIT, and OFFSET to the query based on sortParams.
// table is the table name ("students" or "teachers") and is used to validate sort columns.
func AddSortParams(sortParams interface{}, query string, table string) string {
	v := reflect.ValueOf(sortParams)
	if !v.IsValid() {
		return query
	}
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return query
		}
		v = v.Elem()
	}
	sortParamsValue := v
	sortParamsType := sortParamsValue.Type()

	for i := 0; i < sortParamsType.NumField(); i++ {
		field := sortParamsType.Field(i)
		jsonTag := field.Tag.Get("json")
		trimmedTag := strings.TrimSuffix(jsonTag, ",omitempty")
		if trimmedTag == "" {
			continue
		}
		switch trimmedTag {
		case "sort_by":
			sortBySlice, ok := sortParamsValue.Field(i).Interface().([]string)
			if !ok || len(sortBySlice) == 0 {
				continue
			}
			var parts []string
			for _, sortBy := range sortBySlice {
				sortBy = strings.TrimSpace(sortBy)
				if sortBy != "" {
					parts = append(parts, sortBy)
				}
			}
			if len(parts) > 0 {
				var orderByParts []string
				for _, part := range parts {
					splitParts := strings.Split(part, ":")
					if len(splitParts) != 2 {
						continue
					}
					col, dir := strings.TrimSpace(splitParts[0]), strings.TrimSpace(splitParts[1])
					if !isValidSortField(col, table) || !IsValidSortParam(dir) {
						continue
					}
					orderByParts = append(orderByParts, col+" "+dir)
				}
				if len(orderByParts) > 0 {
					query += " ORDER BY " + strings.Join(orderByParts, ", ")
				}
			}
		case "limit":
			if n, ok := sortParamsValue.Field(i).Interface().(int); ok && n > 0 {
				query += " LIMIT " + strconv.Itoa(n)
			}
		case "offset":
			if n, ok := sortParamsValue.Field(i).Interface().(int); ok && n > 0 {
				query += " OFFSET " + strconv.Itoa(n)
			}
		}
	}
	// conditions := []struct {
	// 	ok    bool
	// 	param string
	// 	val   interface{}
	// }{
	// 	{ok: len(sortParams.SortBy) > 0, param: "sort_by", val: sortParams.SortBy},
	// 	{ok: sortParams.Limit != 0, param: "limit", val: sortParams.Limit},
	// 	{ok: sortParams.Offset != 0, param: "offset", val: sortParams.Offset},
	// }

	// for _, condition := range conditions {
	// 	if condition.ok {
	// 		if condition.param == "sort_by" {
	// 			var parts []string
	// 			for _, value := range condition.val.([]string) {
	// 				values := strings.Split(value, ":")
	// 				if len(values) != 2 {
	// 					continue
	// 				}
	// 				if !IsValidSortParam(values[1]) {
	// 					continue
	// 				}
	// 				if !IsValidTeacherField(values[0]) {
	// 					continue
	// 				}
	// 				parts = append(parts, values[0]+" "+values[1])
	// 			}
	// 			if len(parts) > 0 {
	// 				query += " ORDER BY " + strings.Join(parts, ", ") + " "
	// 			}
	// 		} else if condition.param == "limit" {
	// 			query += " LIMIT " + strconv.Itoa(condition.val.(int)) + " "
	// 		}
	// 		if condition.param == "offset" {
	// 			query += " OFFSET " + strconv.Itoa(condition.val.(int)) + " "
	// 		}
	// 	}
	// }

	return query
}
