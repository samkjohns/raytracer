package raytracer

import (
	"fmt"
	"image/color"
	"testing"
)

func clrEquals(clr, other color.RGBA) bool {
	return clr.R == other.R &&
		clr.G == other.G &&
		clr.B == other.B &&
		clr.A == other.A
}

func clrString(clr color.RGBA) string {
	return fmt.Sprintf(
		"%d,%d,%d,%d",
		clr.R, clr.G, clr.B, clr.A)
}

func TestRayTracer_TraceRay(t *testing.T) {
	sphere := Shape(MakeSphere(
		&Vector{X: 100, Y: 100, Z: 100}, 100))
	raytracer := RayTracer{
		Background: color.RGBA{0, 0, 0, 0},
		Ambient:    color.RGBA{10, 0, 0, 1},
		Shapes:     []*Shape{&sphere},
		Lights: []*Light{{
			Color:    color.RGBA{0, 10, 0, 1},
			Location: &Vector{50, 50, 0},
		}},
	}

	eye := &Vector{50, 50, 0}
	end := &Vector{50, 50, 10}
	ray := MakeRay(eye, end)
	clr := raytracer.TraceRay(ray, 1)
	expectedClr := color.RGBA{10, 10, 0, 1}
	if !clrEquals(clr, expectedClr) {
		t.Errorf("Traced ray %s that should have intersected sphere.\nGot color %s but got %s\n",
			ray.String(), clrString(clr), clrString(expectedClr))
	}
}
