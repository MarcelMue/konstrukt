package fallingdaggers

import "errors"

var invalidConfigError = errors.New("invalidConfigError")

// IsInvalidConfig asserts invalidConfigError.
func IsInvalidConfig(err error) bool {
	return errors.Is(err, invalidConfigError)
}

var invalidFlagError = errors.New("invalidFlagError")

// IsInvalidFlag asserts invalidFlagError.
func IsInvalidFlag(err error) bool {
	return errors.Is(err, invalidFlagError)
}
