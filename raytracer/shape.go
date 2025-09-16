package raytracer

import (
	"math"
)

type Shape interface {
	AmbientK() Vector
	SetAmbient(Vector)
	DiffuseK() Vector
	SetDiffuseK(Vector)
	SpecularK() Vector
	SetSpecularK(Vector)
	Intersect(*Ray) *Vector
	GetNormal(*Vector) *Ray
}

type Sphere struct {
	Center  *Vector
	Radius  float64
	indices []int
	kA      Vector
	kD      Vector
	kS      Vector
}

func MakeSphere(center *Vector, radius float64) *Sphere {
	return &Sphere{
		Center:  center,
		Radius:  radius,
		indices: []int{},
		kA:      Vector{1, 1, 1},
		kD:      Vector{1, 1, 1},
		kS:      Vector{1, 1, 1},
	}
}

func (s *Sphere) AmbientK() Vector {
	return s.kA
}

func (s *Sphere) SetAmbient(vector Vector) {
	s.kA = vector
}

func (s *Sphere) DiffuseK() Vector {
	return s.kD
}

func (s *Sphere) SetDiffuseK(vector Vector) {
	s.kD = vector
}

func (s *Sphere) SpecularK() Vector {
	return s.kS
}

func (s *Sphere) SetSpecularK(vector Vector) {
	s.kS = vector
}

func (s *Sphere) GetNormal(intersection *Vector) *Ray {
	return MakeRay(s.Center, intersection)
}

func (s *Sphere) Intersect(ray *Ray) *Vector {
	L := s.Center.Minus(ray.Origin)
	tca := L.Dot(ray.Direction)
	d2 := L.Dot(L) - tca*tca
	r2 := s.Radius * s.Radius
	if d2 > r2 {
		return nil
	}

	thc := math.Sqrt(r2 - d2)
	t0 := tca - thc
	t1 := tca + thc

	if t0 > .001 {
		return ray.Origin.Plus(ray.Direction.Multiply(t0))
	}
	if t1 > .001 {
		return ray.Origin.Plus(ray.Direction.Multiply(t1))
	}

	return nil
}
