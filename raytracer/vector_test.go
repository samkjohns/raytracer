package raytracer

import (
	"testing"
)

func TestVector_Equals(t *testing.T) {
	v1 := &Vector{X: 0, Y: -1, Z: 11}
	v2 := &Vector{X: 0, Y: -1, Z: 11}
	v3 := &Vector{X: 1, Y: -1, Z: 11}

	if !v1.Equals(v2) {
		t.Errorf("%f-%f-%f should equal %f-%f-%f\n", v1.X, v1.Y, v1.Z, v2.X, v2.Y, v2.Z)
	}

	if v2.Equals(v3) {
		t.Errorf("%f-%f-%f should not equal %f-%f-%f\n", v2.X, v2.Y, v2.Z, v3.X, v3.Y, v3.Z)
	}
}

func TestVector_Minus(t *testing.T) {
	v := &Vector{X: 1, Y: 1, Z: 1}
	result := v.Minus(v)
	if !result.Equals(&Vector{0, 0, 0}) {
		t.Errorf("1-1-1 minus itself should equal 0-0-0\n")
	}
}

func TestVector_Plus(t *testing.T) {
	v := &Vector{X: 1, Y: 1, Z: 1}
	result := v.Plus(v)
	if !result.Equals(&Vector{2, 2, 2}) {
		t.Errorf("1-1-1 plus itself should equal 2-2-2\n")
	}
}

func TestVector_Multiply(t *testing.T) {
	v := &Vector{X: 1, Y: 1, Z: 1}
	result := v.Multiply(1)
	if !result.Equals(&Vector{1, 1, 1}) {
		t.Errorf("1-1-1 multiplied by 1 should equal 1-1-1\n")
	}

	result2 := v.Multiply(-1)
	if !result2.Equals(&Vector{-1, -1, -1}) {
		t.Errorf("1|1|1 multiplied by -1 should equal -1|-1|-1\n")
	}
}

func TestVector_Cross(t *testing.T) {
	v1 := &Vector{3, 0, 2}
	v2 := &Vector{-1, 4, 2}
	result := v1.Cross(v2)
	if !result.Equals(&Vector{-8, -8, 12}) {
		t.Errorf("(3,0,2) x (-1,4,2) should be (-8,-8,12)\n")
	}
}

func TestVector_Magnitude(t *testing.T) {
	v := &Vector{3, 4, 5}
	result := v.Magnitude()
	if result < 7 || result > 7.5 {
		t.Errorf("Magnitude of (3,4,5) should be ~7.07, but got %f\n", result)
	}
}

func TestVector_Normal(t *testing.T) {
	v := &Vector{3, 4, 5}
	result := v.Normal()
	if result.X < .42 || result.X > .43 {
		t.Errorf("X component of (3,4,5) normal should be ~.424")
	}

	if result.Y < .56 || result.Y > .57 {
		t.Errorf("Y component of (3,4,5) normal should be ~.565")
	}

	if result.Z < .7 || result.Z > .71 {
		t.Errorf("Z component of (3,4,5) normal should be ~.707")
	}
}

func TestVector_Dot(t *testing.T) {
	v1 := &Vector{4, -1, 2}
	v2 := &Vector{1, 2, 4}
	result := v1.Dot(v2)
	if result != 10 {
		t.Errorf("(4,-1,2) dot (1,2,4) should be 10 but got %f\n", result)
	}
}
