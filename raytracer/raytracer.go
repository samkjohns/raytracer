package raytracer

import (
	"image"
	"image/color"
)

type RayTracer struct {
	Background color.RGBA
	Ambient    color.RGBA
	Shapes     []*Shape
	Lights     []*Light
}

func (raytracer RayTracer) GetNearestShape(ray *Ray) (*Shape, *Vector) {
	var closestIntersection *Vector = nil
	var hitShape *Shape = nil
	for _, shape := range raytracer.Shapes {
		intersection := (*shape).Intersect(ray)
		if intersection == nil {
			continue
		}

		if closestIntersection == nil || intersection.Z < closestIntersection.Z {
			closestIntersection = intersection
			hitShape = shape
		}
	}

	return hitShape, closestIntersection
}

func (raytracer RayTracer) TraceRay(ray *Ray, depth int) color.RGBA {
	if depth > 2 {
		return raytracer.Background
	}

	nearestShape, intersection := raytracer.GetNearestShape(ray)
	if nearestShape == nil {
		return raytracer.Background
	}

	clr := mixAmbient(raytracer.Ambient, (*nearestShape).AmbientK())
	normal := (*nearestShape).GetNormal(intersection)

	reflectRay := ray.Reflect(intersection, normal.Direction)
	reflectClr := multColor(raytracer.TraceRay(reflectRay, depth+1), .1)
	clr = addColors(clr, reflectClr)

	refractRay := ray.Refract(intersection, normal.Direction, 1, 1)
	refractClr := multColor(raytracer.TraceRay(refractRay, depth+1), .1)
	clr = addColors(clr, refractClr)

	for _, light := range raytracer.Lights {
		rayToLight := MakeRay(intersection, light.Location)
		nearestObjFromLight, intLight := raytracer.GetNearestShape(rayToLight)
		if nearestObjFromLight == nil || intLight.Equals(intersection) {
			diffuse := mixDiffuse(light, rayToLight, nearestShape, normal)
			clr = addColors(clr, diffuse)
			spec := mixSpecular(
				rayToLight, ray.InverseWithOrigin(intersection), nearestShape, normal, 200)
			clr = addColors(clr, spec)
		}
	}

	return clr
}

func (raytracer RayTracer) RayTrace(screen *image.RGBA, eye *Vector) {
	var colr color.RGBA
	var ray *Ray
	screenDims := screen.Rect.Size()
	for i := 0; i < screenDims.Y; i++ {
		for j := 0; j < screenDims.X; j++ {
			ray = MakeRay(eye, &Vector{
				X: float64(j),
				Y: float64(i),
				Z: -eye.Z,
			})
			colr = raytracer.TraceRay(ray, 1)
			screen.SetRGBA(j, i, colr)
		}
	}
}
