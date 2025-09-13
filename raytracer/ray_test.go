package raytracer

import "testing"

func isFloatInRange(f, lower, upper float64) bool {
	return f > lower && f < upper
}

func TestMakeRay(t *testing.T) {
	r := MakeRay(
		&Vector{0, 0, 0},
		&Vector{1, 1, 1})

	if !isFloatInRange(r.Direction.X, .577, .578) {
		t.Errorf("x component of direction of ray (0,0,0)->(1,1,1) should be about .5774 but got %f\n",
			r.Direction.X)
	}

	if !isFloatInRange(r.Direction.Y, .577, .578) {
		t.Errorf("y component of direction of ray (0,0,0)->(1,1,1) should be about .5774 but got %f\n",
			r.Direction.Y)
	}

	if !isFloatInRange(r.Direction.Z, .577, .578) {
		t.Errorf("z component of direction of ray (0,0,0)->(1,1,1) should be about .5774 but got %f\n",
			r.Direction.Z)
	}
}

func TestRay_Inverse(t *testing.T) {
	r1 := MakeRay(
		&Vector{0, 0, 0},
		&Vector{1, 1, 1})
	r2 := r1.Inverse()
	if !r2.Origin.Equals(r1.End) {
		t.Errorf("Inverse of ray (0,0,0)->(1,1,1) should have origin (1,1,1) but got (%f,%f,%f)\n",
			r2.Origin.X, r2.Origin.Y, r2.Origin.Z)
	}

	if !r2.End.Equals(r1.Origin) {
		t.Errorf("Inverse of ray (0,0,0)->(1,1,1) should have end (0,0,0) but got (%f,%f,%f)\n",
			r2.End.X, r2.End.Y, r2.End.Z)
	}

	if !isFloatInRange(r2.Direction.X, -.578, -.577) {
		t.Errorf("x component of direction of ray (0,0,0)->(1,1,1) should be about -.5774 but got %f\n",
			r2.Direction.X)
	}

	if !isFloatInRange(r2.Direction.Y, -.578, -.577) {
		t.Errorf("y component of direction of ray (0,0,0)->(1,1,1) should be about -.5774 but got %f\n",
			r2.Direction.Y)
	}

	if !isFloatInRange(r2.Direction.Z, -.578, -.577) {
		t.Errorf("z component of direction of ray (0,0,0)->(1,1,1) should be about -.5774 but got %f\n",
			r2.Direction.Z)
	}
}
