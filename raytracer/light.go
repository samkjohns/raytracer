package raytracer

import "image/color"

type Light struct {
	Color    color.RGBA
	Location *Vector
}
