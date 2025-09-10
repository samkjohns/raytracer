package raytracer

import (
	"image/color"
	"math"
)

func rgbBound(val float64) float64 {
	return min(255, max(0, val))
}

func addColors(color1, color2 color.RGBA) color.RGBA {
	return color.RGBA{
		R: uint8(rgbBound(float64(color1.R) + float64(color2.R))),
		G: uint8(rgbBound(float64(color1.G) + float64(color2.G))),
		B: uint8(rgbBound(float64(color1.B) + float64(color2.B))),
		A: uint8(rgbBound(float64(color1.A) + float64(color2.A))),
	}
}

func mixAmbient(clr color.RGBA, k *Vector) color.RGBA {
	return color.RGBA{
		R: uint8(float64(clr.R) * k.X),
		G: uint8(float64(clr.G) * k.Y),
		B: uint8(float64(clr.B) * k.Z),
		A: clr.A,
	}
}

func mixDiffuse(light *Light, rayToLight *Ray, shape *Shape, normal *Ray) color.RGBA {
	nv := rayToLight.Direction.Dot(normal.Direction)
	ip := light.Color
	kD := (*shape).DiffuseK()
	return color.RGBA{
		R: uint8(rgbBound(float64(ip.R) * kD.X * nv)),
		G: uint8(rgbBound(float64(ip.G) * kD.Y * nv)),
		B: uint8(rgbBound(float64(ip.B) * kD.Z * nv)),
		A: ip.A,
	}
}

func mixSpecular(rayToLight *Ray, rayToEye *Ray, shape *Shape, normal *Ray) color.RGBA {
	kS := (*shape).SpecularK()
	nDir := normal.Direction
	lDir := rayToLight.Direction
	dot := nDir.Dot(lDir)
	specDot := nDir.Multiply(2 * dot).Minus(lDir).Dot(rayToEye.Direction)
	spec := math.Pow(specDot, 25)
	return color.RGBA{
		R: uint8(rgbBound(spec * kS.X)),
		G: uint8(rgbBound(spec * kS.Y)),
		B: uint8(rgbBound(spec * kS.Z)),
		A: 255,
	}
}
