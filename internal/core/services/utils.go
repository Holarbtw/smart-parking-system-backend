package services

import (
	"regexp"
	"strings"
)

var (
	phoneCleanRegex = regexp.MustCompile(`[^\d\+]`)
	phoneValidRegex = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
)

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

func NormalizePhone(phone string) string {
	clean := phoneCleanRegex.ReplaceAllString(phone, "")

	if strings.HasPrefix(clean, "8") {
		clean = "+7" + strings.TrimPrefix(clean, "8")
	}

	if strings.HasPrefix(clean, "7") {
		clean = "+" + clean
	}

	return clean
}

func IsValidPhoneNumber(phone string) bool {
	return phoneValidRegex.MatchString(phone)
}
