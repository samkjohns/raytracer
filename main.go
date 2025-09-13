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
		raytracer.MakeSphere(&raytracer.Vector{X: 500, Y: 500, Z: 200}, 199))
	sphere.SetSpecularK(raytracer.Vector{X: 100, Y: 100, Z: 100})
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
		Shapes: []*raytracer.Shape{&sphere},
		Lights: []*raytracer.Light{{
			Color:    color.RGBA{R: 100, G: 100, B: 100, A: 255},
			Location: &raytracer.Vector{X: 250, Y: 250, Z: -500},
		}},
	}
	screen1 := image.NewRGBA(image.Rect(0, 0, 1000, 1000))
	rt.RayTrace(screen1, &raytracer.Vector{
		X: 500, Y: 500, Z: -100,
	})
	saveImage(screen1, "img1")

	screen2 := image.NewRGBA(image.Rect(0, 0, 1000, 1000))
	rt.Lights[0] = &raytracer.Light{
		Color:    color.RGBA{R: 100, G: 100, B: 100, A: 255},
		Location: &raytracer.Vector{X: 250, Y: 250, Z: -100},
	}
	rt.RayTrace(screen2, &raytracer.Vector{
		X: 500, Y: 500, Z: -100,
	})
	saveImage(screen2, "img2")
}
