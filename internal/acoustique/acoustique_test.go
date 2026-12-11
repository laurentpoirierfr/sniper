package acoustique

import (
	"math"
	"testing"
)

const f = 44100

var (
	lr22   = Tir{MasseG: 2.59, VitesseMS: 330, VitesseSon: 340}
	win308 = Tir{MasseG: 11.34, VitesseMS: 790, VitesseSon: 340}
	bmg50  = Tir{MasseG: 48.6, VitesseMS: 860, VitesseSon: 340}
	vss    = Tir{MasseG: 16.2, VitesseMS: 290, VitesseSon: 340, Silencieux: true}
)

// energieApres renvoie l'énergie du signal après t secondes.
func energieApres(s []float64, t float64) float64 {
	e := 0.0
	for _, v := range s[int(t*f):] {
		e += v * v
	}
	return e
}

// Plus la cartouche est puissante, plus le coup est fort et plus il dure ;
// le silencieux l'étouffe ; seule une balle plus rapide que le son claque.
func TestDetonations(t *testing.T) {
	if !(lr22.Volume() < win308.Volume() && win308.Volume() < bmg50.Volume()) {
		t.Errorf("volumes : .22 %.2f, .308 %.2f, .50 %.2f", lr22.Volume(), win308.Volume(), bmg50.Volume())
	}
	if vss.Volume() > 0.5*lr22.Volume()+0.1 || vss.Volume() >= win308.Volume()/2 {
		t.Errorf("VSS silencieuse : %.2f", vss.Volume())
	}
	if lr22.Supersonique() || vss.Supersonique() || !win308.Supersonique() {
		t.Error("claquement supersonique mal attribué")
	}
	a, b := Detonation(lr22, Lieu{}, f), Detonation(bmg50, Lieu{}, f)
	if len(b) <= 2*len(a) {
		t.Errorf("la .50 (%d échantillons) devrait durer bien plus que la .22 (%d)", len(b), len(a))
	}
	// La part du grondement, après 50 ms, est plus grande pour la .50.
	if energieApres(b, 0.05)/energieApres(b, 0) <= energieApres(a, 0.05)/energieApres(a, 0) {
		t.Error("la .50 ne gronde pas plus longtemps que la .22")
	}
	for _, s := range [][]float64{a, b, Detonation(vss, Lieu{}, f)} {
		m := 0.0
		for _, v := range s {
			if math.IsNaN(v) {
				t.Fatal("NaN")
			}
			m = math.Max(m, math.Abs(v))
		}
		if math.Abs(m-1) > 1e-9 {
			t.Errorf("crête %.3f", m)
		}
	}
	// Le même coup donne le même son.
	c := Detonation(bmg50, Lieu{}, f)
	for i := range b {
		if b[i] != c[i] {
			t.Fatal("son différent d'une fois à l'autre")
		}
	}
}

// Un écho arrive à son retard : avant, le silence ; à l'heure, un coup.
func TestEcho(t *testing.T) {
	l := Lieu{Reflets: []Reflet{{Retard: 1.2, Gain: 0.15, Sourd: 0.3}}}
	s := Detonation(win308, l, f)
	if len(s) < int(1.3*f) {
		t.Fatalf("trop court : %d", len(s))
	}
	avant, pendant := 0.0, 0.0
	for _, v := range s[int(1.1*f):int(1.2*f)] {
		avant += v * v
	}
	for _, v := range s[int(1.2*f):int(1.3*f)] {
		pendant += v * v
	}
	if pendant < 20*avant || pendant == 0 {
		t.Errorf("écho : %.4g avant, %.4g pendant", avant, pendant)
	}
}

func TestGarder(t *testing.T) {
	r := Garder([]Reflet{{0.5, 0.06, 0}, {0.51, 0.06, 1}, {0.2, 0.3, 0}, {2, 0.05, 1}, {1, 0.02, 0}}, 3)
	if len(r) != 3 || r[0].Retard != 0.2 || math.Abs(r[1].Gain-0.12) > 1e-9 || math.Abs(r[1].Sourd-0.5) > 1e-9 || r[2].Retard != 2 {
		t.Errorf("%+v", r)
	}
}
