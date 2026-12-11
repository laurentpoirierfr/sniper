package rendu

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"sync"

	"github.com/laurentpoirierfr/sniper/internal/rendu/modeles"
)

// carte : une carte de 512 × 512 mailles de 20 m, centrée sur le stand,
// la ligne i au nord (x) de la ligne i−1, la colonne j à l'est (z) de la
// colonne j−1. Valeurs entre 0 et 1.
type carte struct {
	n int
	v []float64
}

const mailleCarte = 20.0

// lireCarte décode une carte en niveaux de gris, sur 8 ou 16 bits.
func lireCarte(nom string) *carte {
	b, err := modeles.Fichiers.ReadFile(nom)
	if err != nil {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	r := img.Bounds()
	if r.Dx() != r.Dy() {
		return nil
	}
	c := &carte{n: r.Dx(), v: make([]float64, r.Dx()*r.Dy())}
	for i := range c.n {
		for j := range c.n {
			var g uint32
			switch m := img.(type) {
			case *image.Gray16:
				g = uint32(m.Gray16At(r.Min.X+j, r.Min.Y+i).Y)
			default:
				g, _, _, _ = img.At(r.Min.X+j, r.Min.Y+i).RGBA()
			}
			c.v[i*c.n+j] = float64(g) / 0xffff
		}
	}
	return c
}

// en renvoie la valeur au point (x, z), interpolée ; au-delà des bords,
// celle du bord.
func (c *carte) en(x, z float64) float64 {
	demi := mailleCarte * float64(c.n) / 2
	fi := math.Max(0, math.Min(float64(c.n-1)-1e-9, (x+demi)/mailleCarte-0.5))
	fj := math.Max(0, math.Min(float64(c.n-1)-1e-9, (z+demi)/mailleCarte-0.5))
	i, j := int(fi), int(fj)
	u, v := fi-float64(i), fj-float64(j)
	k := i*c.n + j
	i1, j1 := min(i+1, c.n-1)-i, min(j+1, c.n-1)-j
	a, b := c.v[k], c.v[k+i1*c.n]
	d, e := c.v[k+j1], c.v[k+i1*c.n+j1]
	return (a*(1-u)+b*u)*(1-v) + (d*(1-u)+e*u)*v
}

// Les cartes des montagnes, faites par blender/montagnes.py : le relief
// érodé, et les éboulis que l'eau a déposés.
var (
	cartesMontagnes sync.Once
	reliefFond      *carte
	eboulisFond     *carte
)

func cartes() (relief, eboulis *carte) {
	cartesMontagnes.Do(func() {
		reliefFond, eboulisFond = lireCarte("montagnes.png"), lireCarte("eboulis.png")
		if reliefFond == nil || eboulisFond == nil {
			reliefFond, eboulisFond = nil, nil
		}
	})
	return reliefFond, eboulisFond
}
