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
			p.DispersionMrad = p.Fusil.DispersionMrad() // la munition de référence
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

// La munition : avec la SVD, la LPS ordinaire disperse plus que la 7N1 ;
// l'écart de vitesse, seul, disperse en hauteur, et bien plus à 800 m qu'à
// 100 m.
func TestDispersionMunition(t *testing.T) {
	tremble := func(mun string) *Partie {
		p := ouvrir(t, "vallee", OptionsStand{Calibre: "762x54r", Munition: mun, Lunette: "pso1", SansVent: true})
		return p
	}
	if a, b := tremble("lps"), tremble("7n1"); a.DispersionMrad <= b.DispersionMrad || a.EcartVitesseMS <= b.EcartVitesseMS {
		t.Fatalf("LPS %.3f mrad %.0f m/s, 7N1 %.3f mrad %.0f m/s", a.DispersionMrad, a.EcartVitesseMS, b.DispersionMrad, b.EcartVitesseMS)
	}
	// La vitesse seule, sans tremblement ni dispersion d'angle.
	ecarts := func(i int) (droite, hautM float64) {
		p := ouvrir(t, "vallee", OptionsStand{Calibre: "762x54r", Munition: "7n1", Lunette: "pso1", SansVent: true, SansTremblement: true})
		p.EcartVitesseMS = p.Calibre.Qualite(p.Munition).EcartVitesseMS
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		cs, _ := p.Conseiller()
		p.Appliquer(cs.Reglage)
		const n = 40
		var d, h [n]float64
		var md, mh float64
		for k := range n {
			_, e := tirerSur(t, p, i)
			d[k], h[k] = e.EcartDroite, e.EcartHaut
			md += d[k] / n
			mh += h[k] / n
		}
		for k := range n {
			droite += (d[k] - md) * (d[k] - md) / n
			hautM += (h[k] - mh) * (h[k] - mh) / n
		}
		return math.Sqrt(droite), math.Sqrt(hautM)
	}
	d1, h1 := ecarts(0)
	d8, h8 := ecarts(7)
	t.Logf("7N1, 7 m/s : à 100 m, %.1f mm en hauteur ; à 800 m, %.1f cm en hauteur, %.1f mm de côté", h1*1000, h8*100, d8*1000)
	if h8 < 0.05 || h8 < 10*h1 || d8 > 0.1*h8 || d1 > 0.001 {
		t.Fatalf("100 m : %.4f / %.4f ; 800 m : %.4f / %.4f", d1, h1, d8, h8)
	}
}
