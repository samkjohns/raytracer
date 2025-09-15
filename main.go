package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"samkjohns/raytracer/raytracer"
)

func saveImage(screen *image.RGBA, filename string) {
	f, err := os.Create(fmt.Sprintf("%s.png", filename))
	if err != nil {
		log.Fatal(err)
	}

	if err := png.Encode(f, screen); err != nil {
		f.Close()
		log.Fatal(err)
	}

	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
}

func main() {
	sphere := raytracer.Shape(
		raytracer.MakeSphere(&raytracer.Vector{X: 500, Y: 500, Z: 1000}, 200))
	sphere.SetSpecularK(raytracer.Vector{X: 100, Y: 100, Z: 100})

	sphere2 := raytracer.Shape(
		raytracer.MakeSphere(&raytracer.Vector{X: 100, Y: 500, Z: 1000}, 200))
	sphere2.SetSpecularK(raytracer.Vector{X: 100, Y: 100, Z: 100})

	rt := raytracer.RayTracer{
		Background: color.RGBA{
			R: 0,
			G: 0,
			B: 0,
			A: 255,
		},
		Ambient: color.RGBA{
			R: 5,
			G: 5,
			B: 5,
			A: 255,
		},
		Shapes: []*raytracer.Shape{&sphere, &sphere2},
		Lights: []*raytracer.Light{{
			Color:    color.RGBA{R: 100, G: 100, B: 0, A: 255},
			Location: &raytracer.Vector{X: 0, Y: 0, Z: -1000},
		}},
	}

	screen2 := image.NewRGBA(image.Rect(0, 0, 1000, 1000))
	rt.Lights[0] = &raytracer.Light{
		Color:    color.RGBA{R: 200, G: 200, B: 200, A: 255},
		Location: &raytracer.Vector{X: -400, Y: -400, Z: -200},
	}
	rt.RayTrace(screen2, &raytracer.Vector{
		X: 500, Y: 500, Z: -500,
	})
	saveImage(screen2, "img2")
}
