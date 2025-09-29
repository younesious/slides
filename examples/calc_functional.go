type opFunc func(float64, float64) float64

func add(a, b float64) float64      { return a + b }
func subtract(a, b float64) float64 { return a - b }
func multiply(a, b float64) float64 { return a * b }
func divide(a, b float64) float64 {
	if b != 0 {
		return a / b
	}
	return 0 // handle division by zero
}

var operations = map[string]opFunc{
	"+": add,
	"-": subtract,
	"*": multiply,
	"/": divide,
}
