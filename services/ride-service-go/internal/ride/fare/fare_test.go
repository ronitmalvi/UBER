package fare

import (
	"math"
	"testing"
)

func TestDistanceKm(t *testing.T) {
	// Connaught Place -> Noida Sector 18 is roughly 19-20 km in a straight line.
	d := DistanceKm(28.6315, 77.2167, 28.5355, 77.3910)
	if d < 18 || d > 21 {
		t.Fatalf("unexpected distance %.2f km", d)
	}

	if DistanceKm(28.6, 77.2, 28.6, 77.2) != 0 {
		t.Fatal("same point should be 0 km")
	}
}

func TestEstimate(t *testing.T) {
	if got := Estimate(0.5); got != MinimumFare {
		t.Errorf("short trip should cost the minimum fare, got %v", got)
	}

	want := BaseFare + PerKmRate*10
	if got := Estimate(10); math.Abs(got-want) > 0.001 {
		t.Errorf("expected %v, got %v", want, got)
	}
}
