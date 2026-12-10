package monde

import (
	"math"
	"testing"

	b "github.com/laurentpoirierfr/sniper/internal/balistique"
)

var p308 = b.Projectile{MasseKg: 0.01134, DiametreM: 0.00782, VitesseMS: 790, BCG1: 0.505}

func proche(t *testing.T, nom string, obtenu, attendu, tol float64) {
	t.Helper()
	if math.Abs(obtenu-attendu) > tol {
		t.Errorf("%s : %.4f, attendu %.4f (± %g)", nom, obtenu, attendu, tol)
	}
}

func TestGrille(t *testing.T) {
	g := &Grille{X0: 0, Z0: 0, Pas: 10, NX: 2, NZ: 2, H: []float64{0, 10, 20, 30}}
	proche(t, "coin", g.Hauteur(0, 0), 0, 1e-12)
	proche(t, "milieu", g.Hauteur(5, 5), 15, 1e-12)
	proche(t, "bord z", g.Hauteur(0, 10), 10, 1e-12)
	proche(t, "hors grille", g.Hauteur(-50, 99), 10, 1e-12)
	// Au-delà de la diagonale, c'est le second triangle qui compte (pas une
	// interpolation bilinéaire, qui donnerait 4,9).
	g = &Grille{Pas: 10, NX: 2, NZ: 2, H: []float64{0, 0, 0, 10}}
	proche(t, "second triangle", g.Hauteur(7, 7), 4, 1e-12)
	proche(t, "premier triangle", g.Hauteur(3, 3), 0, 1e-12)
}

// tirer vole jusqu'à un impact, image par image, au plus 5 s.
func tirer(t *testing.T, balle *b.Balle, obstacles []b.Obstacle) b.Impact {
	t.Helper()
	for range 300 {
		if imp, ok := balle.Voler(1.0/60, obstacles); ok {
			return imp
		}
	}
	t.Fatal("aucun impact")
	return b.Impact{}
}

func preparer(t *testing.T, tir b.Tir, oeil, cible b.Vec3, vent b.ChampVent) *b.Balle {
	t.Helper()
	az, err := b.AngleZero(tir.Proj, tir.Arme)
	if err != nil {
		t.Fatal(err)
	}
	bouche, vel := b.PointageVers(oeil, cible).Depart(tir, az)
	return b.NouvelleBalleMonde(tir.Proj, tir.Atmo, vent, bouche, vel)
}

func TestPlaqueAuZero(t *testing.T) {
	// Arme réglée à 100 m, plaque à 100 m vers le nord-est, en contrebas :
	// la balle touche le centre (le tir incliné change très peu la chute à 100 m).
	arme := b.Arme{HauteurLunetteM: 0.05, ZeroM: 100, AtmoZero: b.Standard()}
	tir := b.Tir{Proj: p308, Arme: arme, Atmo: b.Standard()}
	oeil := b.Vec3{X: 10, Y: 1.2, Z: 10}
	centre := oeil.Add(b.Direction(45).Mul(100)).Add(b.Vec3{Y: -3})
	plaque := PlaqueFaceA(centre, oeil, 0.15)
	imp := tirer(t, preparer(t, tir, oeil, centre, nil), []b.Obstacle{Sol{Plat(-10)}, plaque})
	if imp.Obstacle != 1 {
		t.Fatalf("obstacle %d touché, plaque attendue", imp.Obstacle)
	}
	d, h := plaque.PointSurPlaque(imp.Pos)
	proche(t, "écart horizontal", d, 0, 0.005)
	proche(t, "écart vertical", h, 0, 0.005)
}

func TestVentPousseADroite(t *testing.T) {
	// Tir vers l'est, vent du nord : il vient de la gauche et pousse à droite.
	arme := b.Arme{HauteurLunetteM: 0.05, ZeroM: 300, AtmoZero: b.Standard()}
	tir := b.Tir{Proj: p308, Arme: arme, Atmo: b.Standard()}
	oeil := b.Vec3{Y: 1}
	centre := oeil.Add(b.Direction(90).Mul(300))
	plaque := PlaqueFaceA(centre, oeil, 1)
	vent := b.VentUniforme(b.VentDeCap(5, 0))
	imp := tirer(t, preparer(t, tir, oeil, centre, vent), []b.Obstacle{plaque})
	d, _ := plaque.PointSurPlaque(imp.Pos)
	if d < 0.05 {
		t.Fatalf("dérive de %.3f m : la balle devrait partir à droite", d)
	}
}

func TestImpactAuSol(t *testing.T) {
	// Tir à l'horizontale, œil à 0,5 m au-dessus d'un sol plat à 1 800 m d'altitude :
	// la balle finit au sol, devant le tireur.
	arme := b.Arme{HauteurLunetteM: 0.05, ZeroM: 100, AtmoZero: b.Standard()}
	tir := b.Tir{Proj: p308, Arme: arme, Atmo: b.Atmosphere{AltitudeM: 1800, TempC: 10}}
	oeil := b.Vec3{X: 0, Y: 1800.5, Z: 0}
	balle := preparer(t, tir, oeil, oeil.Add(b.Direction(200).Mul(100)), nil)
	imp := tirer(t, balle, []b.Obstacle{Sol{Plat(1800)}})
	proche(t, "altitude de l'impact", imp.Pos.Y, 1800, 1e-6)
	dist := math.Hypot(imp.Pos.X, imp.Pos.Z)
	if dist < 150 || dist > 600 {
		t.Fatalf("impact au sol à %.0f m, attendu entre 150 et 600 m", dist)
	}
	if dir := b.Direction(200); imp.Pos.X*dir.X+imp.Pos.Z*dir.Z < 0 {
		t.Fatal("impact derrière le tireur")
	}
}
