package raytracer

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

func (ray *Ray) Inverse() *Ray {
	return MakeRay(ray.End, ray.Origin)
}

func (ray *Ray) InverseWithOrigin(newOrigin *Vector) *Ray {
	r := MakeRay(ray.End, ray.Origin)
	r.Origin = newOrigin
	return r
}
