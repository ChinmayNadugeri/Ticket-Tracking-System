package models

import "strings"

// Departments lists all valid departments in their canonical display form.
var Departments = []string{
	"Accountant",
	"Accounts",
	"CTP",
	"Design",
	"Driver",
	"Press",
	"Production Manager",
	"Production Staff",
}

// NormalizeDepartment returns the canonical department name if the input
// loosely matches one of the known departments (case-insensitive, trimmed).
// The second return value indicates whether a match was found.
func NormalizeDepartment(input string) (string, bool) {
	in := strings.TrimSpace(strings.ToLower(input))
	if in == "" {
		return "", false
	}

	for _, dept := range Departments {
		if strings.ToLower(dept) == in {
			return dept, true
		}
	}
	return "", false
}

