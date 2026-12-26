package environment_test

import (
	"fmt"
	"os"
	"time"

	"github.com/jacob2161/settings/environment"
)

// Example reads a duration and a switch that deletes something.
func Example() {
	os.Setenv("ORDERS_RETENTION", "30d")
	os.Setenv("ORDERS_DELETE_EXPIRED", "")
	defer os.Unsetenv("ORDERS_RETENTION")
	defer os.Unsetenv("ORDERS_DELETE_EXPIRED")

	retention := environment.Duration("ORDERS_RETENTION", 7*24*time.Hour)
	deleteExpired := environment.SafeBool("ORDERS_DELETE_EXPIRED",
		environment.Fallbacks{Missing: true, Invalid: false})
	fmt.Println(retention, deleteExpired)
	// Output:
	// 720h0m0s true
}
