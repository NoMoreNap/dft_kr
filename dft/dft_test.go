package dft

import (
	"math"
	"testing"
)

const epsilon = 1e-9

func TestDiscreteFourierTransformEmptyInput(t *testing.T) {
	got := DiscreteFourierTransform(nil)

	if len(got) != 0 {
		t.Fatalf("expected empty result, got length %d", len(got))
	}
}

func TestDiscreteFourierTransformConstantSignal(t *testing.T) {
	got := DiscreteFourierTransform([]float64{2, 2, 2, 2})
	want := []complex128{complex(8, 0), 0, 0, 0}

	assertComplexSlicesClose(t, got, want)
}

func TestDiscreteFourierTransformUnitImpulse(t *testing.T) {
	got := DiscreteFourierTransform([]float64{1, 0, 0, 0})
	want := []complex128{1, 1, 1, 1}

	assertComplexSlicesClose(t, got, want)
}

func TestDiscreteFourierTransformKnownSineSample(t *testing.T) {
	got := DiscreteFourierTransform([]float64{0, 1, 0, -1})
	want := []complex128{
		0,
		complex(0, -2),
		0,
		complex(0, 2),
	}

	assertComplexSlicesClose(t, got, want)
}

func assertComplexSlicesClose(t *testing.T, got, want []complex128) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("expected length %d, got %d", len(want), len(got))
	}

	for i := range want {
		if !close(real(got[i]), real(want[i])) || !close(imag(got[i]), imag(want[i])) {
			t.Fatalf("index %d: expected %.12f%+.12fi, got %.12f%+.12fi", i, real(want[i]), imag(want[i]), real(got[i]), imag(got[i]))
		}
	}
}

func close(a, b float64) bool {
	return math.Abs(a-b) <= epsilon
}
