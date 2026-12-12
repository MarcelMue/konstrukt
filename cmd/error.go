package cmd

import "errors"

var invalidConfigError = errors.New("invalidConfigError")

// IsInvalidConfig asserts invalidConfigError.
func IsInvalidConfig(err error) bool {
	return errors.Is(err, invalidConfigError)
}

var invalidFlagsError = errors.New("invalidFlagsError")

// IsInvalidFlags asserts invalidFlagsError.
func IsInvalidFlags(err error) bool {
	return errors.Is(err, invalidFlagsError)
}
