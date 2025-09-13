package raytracer

import (
	"fmt"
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
	if depth < 0 {
		return raytracer.Background
	}

	nearestShape, intersection := raytracer.GetNearestShape(ray)
	if nearestShape == nil {
		return raytracer.Background
	}
	//fmt.Printf("Ray (%f,%f,%f)->(%f,%f,%f) hit shape\n",
	//	ray.Origin.X, ray.Origin.Y, ray.Origin.Z,
	//	ray.Direction.X, ray.Direction.Y, ray.Direction.Z)

	clr := mixAmbient(raytracer.Ambient, (*nearestShape).AmbientK())
	normal := (*nearestShape).GetNormal(intersection)

	for _, light := range raytracer.Lights {
		rayToLight := MakeRay(intersection, light.Location)
		nearestObjFromLight, intLight := raytracer.GetNearestShape(rayToLight)
		if nearestObjFromLight == nil || intLight.Equals(intersection) {
			diffuse := mixDiffuse(light, rayToLight, nearestShape, normal)
			clr = addColors(clr, diffuse)
			spec := mixSpecular(
				rayToLight, ray.InverseWithOrigin(intersection), nearestShape, normal, 8)
			fmt.Printf("Spec color: %s\n", ColorString(&spec))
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
			ray = MakeRay(eye, &Vector{float64(j), float64(i), -eye.Z})
			//fmt.Printf("%s\n", ray.String())
			colr = raytracer.TraceRay(ray, 1)
			screen.SetRGBA(j, i, colr)
		}
	}
}
