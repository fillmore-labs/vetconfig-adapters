package p

import "errors"

// Fail returns an error.
func Fail() error {
	return errors.New("Bad message.") // want `error-strings: error strings should not be capitalized or end with punctuation or a newline`
}

// Many has too many arguments.
func Many(a, b, c int) {} // want `argument-limit: maximum number of arguments per function exceeded; max 2 but got 3`
