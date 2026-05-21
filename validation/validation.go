package validation

import (
	"errors"
	"regexp"
)

var ErrInvalidTitle = errors.New("неподходящий формат заголовка")
var TitlePattern = "^[a-zA-Z0-9 ]{3,50}$"

func IsValidTitle(title string) bool {

	matched, err := regexp.Match(TitlePattern, []byte(title))

	if err != nil {
		return false
	}

	return matched
}
