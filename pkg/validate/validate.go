package validate

import (
	"fmt"
	"regexp"
)

var colorPattern = regexp.MustCompile(`^(?:(?:#|0x)(?:[a-fA-F0-9]{3}|[a-fA-F0-9]{6})|(?:rgb|hsl)a?\([^\)]*\))$`)

// Color validates if a given string is a valid color.
func Color(c string) bool {
	return colorPattern.MatchString(c)
}

// Size validates if a given int is a valid size.
func Size(s int) bool {
	if s >= 0 {
		return true
	}
	return false
}

// PrintFailure outputs the message of a failed validation to the command line.
func PrintFailure(flagName string) {
	fmt.Println("\033[31m!!!ERROR!!!")
	fmt.Printf("The value for flag %s is not formatted correctly.\n", flagName)
	fmt.Println("!!!ERROR!!!\033[0m")
}
