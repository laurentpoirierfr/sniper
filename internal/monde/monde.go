// Package monde décrit ce que la balle peut toucher : le relief et les cibles.
//
// Repère du monde (celui du moteur balistique) : X = nord, Y = haut, Z = est,
// en mètres. Ce package ne dépend d'aucune bibliothèque graphique.
package monde

import (
	"math"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

// Relief donne l'altitude du sol en chaque point (x vers le nord, z vers l'est).
type Relief interface {
	Hauteur(x, z float64) float64
}

// Plat : sol horizontal à une altitude donnée.
type Plat float64

// Hauteur implémente Relief.
func (p Plat) Hauteur(_, _ float64) float64 { return float64(p) }

// Grille : relief donné par des altitudes sur une grille régulière.
// Chaque maille est coupée en deux triangles par la diagonale qui va de
// (i, j+1) à (i+1, j), comme le maillage de raylib (GenMeshHeightmap) : le sol
// que touche la balle est exactement celui qu'on voit. Hors de la grille, le
// bord le plus proche s'applique.
type Grille struct {
	X0, Z0 float64   // coin de la grille (point [0][0])
	Pas    float64   // distance entre deux points, en mètres
	NX, NZ int       // nombre de points selon X et selon Z
	H      []float64 // altitudes, ligne par ligne : H[i*NZ+j] au point (X0+i·Pas, Z0+j·Pas)
}

// Hauteur implémente Relief (interpolation dans le triangle qui contient le point).
func (g *Grille) Hauteur(x, z float64) float64 {
	fx := clamp((x-g.X0)/g.Pas, 0, float64(g.NX-1))
	fz := clamp((z-g.Z0)/g.Pas, 0, float64(g.NZ-1))
	i, j := min(int(fx), g.NX-2), min(int(fz), g.NZ-2)
	tx, tz := fx-float64(i), fz-float64(j)
	h := func(a, b int) float64 { return g.H[a*g.NZ+b] }
	if tx+tz <= 1 {
		return h(i, j) + (h(i+1, j)-h(i, j))*tx + (h(i, j+1)-h(i, j))*tz
	}
	return h(i+1, j+1) + (h(i, j+1)-h(i+1, j+1))*(1-tx) + (h(i+1, j)-h(i+1, j+1))*(1-tz)
}

// Etendue renvoie l'altitude minimale et maximale de la grille.
func (g *Grille) Etendue() (bas, haut float64) {
	bas, haut = math.Inf(1), math.Inf(-1)
	for _, h := range g.H {
		bas, haut = math.Min(bas, h), math.Max(haut, h)
	}
	return bas, haut
}

// Sol fait d'un relief un obstacle pour la balle.
type Sol struct{ Relief Relief }

// Traverse implémente balistique.Obstacle : la balle touche le sol quand elle
// passe sous l'altitude du relief.
func (s Sol) Traverse(a, b balistique.Vec3) (float64, bool) {
	dessus := func(p balistique.Vec3) float64 { return p.Y - s.Relief.Hauteur(p.X, p.Z) }
	fa, fb := dessus(a), dessus(b)
	if fb > 0 {
		return 0, false
	}
	if fa <= 0 {
		return 0, true // déjà sous le sol au début du segment
	}
	// Le segment est court (moins d'un mètre) : une dichotomie suffit.
	lo, hi := 0.0, 1.0
	for range 30 {
		m := (lo + hi) / 2
		if dessus(a.Add(b.Sub(a).Mul(m))) > 0 {
			lo = m
		} else {
			hi = m
		}
	}
	return hi, true
}

// Plaque : cible ronde en acier, plate.
type Plaque struct {
	Centre  balistique.Vec3
	Normale balistique.Vec3 // perpendiculaire à la plaque (pas forcément unitaire)
	Rayon   float64
}

// PlaqueFaceA renvoie une plaque verticale tournée vers un point (le tireur).
func PlaqueFaceA(centre, tireur balistique.Vec3, rayon float64) Plaque {
	n := tireur.Sub(centre)
	n.Y = 0
	return Plaque{Centre: centre, Normale: n, Rayon: rayon}
}

// Traverse implémente balistique.Obstacle : la balle touche la plaque quand
// elle passe d'un côté à l'autre de son plan à moins d'un rayon du centre.
func (p Plaque) Traverse(a, b balistique.Vec3) (float64, bool) {
	da, db := a.Sub(p.Centre).Dot(p.Normale), b.Sub(p.Centre).Dot(p.Normale)
	if da == db || da*db > 0 {
		return 0, false
	}
	f := da / (da - db)
	if a.Add(b.Sub(a).Mul(f)).Sub(p.Centre).Norme() > p.Rayon {
		return 0, false
	}
	return f, true
}

// PointSurPlaque renvoie la position d'un impact sur la plaque, vue par le
// tireur placé du côté de la normale : écart à droite et en haut, en mètres.
func (p Plaque) PointSurPlaque(impact balistique.Vec3) (droite, haut float64) {
	n := p.Normale.Mul(1 / p.Normale.Norme())
	d := balistique.Vec3{X: n.Z, Z: -n.X} // droite du tireur, qui regarde vers −n
	if l := d.Norme(); l > 1e-9 {
		d = d.Mul(1 / l)
	} else {
		d = balistique.Vec3{Z: 1} // plaque posée à plat : est arbitraire
	}
	r := impact.Sub(p.Centre)
	return r.Dot(d), r.Dot(n.Vectoriel(d))
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
