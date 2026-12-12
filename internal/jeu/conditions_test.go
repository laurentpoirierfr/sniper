package jeu

import (
	"math"
	"testing"
)

func TestConditionsAppliquees(t *testing.T) {
	c := Conditions{AltitudeM: 3400, TempC: -12, HumiditePct: 60, VentMS: 7, VentHeure: 9, Rafales: RafalesFortes}
	p := exercice(t, OptionsStand{Conditions: &c})
	if p.Atmo.AltitudeM != 3400 || p.Atmo.TempC != -12 || p.Atmo.HumiditePct != 60 {
		t.Fatalf("atmosphère : %+v", p.Atmo)
	}
	// Vent de 9 h : il vient de la gauche, donc de l'ouest quand on tire vers le nord.
	if math.Abs(p.Vent.ProvenanceDeg-270) > 1e-9 || p.Vent.VitesseMS != 7 || p.Vent.Rafales == 0 {
		t.Fatalf("vent : %+v", p.Vent)
	}
	if h := p.HeureVent(p.Vent.ProvenanceDeg); math.Abs(h-9) > 0.2 {
		t.Fatalf("heure du vent vue du tireur : %.2f", h)
	}
	// Sans option, les conditions du stand.
	if q := exercice(t, OptionsStand{}); q.Conditions != ConditionsStand {
		t.Fatalf("conditions par défaut : %+v", q.Conditions)
	}
}

func TestTambourAuNiveauDeLaMer(t *testing.T) {
	// Au niveau de la mer, air sec à 15 °C, le tambour de la PSO-1 tombe juste
	// à 1 000 m ; à 2 200 m, la même visée passe au-dessus (TestTambourEnAltitude).
	c := Prereglages[1].Conditions
	p := exercice(t, OptionsStand{Conditions: &c, SansTremblement: true})
	// La hauteur seulement : la balle tourne et part à droite, d'un demi-mètre
	// à 1 000 m (dérive gyroscopique et Coriolis), que le tambour ignore.
	p.TournerHausse(1000)
	_, e := tirerSur(t, p, 9)
	if math.Abs(e.EcartHaut) > p.Cibles[9].Plaque.Rayon || e.EcartDroite < 0.4 || e.EcartDroite > 0.8 {
		t.Fatalf("au niveau de la mer, le repère 10 devrait tomber à hauteur de la plaque de 1 000 m, un peu à droite : %s", e.Resume())
	}
}

func TestFroidPlusDeChute(t *testing.T) {
	// L'air froid est plus dense : à hausse égale, la balle tombe plus bas.
	chaud := Conditions{AltitudeM: 2200, TempC: 35, HumiditePct: 20}
	froid := Conditions{AltitudeM: 2200, TempC: -15, HumiditePct: 20}
	ecart := func(c Conditions) float64 {
		p := exercice(t, OptionsStand{Conditions: &c, SansTremblement: true})
		p.TournerHausse(1000)
		_, e := tirerSur(t, p, 7) // 800 m
		if !e.Ecart {
			t.Fatalf("pas d'écart noté : %s", e.Resume())
		}
		return e.EcartHaut
	}
	if hc, hf := ecart(chaud), ecart(froid); hf >= hc-0.1 {
		t.Fatalf("à 800 m : %.2f m par temps chaud, %.2f m par grand froid", hc, hf)
	}
}

func TestPluie(t *testing.T) {
	c := Conditions{AltitudeM: 2200, TempC: 10, HumiditePct: 30, Pluie: PluieModeree}
	p := exercice(t, OptionsStand{Conditions: &c})
	if p.Atmo.HumiditePct != 100 {
		t.Fatalf("sous la pluie, humidité de %.0f %%", p.Atmo.HumiditePct)
	}
	for k := SansPluie; k < Averse; k++ {
		if k.VisibiliteM() <= (k + 1).VisibiliteM() {
			t.Fatalf("visibilité : %s %.0f m, %s %.0f m", k, k.VisibiliteM(), k+1, (k + 1).VisibiliteM())
		}
	}
	// Une averse cache presque la plaque de 1 000 m ; la bruine non.
	if Averse.VisibiliteM() > 1000 || Bruine.VisibiliteM() < 1000 {
		t.Fatal("visibilités incohérentes avec le stand")
	}
}

func TestMirage(t *testing.T) {
	ete := Conditions{TempC: 38, VentMS: 1}
	if m := ete.Mirage(); m < 0.8 {
		t.Fatalf("plaine en été : mirage %.2f", m)
	}
	if m := (Conditions{TempC: 38, VentMS: 9}).Mirage(); m > 0.3 {
		t.Fatalf("vent fort : mirage %.2f", m)
	}
	for _, c := range []Conditions{{TempC: -5}, {TempC: 30, Neige: true}, {TempC: 30, Pluie: Bruine}} {
		if m := c.Mirage(); m != 0 {
			t.Fatalf("%+v : mirage %.2f", c, m)
		}
	}
}
