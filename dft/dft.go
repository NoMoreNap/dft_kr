package dft

import (
	"math"
	"math/cmplx"
)

func DiscreteFourierTransform(samples []float64) []complex128 {
	size := len(samples)
	result := make([]complex128, size)

	for k := 0; k < size; k++ {
		var sum complex128
		for n, sample := range samples {
			angle := 2 * math.Pi * float64(k*n) / float64(size)
			sum += complex(sample, 0) * cmplx.Exp(complex(0, -angle))
		}
		result[k] = sum
	}

	return result
}
