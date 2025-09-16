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
		raytracer.MakeSphere(&raytracer.Vector{X: 400, Y: 500, Z: 700}, 50))
	sphere2.SetSpecularK(raytracer.Vector{X: 10, Y: 10, Z: 10})
	sphere2.SetAmbient(raytracer.Vector{X: 0, Y: 0, Z: 1})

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
			Color:    color.RGBA{R: 100, G: 100, B: 100, A: 255},
			Location: &raytracer.Vector{X: 0, Y: 0, Z: -1000},
		}, {
			Color:    color.RGBA{R: 50, G: 50, B: 50, A: 255},
			Location: &raytracer.Vector{X: 1000, Y: 1000, Z: 0},
		}},
	}

	screen2 := image.NewRGBA(image.Rect(0, 0, 1000, 1000))
	rt.RayTrace(screen2, &raytracer.Vector{
		X: 500, Y: 500, Z: -500,
	})
	saveImage(screen2, "img2")
}
