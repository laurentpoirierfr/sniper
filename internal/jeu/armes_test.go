package jeu

import (
	"math"
	"testing"
)

// La dispersion de l'arme, seule (sans tremblement ni vent) : cinquante
// coups à 100 m s'écartent du centre comme le dit son groupe, la VSS bien
// plus que la .308 de Lina ; sans tremblement, aucune.
func TestDispersion(t *testing.T) {
	ecartType := func(calibre, lunette string, disperse bool) float64 {
		p := ouvrir(t, "vallee", OptionsStand{Calibre: calibre, Lunette: lunette, SansVent: true, SansTremblement: true})
		if disperse {
			p.DispersionMrad = p.Fusil.DispersionMrad()
		}
		if err := p.Viser(0); err != nil {
			t.Fatal(err)
		}
		cs, _ := p.Conseiller()
		p.Appliquer(cs.Reglage)
		// Autour du point moyen des impacts : le réglage, au clic près, ne
		// met pas le groupe au centre.
		const n = 50
		var d, h [n]float64
		var md, mh float64
		for k := range n {
			_, e := tirerSur(t, p, 0)
			d[k], h[k] = e.EcartDroite, e.EcartHaut
			md += d[k] / n
			mh += h[k] / n
		}
		var s2 float64
		for k := range n {
			s2 += (d[k]-md)*(d[k]-md) + (h[k]-mh)*(h[k]-mh)
		}
		return math.Sqrt(s2 / (2 * n)) // par axe, en m
	}
	if s := ecartType("308win", "tactique-525", false); s > 0.0005 {
		t.Fatalf("sans dispersion, écart type %.4f m", s)
	}
	for _, a := range []struct{ calibre, lunette string }{{"308win", "tactique-525"}, {"9x39", "pso1-1"}} {
		attendu := Fusils[a.lunette].DispersionMrad() * 0.1 // m à 100 m
		s := ecartType(a.calibre, a.lunette, true)
		t.Logf("%s : écart type %.1f mm, attendu %.1f mm", Fusils[a.lunette].Nom, s*1000, attendu*1000)
		if s < 0.7*attendu || s > 1.3*attendu {
			t.Fatalf("%s : %.4f m pour %.4f", a.lunette, s, attendu)
		}
	}
}
