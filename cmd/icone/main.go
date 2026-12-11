// Commande icone : dessine l'icône du jeu, internal/rendu/icone.png. La
// couverture de cuir du carnet, et dessus la vue d'une lunette : la vallée,
// une plaque d'acier peinte et le réticule.
//
//	go run ./cmd/icone
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

const (
	taille = 256
	ech    = 4 // sous-échantillons par côté de pixel, pour lisser les bords
)

type rgba struct{ r, g, b, a float64 }

func (c rgba) sur(f rgba) rgba { // c posé sur f
	a := c.a + f.a*(1-c.a)
	if a == 0 {
		return rgba{}
	}
	m := func(x, y float64) float64 { return (x*c.a + y*f.a*(1-c.a)) / a }
	return rgba{m(c.r, f.r), m(c.g, f.g), m(c.b, f.b), a}
}

func melange(a, b rgba, t float64) rgba {
	t = math.Max(0, math.Min(1, t))
	return rgba{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t, a.a + (b.a-a.a)*t}
}

func hexa(r, g, b int) rgba { return rgba{float64(r) / 255, float64(g) / 255, float64(b) / 255, 1} }

// echantillon renvoie la couleur au point (x, y), en pixels, depuis le coin
// haut gauche.
func echantillon(x, y float64) rgba {
	c := rgba{}
	cx, cy := float64(taille)/2, float64(taille)/2

	// La couverture : un carré arrondi en cuir, une couture en pointillés.
	m, r := 8.0, 36.0
	dx := math.Max(math.Abs(x-cx)-(cx-m-r), 0)
	dy := math.Max(math.Abs(y-cy)-(cy-m-r), 0)
	bord := math.Hypot(dx, dy) - r
	if bord > 0 {
		return c
	}
	grain := 0.04 * math.Sin(x*0.9+math.Sin(y*0.37)*3) * math.Sin(y*1.1+math.Sin(x*0.29)*2)
	cuir := melange(hexa(92, 58, 34), hexa(58, 36, 22), math.Hypot(x-cx, y-cy)/170+grain)
	c = cuir
	if bord > -16 && bord < -12 {
		if int(math.Floor((math.Abs(x-cx)+math.Abs(y-cy))/7))%2 == 0 {
			c = hexa(196, 160, 104).sur(c)
		}
	}

	// La lunette : le tube noir et, dedans, la vallée.
	d := math.Hypot(x-cx, y-cy)
	R := 88.0
	if d < R+12 {
		c = melange(hexa(30, 30, 32), hexa(12, 12, 13), (d-R)/12)
	}
	if d < R {
		horizon := cy + 14
		switch {
		case y < horizon-30+12*math.Sin(x*0.05): // les montagnes au loin
			c = melange(hexa(132, 170, 206), hexa(196, 214, 228), (y-(cy-R))/R)
		case y < horizon:
			c = melange(hexa(150, 140, 128), hexa(176, 156, 120), (y-(horizon-30))/30)
		default:
			c = melange(hexa(196, 164, 112), hexa(150, 118, 74), (y-horizon)/(R-14))
		}
		// Le vignettage du bord de la lunette.
		c = melange(c, hexa(10, 10, 10), math.Pow(d/R, 6)*0.8)

		// La plaque : face blanche cerclée de noir, sur son portique.
		px, py, pr := cx+4, cy+6, 15.0
		if math.Abs(x-px) < 26 && math.Abs(y-(py-pr-4)) < 1.6 || (math.Abs(x-(px-24)) < 1.6 || math.Abs(x-(px+24)) < 1.6) && y > py-pr-4 && y < horizon+26 {
			c = hexa(104, 76, 46)
		}
		if dp := math.Hypot(x-px, y-py); dp < pr {
			c = hexa(24, 24, 26)
			if dp < pr*0.8 {
				c = hexa(240, 238, 230)
			}
		}

		// Le réticule : la croix fine, des graduations, le point rouge.
		fin := 1.3
		if math.Abs(x-cx) < fin/2 || math.Abs(y-cy) < fin/2 {
			c = hexa(14, 14, 14)
		}
		for k := -4; k <= 4; k++ {
			if k == 0 {
				continue
			}
			g := float64(k) * 18
			if math.Abs(x-cx-g) < 1.6 && math.Abs(y-cy) < 5 || math.Abs(y-cy-g) < 1.6 && math.Abs(x-cx) < 5 {
				c = hexa(14, 14, 14)
			}
		}
		if math.Hypot(x-cx, y-cy) < 3.2 {
			c = hexa(220, 40, 30)
		}
	}
	return c
}

func main() {
	img := image.NewNRGBA(image.Rect(0, 0, taille, taille))
	for py := range taille {
		for px := range taille {
			var s rgba
			for j := range ech {
				for i := range ech {
					e := echantillon(float64(px)+(float64(i)+0.5)/ech, float64(py)+(float64(j)+0.5)/ech)
					s.r += e.r * e.a
					s.g += e.g * e.a
					s.b += e.b * e.a
					s.a += e.a
				}
			}
			n := float64(ech * ech)
			a := s.a / n
			if a > 0 {
				s.r, s.g, s.b = s.r/s.a, s.g/s.a, s.b/s.a
			}
			octet := func(v float64) uint8 { return uint8(math.Round(255 * math.Max(0, math.Min(1, v)))) }
			img.SetNRGBA(px, py, color.NRGBA{octet(s.r), octet(s.g), octet(s.b), octet(a)})
		}
	}
	f, err := os.Create("internal/rendu/icone.png")
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
}
