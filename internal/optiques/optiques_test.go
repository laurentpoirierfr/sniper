package optiques

import (
	"math"
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
)

func catalogues(t *testing.T) (*Catalogue, *munitions.Catalogue) {
	t.Helper()
	l, err := Charger()
	if err != nil {
		t.Fatal(err)
	}
	m, err := munitions.Charger()
	if err != nil {
		t.Fatal(err)
	}
	return l, m
}

func TestCatalogueCoherent(t *testing.T) {
	lun, mun := catalogues(t)
	if len(lun.Lunettes) < 6 {
		t.Fatalf("seulement %d lunettes", len(lun.Lunettes))
	}
	vus := map[string]bool{}
	for i := range lun.Lunettes {
		l := &lun.Lunettes[i]
		if vus[l.ID] {
			t.Errorf("identifiant %s en double", l.ID)
		}
		vus[l.ID] = true
		if err := l.Verifier(mun); err != nil {
			t.Error(err)
		}
	}
}

func TestUnites(t *testing.T) {
	for u, attendu := range map[string]float64{"mrad": 1, "moa": 0.2909, "millieme": 1.0472} {
		v, err := UniteMrad(u)
		if err != nil || math.Abs(v-attendu) > 1e-4 {
			t.Errorf("%s : %v mrad (%v)", u, v, err)
		}
	}
	if _, err := UniteMrad("degré"); err == nil {
		t.Error("unité inconnue acceptée")
	}
}

func TestPSO1(t *testing.T) {
	lun, mun := catalogues(t)
	l, err := lun.Trouver("pso1")
	if err != nil {
		t.Fatal(err)
	}
	// La tourelle de dérive retrouve celle du moteur (0,5 millième par clic).
	d, err := l.Derive.Tourelle()
	if err != nil || math.Abs(d.ClicMrad-balistique.TourellePSO1Lat.ClicMrad) > 1e-12 {
		t.Fatalf("dérive PSO-1 : %+v (%v)", d, err)
	}
	// Le tambour monte régulièrement de 0 (zéro à 100 m) jusqu'au repère 10.
	tb, err := l.Hausse.TambourBDC(mun, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	if len(tb.Elev) != 11 || math.Abs(tb.Elevation(1)) > 0.05 {
		t.Fatalf("tambour PSO-1 : %v", tb.Elev)
	}
	for i := 2; i < len(tb.Elev); i++ {
		if tb.Elev[i] <= tb.Elev[i-1] {
			t.Fatalf("repère %d plus bas que le précédent : %v", i, tb.Elev)
		}
	}
	if e := tb.Elevation(10); e < 10 || e > 17 {
		t.Errorf("repère 10 à %.1f mrad, attendu entre 10 et 17", e)
	}
}

func TestMauvaisReglage(t *testing.T) {
	_, mun := catalogues(t)
	l := Lunette{
		ID: "x", GrossMin: 3, GrossMax: 9,
		Reticule: Reticule{Unite: "mrad"},
		Hausse:   Reglage{Type: Tambour, PasM: 100, Reperes: 10, Calibre: "inconnu"},
		Derive:   Reglage{Type: Tourelle, Unite: "moa", Clic: 0.25, Plage: 20},
	}
	if l.Verifier(mun) == nil {
		t.Fatal("lunette incohérente acceptée")
	}
}

func TestParallaxe(t *testing.T) {
	cat, err := Charger()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range cat.Lunettes {
		if l.Parallaxe.DistanceM <= 0 || l.Parallaxe.Reglable && (l.Parallaxe.MinM <= 0 || l.Parallaxe.MinM > l.Parallaxe.DistanceM) {
			t.Errorf("%s : parallaxe %+v", l.ID, l.Parallaxe)
		}
	}
	l, _ := cat.Trouver("tactique-525")
	if e := l.ErreurParallaxeMrad(100, 100, 1); e != 0 {
		t.Fatalf("à la distance de mise au point, erreur %.3f", e)
	}
	// Objectif de 56 mm, mise au point à 100 m, cible à 1 000 m, œil au bord :
	// 0,028 × (0,01 − 0,001) = 0,25 mrad, soit 25 cm à 1 000 m.
	if e := l.ErreurParallaxeMrad(100, 1000, 1); math.Abs(e-0.252) > 0.001 {
		t.Fatalf("erreur %.3f mrad", e)
	}
	if a, b := l.ErreurParallaxeMrad(300, 100, 1), l.ErreurParallaxeMrad(300, 1000, 1); a*b >= 0 {
		t.Fatal("l'erreur doit changer de sens de part et d'autre de la mise au point")
	}
}
