package monde

import (
	"math"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

// Arbre : un conifère. Seul le tronc arrête la balle ; les branches et les
// aiguilles la laissent passer, mais cachent la vue.
type Arbre struct {
	Pied     balistique.Vec3
	Rayon    float64 // rayon du tronc, en m
	Hauteur  float64 // hauteur totale, en m
	Couronne float64 // rayon des branches basses, en m
}

// Traverse implémente balistique.Obstacle : le segment [a, b] coupe-t-il le
// tronc, un cylindre vertical ?
func (t Arbre) Traverse(a, b balistique.Vec3) (float64, bool) {
	dx, dz := b.X-a.X, b.Z-a.Z
	fx, fz := a.X-t.Pied.X, a.Z-t.Pied.Z
	qa := dx*dx + dz*dz
	if qa == 0 {
		return 0, false
	}
	qb := 2 * (fx*dx + fz*dz)
	qc := fx*fx + fz*fz - t.Rayon*t.Rayon
	disc := qb*qb - 4*qa*qc
	if disc < 0 {
		return 0, false
	}
	f := (-qb - math.Sqrt(disc)) / (2 * qa)
	if f < 0 || f > 1 {
		return 0, false
	}
	y := a.Y + f*(b.Y-a.Y)
	if y < t.Pied.Y || y > t.Pied.Y+0.9*t.Hauteur {
		return 0, false
	}
	return f, true
}

// Bloc : un bâtiment, une boîte alignée sur les axes.
type Bloc struct {
	Min, Max balistique.Vec3
	// Pour le rendu : le type de bâtiment (voir jeu.TypesImmeubles) et son
	// orientation, en quarts de tour autour de la verticale.
	Type, Quart int
}

// Traverse implémente balistique.Obstacle (méthode des tranches).
func (k Bloc) Traverse(a, b balistique.Vec3) (float64, bool) {
	t0, t1 := 0.0, 1.0
	for _, ax := range [3][4]float64{
		{a.X, b.X, k.Min.X, k.Max.X},
		{a.Y, b.Y, k.Min.Y, k.Max.Y},
		{a.Z, b.Z, k.Min.Z, k.Max.Z},
	} {
		o, d, lo, hi := ax[0], ax[1]-ax[0], ax[2], ax[3]
		if d == 0 {
			if o < lo || o > hi {
				return 0, false
			}
			continue
		}
		ta, tb := (lo-o)/d, (hi-o)/d
		if ta > tb {
			ta, tb = tb, ta
		}
		t0, t1 = math.Max(t0, ta), math.Min(t1, tb)
		if t0 > t1 {
			return 0, false
		}
	}
	return t0, true
}

// Contient dit si un point est dans le bloc.
func (k Bloc) Contient(p balistique.Vec3) bool {
	return p.X >= k.Min.X && p.X <= k.Max.X && p.Y >= k.Min.Y && p.Y <= k.Max.Y && p.Z >= k.Min.Z && p.Z <= k.Max.Z
}

// Boite : une chose posée au sol et tournée autour de la verticale (un
// véhicule, une caisse, un homme debout).
type Boite struct {
	Centre balistique.Vec3
	// Demi : demi-longueur (le long de l'avant), demi-hauteur, demi-largeur.
	Demi balistique.Vec3
	// Cap : vers où regarde l'avant, en radians depuis +X vers +Z.
	Cap float64
}

// local ramène un point dans le repère de la boîte : X vers l'avant, Y en
// haut, Z en travers.
func (k Boite) local(p balistique.Vec3) balistique.Vec3 {
	d := p.Sub(k.Centre)
	c, s := math.Cos(k.Cap), math.Sin(k.Cap)
	return balistique.Vec3{X: d.X*c + d.Z*s, Y: d.Y, Z: -d.X*s + d.Z*c}
}

// Traverse implémente balistique.Obstacle : dans le repère de la boîte,
// c'est un bloc aligné sur les axes.
func (k Boite) Traverse(a, b balistique.Vec3) (float64, bool) {
	return Bloc{Min: k.Demi.Mul(-1), Max: k.Demi}.Traverse(k.local(a), k.local(b))
}

// Contient dit si un point est dans la boîte.
func (k Boite) Contient(p balistique.Vec3) bool {
	return Bloc{Min: k.Demi.Mul(-1), Max: k.Demi}.Contient(k.local(p))
}

// Rocher : un bloc de pierre, un ellipsoïde aplati en partie enterré.
type Rocher struct {
	Centre balistique.Vec3
	Rayon  float64 // demi-largeur, en m
	Aplat  float64 // demi-hauteur / demi-largeur
}

// Traverse implémente balistique.Obstacle : on ramène l'ellipsoïde à une
// sphère unité en divisant les hauteurs par l'aplatissement.
func (r Rocher) Traverse(a, b balistique.Vec3) (float64, bool) {
	unite := func(p balistique.Vec3) balistique.Vec3 {
		q := p.Sub(r.Centre)
		return balistique.Vec3{X: q.X / r.Rayon, Y: q.Y / (r.Rayon * r.Aplat), Z: q.Z / r.Rayon}
	}
	pa, pb := unite(a), unite(b)
	d := pb.Sub(pa)
	qa := d.Dot(d)
	if qa == 0 {
		return 0, false
	}
	qb := 2 * pa.Dot(d)
	qc := pa.Dot(pa) - 1
	disc := qb*qb - 4*qa*qc
	if disc < 0 {
		return 0, false
	}
	f := (-qb - math.Sqrt(disc)) / (2 * qa)
	if f < 0 || f > 1 {
		return 0, false
	}
	return f, true
}
