package reloaded

import "math/big"

// toDecimal rewrites a number from another base. Anything that isn't one is left alone.
func toDecimal(word string, base int) string {
	if value, ok := new(big.Int).SetString(word, base); ok {
		return value.String()
	}
	return word
}
