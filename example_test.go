package settings_test

import (
	"fmt"

	"github.com/jacob2161/settings"
)

// ExampleParseSize shows the difference between binary and decimal units.
func ExampleParseSize() {
	for _, text := range []string{"32Gi", "32G", "32GB"} {
		size, err := settings.ParseSize(text)
		if err != nil {
			fmt.Println(text, err)
			continue
		}
		fmt.Println(text, size)
	}
	// Output:
	// 32Gi 34359738368
	// 32G 32000000000
	// 32GB must be a number of bytes or a size such as 32Gi or 32G
}

// ExampleParseDuration combines weeks, days and hours.
func ExampleParseDuration() {
	length, err := settings.ParseDuration("1w2d3h")
	fmt.Println(length, err)
	// Output:
	// 219h0m0s <nil>
}

// ExampleParseBool reads two of the accepted spellings.
func ExampleParseBool() {
	watching, _ := settings.ParseBool("Yes")
	debugging, _ := settings.ParseBool("0")
	fmt.Println(watching, debugging)
	// Output:
	// true false
}
