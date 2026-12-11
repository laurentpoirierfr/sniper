package carnet

import (
	"math"
	"path/filepath"
	"testing"
	"time"
)

func TestEnregistrerEtRelire(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "sous", "carnet.json")
	c, err := Ouvrir(chemin)
	if err != nil || len(c.Tirs) != 0 {
		t.Fatalf("carnet neuf : %v, %d tirs", err, len(c.Tirs))
	}
	quand := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	tir := Tir{Date: quand, Calibre: "308win", Munition: "m118", Lunette: "tactique-525", Distance: 600, HausseMrad: 4.8, Touche: true}
	if err := c.Noter(tir); err != nil {
		t.Fatal(err)
	}
	if err := c.Annoter("Le vent tourne vers midi.", quand); err != nil {
		t.Fatal(err)
	}
	r, err := Ouvrir(chemin)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Tirs) != 1 || r.Tirs[0] != tir || len(r.Notes) != 1 || r.Notes[0].Texte != "Le vent tourne vers midi." {
		t.Fatalf("relu : %+v", r)
	}
}

func TestSansFichier(t *testing.T) {
	c, err := Ouvrir("")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Noter(Tir{Distance: 100}); err != nil || len(c.Tirs) != 1 {
		t.Fatalf("carnet en mémoire : %v", err)
	}
}

func TestDonnees(t *testing.T) {
	c, _ := Ouvrir("")
	a := Tir{Calibre: "308win", Munition: "m118", Lunette: "tactique-525"}
	for _, x := range []struct {
		d, h, angle float64
		touche      bool
	}{
		{598, 4.7, 0, true}, {601, 4.9, 0, true}, {600, 6.0, 0, false},
		{300, 1.3, 30, true}, // en pente : ramenée à plat, 1,3 / cos 30°
		{1000, 9.8, 0, false},
	} {
		t := a
		t.Distance, t.HausseMrad, t.AngleDeg, t.Touche = x.d, x.h, x.angle, x.touche
		_ = c.Noter(t)
	}
	_ = c.Noter(Tir{Calibre: "22lr", Distance: 50, Touche: true})
	d := c.Donnees(a.Arme())
	if len(d) != 3 || d[0].Distance != 300 || d[1].Distance != 600 || d[2].Distance != 1000 {
		t.Fatalf("données : %+v", d)
	}
	if math.Abs(d[1].HausseMrad-4.8) > 1e-9 || d[1].Touches != 2 || d[1].Tirs != 3 {
		t.Fatalf("600 m : %+v", d[1])
	}
	if math.Abs(d[0].HausseMrad-1.3/math.Cos(math.Pi/6)) > 1e-9 {
		t.Fatalf("300 m en pente : %+v", d[0])
	}
	if d[2].Touches != 0 {
		t.Fatalf("1 000 m : %+v", d[2])
	}
}

func TestPagesDeGrigori(t *testing.T) {
	if len(Grigori) < 6 {
		t.Fatalf("%d pages", len(Grigori))
	}
	for _, p := range Grigori {
		if p.Titre == "" || len(p.Texte) == 0 {
			t.Fatalf("page vide : %+v", p)
		}
	}
}

// Les missions se gardent : les essais comptés, la réussite acquise même
// après un échec, et le meilleur nombre de cartouches.
func TestMissions(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "carnet.json")
	c, _ := Ouvrir(chemin)
	quand := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	for _, f := range []struct {
		ok    bool
		coups int
	}{{false, 10}, {true, 6}, {false, 10}, {true, 4}, {true, 8}} {
		if err := c.Terminer("chapitre1", f.ok, f.coups, quand); err != nil {
			t.Fatal(err)
		}
	}
	r, err := Ouvrir(chemin)
	if err != nil {
		t.Fatal(err)
	}
	m := r.Missions["chapitre1"]
	if !r.Reussie("chapitre1") || m.Essais != 5 || m.Coups != 4 || r.Reussie("chapitre2") {
		t.Fatalf("relu : %+v", r.Missions)
	}
}
