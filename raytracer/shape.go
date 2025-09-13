package raytracer

import (
	"fmt"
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
	fmt.Printf("Hi\n")
	s.kS = vector
	fmt.Printf("%s\n", s.kS.String())
}

func (s *Sphere) Intersect(ray *Ray) *Vector {
	tP := s.getT(ray)
	if tP == nil {
		return nil
	}

	t := *tP
	o := ray.Origin
	d := ray.Direction
	nt := t - .1
	return &Vector{
		X: o.X + (d.X * nt),
		Y: o.Y + (d.Y * nt),
		Z: o.Z + (d.Z * nt),
	}
}

func (s *Sphere) GetNormal(intersection *Vector) *Ray {
	r := MakeRay(s.Center, intersection)
	r.Origin = intersection
	return r
}

func (s *Sphere) getT(ray *Ray) *float64 {
	origin := ray.Origin
	nDir := ray.Direction
	center := s.Center

	xB := nDir.X * (origin.X - center.X)
	yB := nDir.Y * (origin.Y - center.Y)
	zB := nDir.Z * (origin.Z - center.Z)
	b := 2 * (xB + yB + zB)

	xC := math.Pow(origin.X-center.X, 2)
	yC := math.Pow(origin.Y-center.Y, 2)
	zC := math.Pow(origin.Z-center.Z, 2)
	c := xC + yC + zC - math.Pow(s.Radius, 2)

	disc := math.Pow(b, 2) - (4 * c)
	if disc < 0 {
		return nil
	}

	disc = math.Sqrt(disc)
	t0 := (-b - disc) / 2
	t1 := (-b + disc) / 2

	if t0 > t1 {
		tmp := t0
		t0 = t1
		t1 = tmp
	}

	if t1 < 0 {
		return nil
	}

	if t0 < 0 {
		return &t1
	}

	return &t0
}
