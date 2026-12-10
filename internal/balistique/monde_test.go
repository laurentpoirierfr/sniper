package balistique

import (
	"math"
	"testing"
)

// plan : obstacle infini, perpendiculaire à une normale, pour les tests.
type plan struct{ point, normale Vec3 }

func (p plan) Traverse(a, b Vec3) (float64, bool) {
	da, db := a.Sub(p.point).Dot(p.normale), b.Sub(p.point).Dot(p.normale)
	if da > 0 || db <= 0 {
		return 0, false
	}
	return da / (da - db), true
}

func proche(t *testing.T, nom string, obtenu, attendu, tol float64) {
	t.Helper()
	if math.Abs(obtenu-attendu) > tol {
		t.Errorf("%s : %.5f, attendu %.5f (± %g)", nom, obtenu, attendu, tol)
	}
}

func TestRepereMonde(t *testing.T) {
	// Vers le nord, le repère du tireur est celui du monde.
	v := VersMonde(Vec3{1, 2, 3}, 0)
	proche(t, "nord X", v.X, 1, 1e-12)
	proche(t, "nord Z", v.Z, 3, 1e-12)
	// Vers l'est, la droite du tireur est le sud (−X).
	v = VersMonde(Vec3{0, 0, 1}, 90)
	proche(t, "est droite X", v.X, -1, 1e-12)
	proche(t, "est droite Z", v.Z, 0, 1e-12)
	// Un vent d'ouest souffle vers l'est.
	w := VentDeCap(5, 270)
	proche(t, "vent d'ouest Z", w.Z, 5, 1e-12)
	// Le pointage vers une cible retrouve azimut et site.
	p := PointageVers(Vec3{10, 5, 10}, Vec3{10, 5 + 100, 10 + 100})
	proche(t, "azimut", p.AzimutDeg, 90, 1e-9)
	proche(t, "site", p.SiteDeg, 45, 1e-9)
}

// Le même tir, fait dans le monde avec n'importe quel azimut, doit donner
// le même point d'impact que Simuler dans le repère du tireur.
func TestTirMondeEgalSimuler(t *testing.T) {
	for _, c := range []struct{ azimut, site, heure float64 }{
		{0, 0, 3}, {37, 0, 3}, {215, -12, 10}, {300, 8, 1},
	} {
		tir := Tir{
			Proj: p308, Arme: arme(100), Atmo: Atmosphere{AltitudeM: 2200, TempC: 25, HumiditePct: 20},
			Vents:        []Vent{{VitesseMS: 6, DeHeure: c.heure}},
			AngleSiteDeg: c.site, ElevMrad: 3.2, DeriveMrad: -0.7,
		}
		az, err := AngleZero(tir.Proj, tir.Arme)
		if err != nil {
			t.Fatal(err)
		}
		ref := SimulerAvecZero(tir, az, 100, 600)[5] // 600 m

		pt := Pointage{Oeil: Vec3{1200, 2200, -350}, AzimutDeg: c.azimut, SiteDeg: c.site}
		bouche, vel := pt.Depart(tir, az)
		vent := VentUniforme(VentDeCap(6, c.azimut+c.heure*30))
		b := NouvelleBalleMonde(tir.Proj, tir.Atmo, vent, bouche, vel)
		visee := pt.Visee()
		cible := plan{pt.Oeil.Add(visee.Mul(600)), visee}

		var imp Impact
		touche := false
		for i := 0; i < 600 && !touche; i++ {
			imp, touche = b.Voler(1.0/60, []Obstacle{cible})
		}
		if !touche {
			t.Fatalf("%+v : cible jamais atteinte", c)
		}
		r := imp.Pos.Sub(pt.Oeil)
		droite := VersMonde(Vec3{0, 0, 1}, c.azimut)
		haut := VersMonde(nouvelleVisee(c.site*math.Pi/180, 0).n, c.azimut)
		proche(t, "chute", r.Dot(haut), ref.ChuteM, 0.002)
		proche(t, "dérive", r.Dot(droite), ref.DeriveM, 0.002)
		proche(t, "temps", imp.TempsS, ref.TempsS, 1e-4)
		proche(t, "vitesse", imp.Vel.Norme(), ref.VitesseMS, 0.05)
	}
}

func TestVolerSansObstacle(t *testing.T) {
	// Une grande image (1/30 s) et 67 petits pas donnent la même balle.
	a := NouvelleBalle(p308, Standard(), nil, Vec3{790, 0, 0})
	b := NouvelleBalle(p308, Standard(), nil, Vec3{790, 0, 0})
	if _, touche := a.Voler(1.0/30, nil); touche {
		t.Fatal("impact sans obstacle")
	}
	for b.T < a.T-1e-12 {
		b.Avancer(min(pasTemps, a.T-b.T))
	}
	proche(t, "position", a.Pos.Sub(b.Pos).Norme(), 0, 1e-9)
}

func TestSimulerAvecZero(t *testing.T) {
	tir := Tir{Proj: p308, Arme: arme(100), Atmo: Standard()}
	az, _ := AngleZero(tir.Proj, tir.Arme)
	a, _ := Simuler(tir, 100, 500)
	b := SimulerAvecZero(tir, az, 100, 500)
	if len(a) != len(b) || a[4] != b[4] {
		t.Fatal("SimulerAvecZero diffère de Simuler")
	}
}
