package raytracer

import "math"

type Vector struct {
	X float64
	Y float64
	Z float64
}

func (vector *Vector) Equals(other *Vector) bool {
	return vector.X == other.X && vector.Y == other.Y && vector.Z == other.Z
}

func (vector *Vector) Minus(other *Vector) *Vector {
	return &Vector{
		X: vector.X - other.X,
		Y: vector.Y - other.Y,
		Z: vector.Z - other.Z,
	}
}

func (vector *Vector) Plus(other *Vector) *Vector {
	return &Vector{
		X: vector.X + other.X,
		Y: vector.Y + other.Y,
		Z: vector.Z + other.Z,
	}
}

func (vector *Vector) Multiply(m float64) *Vector {
	return &Vector{
		X: vector.X * m,
		Y: vector.Y * m,
		Z: vector.Z * m,
	}
}

func (vector *Vector) Cross(other *Vector) *Vector {
	return &Vector{
		X: (vector.Y * other.Z) - (vector.Z * other.Y),
		//Y: -1 * ((vector.X * other.Z) - (vector.Z * other.X)),
		Y: (vector.Z * other.X) - (vector.X * other.Z),
		Z: (vector.X * other.Y) - (other.Y * vector.X),
	}
}

func (vector *Vector) Magnitude() float64 {
	xComponent := math.Pow(vector.X, 2)
	yComponent := math.Pow(vector.Y, 2)
	zComponent := math.Pow(vector.Z, 2)
	return math.Sqrt(xComponent + yComponent + zComponent)
}

func (vector *Vector) Normal() *Vector {
	mag := vector.Magnitude()
	return &Vector{
		X: vector.X / mag,
		Y: vector.Y / mag,
		Z: vector.Z / mag,
	}
}

func (vector *Vector) Dot(other *Vector) float64 {
	return (vector.X * other.X) +
		(vector.Y * other.Y) +
		(vector.Z * other.Z)
}
