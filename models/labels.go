package models

import (
	"slices"
	"strings"
)

const MaxCategoryLength = 80
const MaxTags = 20
const MaxTagLength = 40

func CleanCategory(value *string) *string {
	if value == nil {
		return nil
	}
	clean := strings.Join(strings.Fields(*value), " ")
	if clean == "" {
		return nil
	}
	return &clean
}

func CategoryKey(value *string) *string {
	if value == nil {
		return nil
	}
	key := strings.ToLower(*value)
	return &key
}

func CleanTags(values []string) []string {
	result := []string{}
	for _, value := range values {
		value = strings.ToLower(strings.Join(strings.Fields(strings.TrimLeft(strings.TrimSpace(value), "#")), " "))
		if value != "" && !slices.Contains(result, value) {
			result = append(result, value)
		}
	}
	slices.Sort(result)
	return result
}
