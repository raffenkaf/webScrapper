package helpers

import "strconv"

func IsANumber(checkedValue string) bool {
	if _, err := strconv.ParseInt(checkedValue, 10, 64); err == nil {
		return true
	}

	return false
}
