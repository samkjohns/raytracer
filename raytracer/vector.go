package raytracer

import (
	"fmt"
	"math"
)

type Vector struct {
	X float64
	Y float64
	Z float64
}

func (vector Vector) Equals(other *Vector) bool {
	return vector.X == other.X && vector.Y == other.Y && vector.Z == other.Z
}

func (vector Vector) FuzzyEquals(other *Vector) bool {
	return fuzzyEquals(vector.X, other.X) &&
		fuzzyEquals(vector.Y, other.Y) &&
		fuzzyEquals(vector.Z, other.Z)
}

func (vector Vector) Minus(other *Vector) *Vector {
	return &Vector{
		X: vector.X - other.X,
		Y: vector.Y - other.Y,
		Z: vector.Z - other.Z,
	}
}

func (vector Vector) Plus(other *Vector) *Vector {
	return &Vector{
		X: vector.X + other.X,
		Y: vector.Y + other.Y,
		Z: vector.Z + other.Z,
	}
}

func (vector Vector) Multiply(m float64) *Vector {
	return &Vector{
		X: vector.X * m,
		Y: vector.Y * m,
		Z: vector.Z * m,
	}
}

func (a Vector) Cross(b *Vector) *Vector {
	a1, a2, a3 := a.X, a.Y, a.Z
	b1, b2, b3 := b.X, b.Y, b.Z
	return &Vector{
		X: (a2 * b3) - (a3 * b2),
		Y: (a3 * b1) - (a1 * b3),
		Z: (a1 * b2) - (a2 * b1),
	}
}

func (vector Vector) Magnitude() float64 {
	xComponent := math.Pow(vector.X, 2)
	yComponent := math.Pow(vector.Y, 2)
	zComponent := math.Pow(vector.Z, 2)
	return math.Sqrt(xComponent + yComponent + zComponent)
}

func (vector Vector) Normal() *Vector {
	return vector.Multiply(1.0 / vector.Magnitude())
}

func (vector Vector) Dot(other *Vector) float64 {
	return (vector.X * other.X) +
		(vector.Y * other.Y) +
		(vector.Z * other.Z)
}

func (vector Vector) String() string {
	return fmt.Sprintf("(%f, %f, %f)", vector.X, vector.Y, vector.Z)
}

func fuzzyEquals(v1, v2 float64) bool {
	return math.Abs(v1-v2) < 1e-6
}
