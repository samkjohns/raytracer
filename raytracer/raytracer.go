package raytracer

import (
	"image"
	"image/color"
)

type RayTracer struct {
	background color.RGBA
	ambient    color.RGBA
	shapes     []*Shape
	lights     []*Light
}

func (raytracer *RayTracer) getNearestShape(ray *Ray) (*Shape, *Vector) {
	var closestIntersection *Vector = nil
	var hitShape *Shape = nil
	for _, shape := range raytracer.shapes {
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

func (raytracer *RayTracer) traceRay(ray *Ray, depth int) color.RGBA {
	if depth < 0 {
		return raytracer.background
	}

	nearestShape, intersection := raytracer.getNearestShape(ray)
	if nearestShape == nil {
		return raytracer.background
	}

	clr := mixAmbient(raytracer.ambient, (*nearestShape).AmbientK())
	normal := (*nearestShape).GetNormal(intersection)

	for _, light := range raytracer.lights {
		rayToLight := MakeRay(intersection, light.Location)
		nearestObjFromLight, intLight := raytracer.getNearestShape(rayToLight)
		if nearestObjFromLight == nil || intLight.Equals(intersection) {
			diffuse := mixDiffuse(light, rayToLight, nearestShape, normal)
			clr = addColors(clr, diffuse)
			spec := mixSpecular(
				rayToLight, rayToLight.InverseWithOrigin(intersection), nearestShape, normal)
			clr = addColors(clr, spec)
		}
	}

	return clr
}

func (raytracer *RayTracer) raytrace(screen *image.RGBA, eye *Vector) {
	var colr color.RGBA
	var ray *Ray
	screenDims := screen.Rect.Size()
	for i := 0; i < screenDims.Y; i++ {
		for j := 0; j < screenDims.X; j++ {
			ray = MakeRay(eye, &Vector{float64(j), float64(i), 0})
			colr = raytracer.traceRay(ray, 1)
			screen.SetRGBA(j, i, colr)
		}
	}
}
