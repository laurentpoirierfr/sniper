package modeles

import (
	"bytes"
	"image/jpeg"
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
