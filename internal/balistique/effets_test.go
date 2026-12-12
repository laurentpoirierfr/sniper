package balistique

import (
	"math"
	"testing"
)

// La .308 de 175 gr, au pas de 10 pouces : stable, et la dérive
// gyroscopique, à droite, fait de l'ordre de 30 à 50 cm à 1 000 m (les
// tables publiées pour cette balle donnent 13 à 18 pouces).
func TestDeriveGyroscopique(t *testing.T) {
	p := Projectile{MasseKg: 0.01134, DiametreM: 0.00782, VitesseMS: 790, BCG1: 0.505}
	arme := Arme{HauteurLunetteM: 0.05, ZeroM: 100, AtmoZero: Standard()}
	sg := Stabilite(p, LongueurBalle(p), 0.254, Standard())
	if sg < 1.4 || sg > 2.5 {
		t.Fatalf("stabilité %.2f", sg)
	}
	sans, err := Simuler(Tir{Proj: p, Arme: arme, Atmo: Standard()}, 1000, 1000)
	if err != nil {
		t.Fatal(err)
	}
	avec, _ := Simuler(Tir{Proj: p, Arme: arme, Atmo: Standard(), Effets: Effets{Gyro: CoeffGyro(sg)}}, 1000, 1000)
	d := avec[0].DeriveM - sans[0].DeriveM
	t.Logf("SG %.2f, longueur %.1f mm, dérive à 1 000 m : %.2f m", sg, LongueurBalle(p)*1000, d)
	if d < 0.3 || d > 0.55 || math.Abs(avec[0].ChuteM-sans[0].ChuteM) > 0.01 {
		t.Fatalf("dérive %.2f m, chute changée de %.3f m", d, avec[0].ChuteM-sans[0].ChuteM)
	}
	// L'air mince de la montagne stabilise la balle.
	haut := Atmosphere{AltitudeM: 3000, TempC: -3, HumiditePct: 30}
	if Stabilite(p, LongueurBalle(p), 0.254, haut) <= sg {
		t.Fatal("l'air mince ne stabilise pas")
	}
}

// Coriolis, à 36,5° de latitude nord, à 1 000 m : la balle part à droite
// de quelques centimètres quelle que soit la direction ; tirée vers l'est,
// elle tombe moins que vers l'ouest (effet Eötvös).
func TestCoriolis(t *testing.T) {
	p := Projectile{MasseKg: 0.01134, DiametreM: 0.00782, VitesseMS: 790, BCG1: 0.505}
	arme := Arme{HauteurLunetteM: 0.05, ZeroM: 100, AtmoZero: Standard()}
	tir := func(az float64) Point {
		e := Effets{Terre: VersTireur(RotationTerre(36.5), az)}
		pts, err := Simuler(Tir{Proj: p, Arme: arme, Atmo: Standard(), Effets: e}, 1000, 1000)
		if err != nil {
			t.Fatal(err)
		}
		return pts[0]
	}
	sans, _ := Simuler(Tir{Proj: p, Arme: arme, Atmo: Standard()}, 1000, 1000)
	for _, az := range []float64{0, 90, 180, 270} {
		q := tir(az)
		t.Logf("azimut %3.0f : %+.3f m à droite, %+.3f m en hauteur", az, q.DeriveM-sans[0].DeriveM, q.ChuteM-sans[0].ChuteM)
		if d := q.DeriveM - sans[0].DeriveM; d < 0.03 || d > 0.12 {
			t.Fatalf("azimut %.0f : %.3f m à droite", az, d)
		}
	}
	est, ouest := tir(90), tir(270)
	if e := est.ChuteM - ouest.ChuteM; e < 0.1 || e > 0.3 {
		t.Fatalf("est − ouest : %.3f m", e)
	}
}
