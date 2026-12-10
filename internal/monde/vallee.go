package monde

import "math"

// Vallee décrit une vallée générée : un fond qui monte doucement vers le sud,
// des parois de chaque côté (est et ouest) et un relief irrégulier.
type Vallee struct {
	Graine       uint64
	Points       int     // points par côté de la grille (129 → 128 mailles)
	Pas          float64 // mètres entre deux points
	PenteFond    float64 // montée du fond vers le sud, en m/m (0,04 = 4 %)
	HauteurParoi float64 // hauteur des parois au bord de la grille, en m
	DemiCouloir  float64 // demi-largeur du couloir de fond peu accidenté, en m
}

// Niveaux de la quantification des altitudes, ceux d'une image en niveaux de gris.
const Niveaux = 255

// Generer construit la grille de la vallée, centrée sur l'origine.
// Les altitudes sont quantifiées sur 256 niveaux entre le minimum et le
// maximum, pour que l'image de hauteurs du rendu donne exactement le même sol.
func (v Vallee) Generer() *Grille {
	n := v.Points
	demi := v.Pas * float64(n-1) / 2
	g := &Grille{X0: -demi, Z0: -demi, Pas: v.Pas, NX: n, NZ: n, H: make([]float64, n*n)}
	for i := range n {
		for j := range n {
			x, z := g.X0+float64(i)*v.Pas, g.Z0+float64(j)*v.Pas
			// Le fond monte vers le sud (X négatif).
			h := -v.PenteFond * x
			// Les parois : de plus en plus raides en s'éloignant de l'axe.
			e := math.Abs(z) / demi
			h += v.HauteurParoi * math.Pow(e, 2.2)
			// Relief : faible dans le couloir de tir, fort sur les parois.
			ampl := 0.3 + 14*lisse(v.DemiCouloir, demi, math.Abs(z))
			h += ampl * bruit(v.Graine, x/60, z/60)
			h += 0.25 * ampl * bruit(v.Graine+1, x/15, z/15)
			g.H[i*n+j] = h
		}
	}
	quantifier(g)
	return g
}

// Aplanir met le sol à l'altitude actuelle du point (x, z) dans un rayon donné,
// avec une transition douce jusqu'à deux fois ce rayon. La grille est
// requantifiée ensuite.
func (g *Grille) Aplanir(x, z, rayon float64) {
	cible := g.Hauteur(x, z)
	for i := range g.NX {
		for j := range g.NZ {
			d := math.Hypot(g.X0+float64(i)*g.Pas-x, g.Z0+float64(j)*g.Pas-z)
			f := 1 - lisse(rayon, 2*rayon, d)
			k := i*g.NZ + j
			g.H[k] += (cible - g.H[k]) * f
		}
	}
	quantifier(g)
}

// quantifier arrondit chaque altitude à l'un des 256 niveaux entre le minimum et le maximum.
func quantifier(g *Grille) {
	bas, haut := g.Etendue()
	if haut <= bas {
		return
	}
	pas := (haut - bas) / Niveaux
	for k, h := range g.H {
		g.H[k] = bas + math.Round((h-bas)/pas)*pas
	}
}

// lisse vaut 0 avant a, 1 après b, et passe de l'un à l'autre en douceur.
func lisse(a, b, x float64) float64 {
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

// bruit : bruit de valeur lissé, entre -1 et 1, déterministe pour une graine.
func bruit(graine uint64, x, z float64) float64 {
	x0, z0 := math.Floor(x), math.Floor(z)
	tx, tz := x-x0, z-z0
	tx, tz = tx*tx*(3-2*tx), tz*tz*(3-2*tz)
	v := func(dx, dz float64) float64 { return hachage(graine, int64(x0+dx), int64(z0+dz)) }
	a := v(0, 0) + (v(1, 0)-v(0, 0))*tx
	b := v(0, 1) + (v(1, 1)-v(0, 1))*tx
	return a + (b-a)*tz
}

// hachage renvoie une valeur pseudo-aléatoire entre -1 et 1 pour un point entier.
func hachage(graine uint64, x, z int64) float64 {
	h := graine*0x9E3779B97F4A7C15 ^ uint64(x)*0xBF58476D1CE4E5B9 ^ uint64(z)*0x94D049BB133111EB
	h ^= h >> 31
	h *= 0xD6E8FEB86659FD93
	h ^= h >> 32
	return float64(h>>11)/float64(1<<53)*2 - 1
}
