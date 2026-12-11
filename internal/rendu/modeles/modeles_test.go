package modeles

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

// Les panoramas du ciel vont de l'horizon au zénith sur tout le tour :
// quatre fois plus larges que hauts. Le beau temps a un horizon clair,
// pas brûlé, qui se fond dans la brume, et un zénith bleu.
func TestPanoramas(t *testing.T) {
	for _, nom := range []string{"ciel-clair.jpg", "ciel-couvert.jpg"} {
		b, err := Fichiers.ReadFile(nom)
		if err != nil {
			t.Fatal(err)
		}
		img, err := jpeg.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s : %v", nom, err)
		}
		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		if w != 4*h {
			t.Errorf("%s : %d×%d", nom, w, h)
		}
		if nom != "ciel-clair.jpg" {
			continue
		}
		r, _, bl, _ := img.At(w/2, h-3).RGBA()
		if r>>8 < 150 || r>>8 > 235 {
			t.Errorf("horizon au nord : rouge %d", r>>8)
		}
		zr, _, zb, _ := img.At(w/2, 1).RGBA()
		if zb <= zr || zb >= bl {
			t.Errorf("zénith (r %d, b %d) : ni bleu ni plus sombre que l'horizon (b %d)", zr>>8, zb>>8, bl>>8)
		}
	}
}

// Les cartes des montagnes : 512 × 512, le relief sur 16 bits de 0 à 1
// (tout le dénivelé est employé), les éboulis sur 8 bits.
func TestCartesMontagnes(t *testing.T) {
	for _, c := range []struct {
		nom        string
		profondeur int
	}{{"montagnes.png", 16}, {"eboulis.png", 8}} {
		b, err := Fichiers.ReadFile(c.nom)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s : %v", c.nom, err)
		}
		r := img.Bounds()
		if r.Dx() != 512 || r.Dy() != 512 {
			t.Errorf("%s : %v", c.nom, r)
		}
		var mini, maxi uint32 = 0xffff, 0
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				g, _, _, _ := img.At(x, y).RGBA()
				mini, maxi = min(mini, g), max(maxi, g)
			}
		}
		if mini != 0 || maxi != 0xffff {
			t.Errorf("%s : de %d à %d", c.nom, mini, maxi)
		}
		if _, ok := img.(*image.Gray16); ok != (c.profondeur == 16) {
			t.Errorf("%s : %T", c.nom, img)
		}
	}
}
