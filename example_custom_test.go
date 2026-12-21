package unit_test

import (
	"fmt"
	"math"

	"github.com/martinlindhe/unit"
)

// Parsec is a custom unit, defined from an existing one.
const Parsec = unit.AstronomicalUnit * (648000 / math.Pi)

// ToParsecs returns the length in parsecs.
func ToParsecs(l unit.Length) float64 {
	return float64(l / Parsec)
}

// Defining a unit that is not included in the package.
func Example_customUnit() {
	fmt.Printf("8 parsecs is %.2f light years\n", (8 * Parsec).LightYears())
	fmt.Printf("4 light years is %.2f parsecs\n", ToParsecs(4*unit.LightYear))
	// Output:
	// 8 parsecs is 26.09 light years
	// 4 light years is 1.23 parsecs
}
