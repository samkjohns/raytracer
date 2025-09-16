package raytracer

import (
	"fmt"
	"image/color"
	"math"
)

func rgbBound(val float64) float64 {
	return min(255, max(0, val))
}

func ColorString(clr *color.RGBA) string {
	return fmt.Sprintf("%d,%d,%d,%d", clr.R, clr.G, clr.B, clr.A)
}

func addColors(color1, color2 color.RGBA) color.RGBA {
	return color.RGBA{
		R: uint8(rgbBound(float64(color1.R) + float64(color2.R))),
		G: uint8(rgbBound(float64(color1.G) + float64(color2.G))),
		B: uint8(rgbBound(float64(color1.B) + float64(color2.B))),
		A: uint8(rgbBound(float64(color1.A) + float64(color2.A))),
	}
}

func multColor(clr color.RGBA, m float64) color.RGBA {
	return color.RGBA{
		R: uint8(rgbBound(float64(clr.R) * m)),
		G: uint8(rgbBound(float64(clr.G) * m)),
		B: uint8(rgbBound(float64(clr.B) * m)),
		A: clr.A,
	}
}

func mixAmbient(clr color.RGBA, k Vector) color.RGBA {
	return color.RGBA{
		R: uint8(float64(clr.R) * k.X),
		G: uint8(float64(clr.G) * k.Y),
		B: uint8(float64(clr.B) * k.Z),
		A: 255,
	}
}

func mixDiffuse(light *Light, rayToLight *Ray, shape *Shape, normal *Ray) color.RGBA {
	intensity := rayToLight.Direction.Dot(normal.Direction)
	ip := light.Color
	kD := (*shape).DiffuseK()
	return color.RGBA{
		R: uint8(rgbBound(float64(ip.R) * kD.X * intensity)),
		G: uint8(rgbBound(float64(ip.G) * kD.Y * intensity)),
		B: uint8(rgbBound(float64(ip.B) * kD.Z * intensity)),
		A: 255,
	}
}

func mixSpecular(
	rayToLight *Ray,
	rayToEye *Ray,
	shape *Shape,
	normal *Ray,
	specExponent float64) color.RGBA {

	kS := (*shape).SpecularK()
	n := normal.Direction
	nLightDir := rayToLight.Direction.Multiply(-1)
	reflNL := nLightDir.Minus(n.Multiply(2 * nLightDir.Dot(n)))
	specDot := reflNL.Multiply(-1).Dot(rayToEye.Direction)
	spec := math.Pow(specDot, specExponent)

	return color.RGBA{
		R: uint8(rgbBound(spec * kS.X)),
		G: uint8(rgbBound(spec * kS.Y)),
		B: uint8(rgbBound(spec * kS.Z)),
		A: 255,
	}
}
