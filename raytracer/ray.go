package raytracer

import (
	"fmt"
	"math"
)

type Ray struct {
	Origin    *Vector
	Direction *Vector
	End       *Vector
}

func MakeRay(origin *Vector, end *Vector) *Ray {
	return &Ray{
		Origin:    origin,
		End:       end,
		Direction: end.Minus(origin).Normal(),
	}
}

func CastRay(origin *Vector, dir *Vector) *Ray {
	return &Ray{
		Origin:    origin,
		Direction: dir,
		End:       origin.Plus(dir),
	}
}

func (ray Ray) Inverse() *Ray {
	return MakeRay(ray.End, ray.Origin)
}

func (ray Ray) InverseWithOrigin(newOrigin *Vector) *Ray {
	r := MakeRay(ray.End, ray.Origin)
	r.Origin = newOrigin
	return r
}

func (ray Ray) GoDistance(distance float64) *Vector {
	return ray.Origin.Plus(ray.Direction.Multiply(distance))
}

func (ray Ray) Reflect(pt, normal *Vector) *Ray {
	dot := ray.Direction.Dot(normal)
	reflV := ray.Direction.Minus(normal.Multiply(2 * dot))
	return MakeRay(pt, reflV)
}

func (ray Ray) Refract(pt, normal *Vector, etaT, etaI float64) *Ray {
	cosi := math.Max(-1, math.Min(1, pt.Dot(normal)))
	if cosi < 0 {
		return ray.Refract(pt, normal.Multiply(-1), etaI, etaT) // if the ray comes from the inside the object, swap the air and the media
	}

	eta := etaI / etaT
	k := 1 - eta*eta*(1-cosi*cosi)
	if k < 0 {
		return nil
	}

	nTerm := normal.Multiply(eta*cosi - math.Sqrt(k))
	refrV := pt.Multiply(eta).Plus(nTerm)
	return CastRay(pt, refrV)
}

func (ray Ray) String() string {
	return fmt.Sprintf("%s --%s--> %s",
		ray.Origin.String(),
		ray.Direction.String(),
		ray.End.String())
}
