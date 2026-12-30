package catalog

import (
	"GeoBingo/internal/models"
	"fmt"
	"strconv"
)

func categoryCondition(category models.Category, parameter int) (string, any, error) {
	placeholder := "$" + strconv.Itoa(parameter)
	switch category.RuleType {
	case "continent":
		return "continent = " + placeholder, category.RuleValue, nil
	case "subregion":
		return "subregion = " + placeholder, category.RuleValue, nil
	case "government_contains":
		return "LOWER(COALESCE(government_type, '')) LIKE '%' || LOWER(" + placeholder + ") || '%'", category.RuleValue, nil
	case "language":
		return placeholder + " = ANY(languages)", category.RuleValue, nil
	case "currency":
		return placeholder + " = ANY(currencies)", category.RuleValue, nil
	case "membership":
		return placeholder + " = ANY(memberships)", category.RuleValue, nil
	case "driving_side":
		return "driving_side = " + placeholder, category.RuleValue, nil
	case "independent", "un_member":
		value, err := strconv.ParseBool(category.RuleValue)
		column := "is_independent"
		if category.RuleType == "un_member" {
			column = "is_un_member"
		}
		return column + " = " + placeholder, value, err
	case "landlocked":
		value, err := strconv.ParseBool(category.RuleValue)
		return "is_landlocked = " + placeholder, value, err
	case "border_count_min":
		value, err := strconv.Atoi(category.RuleValue)
		return "COALESCE(cardinality(borders), 0) >= " + placeholder, value, err
	case "border_count_max":
		value, err := strconv.Atoi(category.RuleValue)
		return "COALESCE(cardinality(borders), 0) <= " + placeholder, value, err
	case "borders_country":
		return placeholder + " = ANY(borders)", category.RuleValue, nil
	case "flag_feature":
		return placeholder + " = ANY(flag_features)", category.RuleValue, nil
	case "timezone_count_min":
		value, err := strconv.Atoi(category.RuleValue)
		return "COALESCE(cardinality(timezones), 0) >= " + placeholder, value, err
	case "population_min", "population_max":
		value, err := strconv.ParseInt(category.RuleValue, 10, 64)
		operator := ">="
		if category.RuleType == "population_max" {
			operator = "<"
		}
		return "population " + operator + " " + placeholder, value, err
	case "area_min", "area_max":
		value, err := strconv.ParseFloat(category.RuleValue, 64)
		operator := ">="
		if category.RuleType == "area_max" {
			operator = "<"
		}
		return "area_km2 " + operator + " " + placeholder, value, err
	case "latitude_sign", "longitude_sign":
		column := "latitude"
		if category.RuleType == "longitude_sign" {
			column = "longitude"
		}
		if category.RuleValue == "positive" {
			return column + " >= " + placeholder, float64(0), nil
		}
		if category.RuleValue == "negative" {
			return column + " < " + placeholder, float64(0), nil
		}
		return "", nil, fmt.Errorf("valor inválido para %s: %q (esperado positive ou negative)", category.RuleType, category.RuleValue)
	}
	return "", nil, fmt.Errorf("tipo de regra de categoria inválido: %q", category.RuleType)
}
