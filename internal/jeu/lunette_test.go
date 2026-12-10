package jeu

import (
	"math"
	"testing"
)

func TestParallaxeEtEclairage(t *testing.T) {
	p := ouvrir(t, "vallee", OptionsStand{Calibre: "308win", Lunette: "tactique-525"})
	if p.MiseAuPoint != 100 || p.Eclairage == 0 {
		t.Fatalf("départ : mise au point %.0f m, éclairage %d", p.MiseAuPoint, p.Eclairage)
	}
	if err := p.Viser(9); err != nil { // 1 000 m
		t.Fatal(err)
	}
	p.Temps = 3 // l'œil n'est pas centré
	d1, h1 := p.ErreurParallaxe()
	for p.TournerParallaxe(1) {
	}
	if !math.IsInf(p.MiseAuPoint, 1) {
		t.Fatalf("molette en butée à %.0f m", p.MiseAuPoint)
	}
	for p.MiseAuPoint > 1000 {
		p.TournerParallaxe(-1)
	}
	d2, h2 := p.ErreurParallaxe()
	if math.Hypot(d2, h2) > 1e-9 || math.Hypot(d1, h1) < 0.01 {
		t.Fatalf("mise au point à 1 000 m : erreur %.3f puis %.3f mrad", math.Hypot(d1, h1), math.Hypot(d2, h2))
	}
	for p.TournerParallaxe(-1) {
	}
	if p.MiseAuPoint != 10 {
		t.Fatalf("molette en butée basse à %.0f m", p.MiseAuPoint)
	}
	p.RegleEclairage(10)
	if p.Eclairage != 5 {
		t.Fatalf("éclairage %d", p.Eclairage)
	}

	// Lunette à parallaxe fixe, réticule non éclairé.
	q := ouvrir(t, "grigori", OptionsStand{})
	if q.TournerParallaxe(1) || q.MiseAuPoint != 50 {
		t.Fatalf("la TOZ n'a pas de molette : %.0f m", q.MiseAuPoint)
	}
	q.RegleEclairage(2)
	if q.Eclairage != 0 {
		t.Fatal("réticule de la TOZ éclairé")
	}
}
