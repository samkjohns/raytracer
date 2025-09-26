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
	GetReflectiveness() float64
	GetRefractiveness() float64
	GetEtaI() float64
	GetEtaT() float64
	Intersect(*Ray) *Vector
	GetNormal(*Vector) *Ray
	String() string
}

type colorConstants struct {
	kA             Vector
	kD             Vector
	kS             Vector
	reflectiveness float64
	refractiveness float64
	etaI           float64
	etaT           float64
}

func makeConstants() colorConstants {
	return colorConstants{
		kA:             Vector{1, 1, 1},
		kD:             Vector{1, 1, 1},
		kS:             Vector{1, 1, 1},
		reflectiveness: 0.1,
		refractiveness: 0.1,
		etaI:           1.0,
		etaT:           1.0,
	}
}

type Sphere struct {
	Center *Vector
	Radius float64
	k      colorConstants
}

func (s *Sphere) GetEtaT() float64 {
	return s.k.etaT
}

func (s *Sphere) GetEtaI() float64 {
	return s.k.etaI
}

func (s *Sphere) GetRefractiveness() float64 {
	return s.k.refractiveness
}

func (s *Sphere) GetReflectiveness() float64 {
	return s.k.reflectiveness
}

func MakeSphere(center *Vector, radius float64) *Sphere {
	return &Sphere{
		Center: center,
		Radius: radius,
		k:      makeConstants(),
	}
}

func (s *Sphere) AmbientK() Vector {
	return s.k.kA
}

func (s *Sphere) SetAmbient(vector Vector) {
	s.k.kA = vector
}

func (s *Sphere) DiffuseK() Vector {
	return s.k.kD
}

func (s *Sphere) SetDiffuseK(vector Vector) {
	s.k.kD = vector
}

func (s *Sphere) SpecularK() Vector {
	return s.k.kS
}

func (s *Sphere) SetSpecularK(vector Vector) {
	s.k.kS = vector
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

func (s *Sphere) String() string {
	return fmt.Sprintf("Sphere: %s -> %f", s.Center.String(), s.Radius)
}

type Triangle struct {
	p0     *Vector
	p1     *Vector
	p2     *Vector
	normal *Vector
	k      colorConstants
}

func (t *Triangle) GetEtaT() float64 {
	return t.k.etaT
}

func (t *Triangle) GetEtaI() float64 {
	return t.k.etaI
}

func (t *Triangle) GetRefractiveness() float64 {
	return t.k.refractiveness
}

func (t *Triangle) GetReflectiveness() float64 {
	return t.k.reflectiveness
}

func MakeTriangle(p0, p1, p2 *Vector) *Triangle {
	return &Triangle{
		p0: p0,
		p1: p1,
		p2: p2,
		k:  makeConstants(),
	}
}

func (t *Triangle) getNormal() *Vector {
	if t.normal == nil {
		p0p1 := t.p0.Minus(t.p1)
		p0p2 := t.p0.Minus(t.p2)
		t.normal = p0p1.Cross(p0p2).Normal()
	}
	return t.normal
}

func (t *Triangle) AmbientK() Vector {
	return t.k.kA
}

func (t *Triangle) SetAmbient(vector Vector) {
	t.k.kA = vector
}

func (t *Triangle) DiffuseK() Vector {
	return t.k.kD
}

func (t *Triangle) SetDiffuseK(vector Vector) {
	t.k.kD = vector
}

func (t *Triangle) SpecularK() Vector {
	return t.k.kS
}

func (t *Triangle) SetSpecularK(vector Vector) {
	t.k.kS = vector
}

func (t *Triangle) Intersect(ray *Ray) *Vector {
	n := t.getNormal()
	denom := n.Dot(ray.Direction)
	if math.Abs(denom) <= 1e-6 {
		return nil
	}

	d := -n.Dot(t.p1)

	tt := -(n.Dot(ray.Origin) + d) / denom

	if tt < 0 {
		return nil // triangle is behind ray
	}

	// plane intersection point
	i := ray.Origin.Plus(ray.Direction.Multiply(tt))

	// test if p is inside or outside triangle (inside-out test)
	p0p1 := t.p1.Minus(t.p0)
	p0i := i.Minus(t.p0)
	ne := p0p1.Cross(p0i)
	if n.Dot(ne) < 0 {
		return nil
	}

	p2p1 := t.p2.Minus(t.p1)
	p1i := i.Minus(t.p1)
	ne = p2p1.Cross(p1i)
	if n.Dot(ne) < 0 {
		return nil
	}

	p2p0 := t.p0.Minus(t.p2)
	p2i := i.Minus(t.p2)
	ne = p2p0.Cross(p2i)
	if n.Dot(ne) < 0 {
		return nil
	}

	return i
}

func (t *Triangle) GetNormal(vector *Vector) *Ray {
	return CastRay(vector, t.getNormal())
}

func (t *Triangle) String() string {
	return fmt.Sprintf("Triangle: %s, %s, %s",
		t.p0.String(), t.p1.String(), t.p2.String())
}
