package main

import (
	"fmt"
	"math/big"
)

func factorialDividedBy2ToN(n int) *big.Int {
	if n < 0 {
		return big.NewInt(0)
	}

	factorial := big.NewInt(1)
	for i := 2; i <= n; i++ {
		factorial.Mul(factorial, big.NewInt(int64(i)))
	}

	power := big.NewInt(1)
	for i := 0; i < n; i++ {
		power.Mul(power, big.NewInt(2))
	}

	quotient := new(big.Int).Quo(factorial, power)
	remainder := new(big.Int).Rem(factorial, power)

	if remainder.Cmp(big.NewInt(0)) > 0 {
		quotient.Add(quotient, big.NewInt(1))
	}

	return quotient
}

func main() {
	testValues := []int{0, 1, 2, 3, 4, 5, 8, 10, 12, 15}

	fmt.Println("n\tn!\t\t2^n\t\t⌈n! / 2^n⌉ (rounded up)")
	fmt.Println("=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" +
		"=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" +
		"=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=")

	for _, n := range testValues {
		result := factorialDividedBy2ToN(n)

		factorial := big.NewInt(1)
		for i := 2; i <= n; i++ {
			factorial.Mul(factorial, big.NewInt(int64(i)))
		}

		power := big.NewInt(1)
		for i := 0; i < n; i++ {
			power.Mul(power, big.NewInt(2))
		}

		fmt.Printf("%d\t%v\t\t%v\t\t%v\n", n, factorial, power, result)
	}
}
