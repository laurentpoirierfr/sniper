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

// La poudre froide : au col, à −8 °C, la 7N1 part près de 20 m/s moins
// vite qu'à 15 °C ; la .338 de match, peu sensible, d'à peine 10.
func TestPoudreFroide(t *testing.T) {
	cases := []struct {
		cal, mun string
		min, max float64
	}{{"762x54r", "7n1", 17, 20}, {"338lm", "300", 8, 10}}
	for _, c := range cases {
		p := ouvrir(t, "col", OptionsStand{Calibre: c.cal, Munition: c.mun, Lunette: "pso1", SansTremblement: true})
		perte := p.Munition.VitesseMS - p.Calibre.VitesseA(p.Munition, p.TemperaturePoudre())
		t.Logf("%s à %.0f °C : %.1f m/s de moins", p.Munition.Nom, p.Conditions.TempC, perte)
		if perte < c.min || perte > c.max {
			t.Errorf("%s : %.1f m/s", c.mun, perte)
		}
	}
}

// Le canon chaud : dix coups de SVD le chauffent de 40 °C ; le point
// d'impact monte et part à droite, le mirage se lève, puis le canon
// refroidit en quelques minutes.
func TestCanonChaud(t *testing.T) {
	p := ouvrir(t, "vallee", OptionsStand{Calibre: "762x54r", Munition: "7n1", Lunette: "pso1", SansVent: true})
	p.Oscillation, p.DispersionMrad, p.EcartVitesseMS = 0, 0, 0 // seul le canon
	if err := p.Viser(0); err != nil {
		t.Fatal(err)
	}
	tirerSur(t, p, 0) // le coup à canon froid, à part
	_, froid := tirerSur(t, p, 0)
	for range 7 {
		tirerSur(t, p, 0)
	}
	_, chaud := tirerSur(t, p, 0)
	monte, droite := (chaud.EcartHaut-froid.EcartHaut)*1000, (chaud.EcartDroite-froid.EcartDroite)*1000
	t.Logf("canon à +%.0f °C : %.1f mm plus haut, %.1f mm à droite à %.0f m ; mirage %.2f", p.Excedent(), monte, droite, chaud.Distance, p.MirageCanon())
	if p.Excedent() < 30 || monte < 5 || droite < 2 || p.MirageCanon() <= 0 {
		t.Fatalf("excédent %.1f, monte %.1f mm, droite %.1f mm, mirage %.2f", p.Excedent(), monte, droite, p.MirageCanon())
	}
	for range 600 * 60 {
		p.Avancer(1.0/60, 1)
	}
	if p.Excedent() > 10 || p.MirageCanon() > 0 {
		t.Fatalf("après dix minutes : +%.1f °C", p.Excedent())
	}
}

// Le canon froid, le canon propre, le canon encrassé : avec la SVD, le
// premier coup s'écarte des suivants ; nettoyé, le canon écarte le premier
// coup plus encore, vers le bas ; après soixante coups, il disperse plus.
func TestCanonFroidPropreEncrasse(t *testing.T) {
	p := ouvrir(t, "vallee", OptionsStand{Calibre: "762x54r", Munition: "7n1", Lunette: "pso1", SansVent: true})
	p.Oscillation, p.DispersionMrad, p.EcartVitesseMS = 0, 0, 0
	if err := p.Viser(0); err != nil {
		t.Fatal(err)
	}
	_, e1 := tirerSur(t, p, 0)
	_, e2 := tirerSur(t, p, 0)
	froid := math.Hypot(e1.EcartDroite-e2.EcartDroite, e1.EcartHaut-e2.EcartHaut) * 1000
	t.Logf("canon froid : le premier coup à %.0f mm du deuxième, à 100 m", froid)
	if froid < 20 || froid > 40 {
		t.Fatalf("canon froid : %.1f mm", froid)
	}
	// Refroidi et nettoyé : le premier coup tombe encore plus bas.
	for range 600 * 60 {
		p.Avancer(1.0/60, 1)
	}
	p.Nettoyer()
	_, e3 := tirerSur(t, p, 0)
	if bas := (e1.EcartHaut - e3.EcartHaut) * 1000; bas < 15 {
		t.Fatalf("canon propre : %.1f mm plus bas que le coup froid", bas)
	}
	if p.Encrassement() != 0 {
		t.Fatalf("encrassé après un coup : %.2f", p.Encrassement())
	}
	p.CoupsDepuisNettoyage = 90
	if e := p.Encrassement(); math.Abs(e-0.5) > 1e-9 {
		t.Fatalf("encrassement à 90 coups : %.2f", e)
	}
	p.CoupsDepuisNettoyage = 200
	if p.Encrassement() != 1 {
		t.Fatalf("encrassement à 200 coups : %.2f", p.Encrassement())
	}
}
