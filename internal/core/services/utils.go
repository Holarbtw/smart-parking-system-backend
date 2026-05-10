package services

import "strings"

// приводит госномер к стандарту(русские буквы)
func NormalizePlateNumber(plate string) string {
	plate = strings.ToUpper(strings.TrimSpace(plate))

	replacer := strings.NewReplacer(
		"A", "А",
		"B", "В",
		"E", "Е",
		"K", "К",
		"M", "М",
		"H", "Н",
		"O", "О",
		"P", "Р",
		"C", "С",
		"T", "Т",
		"Y", "У",
		"X", "Х",
	)

	return replacer.Replace(plate)
}