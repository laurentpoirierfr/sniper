package balistique

import (
	"math"
	"testing"
)

var p308 = Projectile{MasseKg: 0.01134, DiametreM: 0.00782, VitesseMS: 790, BCG1: 0.505}
var p22 = Projectile{MasseKg: 0.00259, DiametreM: 0.0057, VitesseMS: 330, BCG1: 0.125}

func arme(zero float64) Arme {
	return Arme{HauteurLunetteM: 0.05, ZeroM: zero, AtmoZero: Standard()}
}

func pointA(t *testing.T, tir Tir, d float64) Point {
	t.Helper()
	pts, err := Simuler(tir, 50, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) == 0 || math.Abs(pts[len(pts)-1].DistanceM-d) > 1e-6 {
		t.Fatalf("pas de point à %v m", d)
	}
	return pts[len(pts)-1]
}

func TestDensiteStandard(t *testing.T) {
	if r := Standard().Densite(); math.Abs(r-1.225) > 0.002 {
		t.Fatalf("densité standard = %v", r)
	}
	sec := Atmosphere{TempC: 30, HumiditePct: 0}
	humide := Atmosphere{TempC: 30, HumiditePct: 90}
	if humide.Densite() >= sec.Densite() {
		t.Fatal("l'air humide devrait être moins dense")
	}
	if (Atmosphere{AltitudeM: 2500, TempC: 15}).Densite() > 1.0 {
		t.Fatal("à 2 500 m l'air devrait être nettement moins dense")
	}
}

func TestZero(t *testing.T) {
	pt := pointA(t, Tir{Proj: p308, Arme: arme(100), Atmo: Standard()}, 100)
	if math.Abs(pt.ChuteM) > 0.001 {
		t.Fatalf("écart au zéro = %v m", pt.ChuteM)
	}
}

func TestOrdresDeGrandeur308(t *testing.T) {
	tir := Tir{Proj: p308, Arme: arme(100), Atmo: Standard()}
	p800 := pointA(t, tir, 800)
	if p800.ChuteMrad > -7 || p800.ChuteMrad < -12 {
		t.Fatalf(".308 à 800 m : chute %.2f mrad, attendu entre -7 et -12", p800.ChuteMrad)
	}
	p1000 := pointA(t, tir, 1000)
	if p1000.Mach > 1.25 || p1000.Mach < 0.95 {
		t.Fatalf(".308 à 1 000 m : Mach %.2f, devrait approcher le transsonique", p1000.Mach)
	}
}

func Test22LR(t *testing.T) {
	pt := pointA(t, Tir{Proj: p22, Arme: arme(50), Atmo: Standard()}, 100)
	if pt.ChuteM > -0.04 || pt.ChuteM < -0.3 {
		t.Fatalf(".22 LR à 100 m (zéro 50) : chute %.3f m", pt.ChuteM)
	}
}

func TestAltitudeMoinsDeChute(t *testing.T) {
	mer := pointA(t, Tir{Proj: p308, Arme: arme(100), Atmo: Standard()}, 800)
	mont := pointA(t, Tir{Proj: p308, Arme: arme(100), Atmo: Atmosphere{AltitudeM: 2500, TempC: 15}}, 800)
	if mont.ChuteM <= mer.ChuteM {
		t.Fatalf("en altitude la balle devrait moins chuter : %.2f vs %.2f", mont.ChuteM, mer.ChuteM)
	}
}

func TestTirIncline(t *testing.T) {
	plat := pointA(t, Tir{Proj: p308, Arme: arme(100), Atmo: Standard()}, 600)
	for _, site := range []float64{30, -30} {
		inc := pointA(t, Tir{Proj: p308, Arme: arme(100), Atmo: Standard(), AngleSiteDeg: site}, 600)
		if inc.ChuteM <= plat.ChuteM {
			t.Fatalf("site %v° : chute %.2f devrait être plus faible qu'à plat %.2f", site, inc.ChuteM, plat.ChuteM)
		}
	}
}

func TestVent(t *testing.T) {
	base := Tir{Proj: p308, Arme: arme(100), Atmo: Standard()}
	droite := base
	droite.Vents = []Vent{{VitesseMS: 5, DeHeure: 3}}
	gauche := base
	gauche.Vents = []Vent{{VitesseMS: 5, DeHeure: 9}}
	d := pointA(t, droite, 500)
	g := pointA(t, gauche, 500)
	if d.DeriveM >= -0.2 || g.DeriveM <= 0.2 {
		t.Fatalf("vent de droite → balle à gauche : %.2f / %.2f", d.DeriveM, g.DeriveM)
	}
	if math.Abs(d.DeriveM+g.DeriveM) > 0.01 {
		t.Fatal("la dérive devrait être symétrique")
	}
	// Vent seulement sur la deuxième moitié : moins de dérive que sur tout le trajet.
	part := base
	part.Vents = []Vent{{JusquAM: 250}, {VitesseMS: 5, DeHeure: 3}}
	if p := pointA(t, part, 500); p.DeriveM <= d.DeriveM || p.DeriveM >= 0 {
		t.Fatalf("vent partiel : %.2f", p.DeriveM)
	}
}

func TestCorrectionTourelle(t *testing.T) {
	tir := Tir{Proj: p308, Arme: arme(100), Atmo: Standard(), Vents: []Vent{{VitesseMS: 4, DeHeure: 3}}}
	pt := pointA(t, tir, 800)
	tir.ElevMrad = -pt.ChuteMrad
	tir.DeriveMrad = -pt.DeriveMrad
	corr := pointA(t, tir, 800)
	if math.Abs(corr.ChuteM) > 0.1 || math.Abs(corr.DeriveM) > 0.1 {
		t.Fatalf("après correction : %.3f m / %.3f m", corr.ChuteM, corr.DeriveM)
	}
}

func TestTambourPSO1(t *testing.T) {
	p7n1 := Projectile{MasseKg: 0.0098, DiametreM: 0.00792, VitesseMS: 830, BCG1: 0.42}
	tb, err := NouveauTambourBDC("PSO-1", p7n1, arme(100), 10, 100)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(tb.Elevation(1)) > 0.05 {
		t.Fatalf("repère 1 (zéro 100 m) = %.3f mrad", tb.Elevation(1))
	}
	for i := 2; i <= 10; i++ {
		if tb.Elevation(float64(i)) <= tb.Elevation(float64(i-1)) {
			t.Fatal("les repères doivent croître")
		}
	}
	// Avec le tambour sur 6, la balle doit tomber au point visé à 600 m.
	pt := pointA(t, Tir{Proj: p7n1, Arme: arme(100), Atmo: Standard(), ElevMrad: tb.Elevation(6)}, 600)
	if math.Abs(pt.ChuteM) > 0.05 {
		t.Fatalf("PSO-1 sur 6 à 600 m : %.3f m", pt.ChuteM)
	}
}

func TestTourelles(t *testing.T) {
	if math.Abs(MilliemeRusse-1.0472) > 0.001 {
		t.Fatal(MilliemeRusse)
	}
	if TourelleMrad.Clics(2.34) != 23 {
		t.Fatal("clics mrad")
	}
}

func TestBalleCameraEnergie(t *testing.T) {
	b := NouvelleBalle(p308, Standard(), nil, Vec3{790, 0, 0})
	e0 := b.Energie()
	for b.Pos.X < 300 {
		b.Avancer(1.0 / 240)
	}
	if b.Energie() >= e0 || b.Mach() >= 790/Standard().VitesseSon() {
		t.Fatal("la balle doit perdre de l'énergie")
	}
}
