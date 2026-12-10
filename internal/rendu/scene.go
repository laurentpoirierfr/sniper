package rendu

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
)

type vec = balistique.Vec3

func v3(v vec) rl.Vector3 { return rl.NewVector3(float32(v.X), float32(v.Y), float32(v.Z)) }

var haut = vec{Y: 1}

// tourner fait tourner v autour de l'axe unitaire a, d'un angle en radians (Rodrigues).
func tourner(v, a vec, angle float64) vec {
	c, s := math.Cos(angle), math.Sin(angle)
	return v.Mul(c).Add(a.Vectoriel(v).Mul(s)).Add(a.Mul(a.Dot(v) * (1 - c)))
}

// marque : trace de plomb sur une plaque, en coordonnées de la plaque.
type marque struct {
	cible         int
	droite, hautM float64
}

// poussiere : nuage soulevé par une balle dans la terre.
type poussiere struct {
	pos   vec
	debut float64
}

// effets : ce qui reste visible après les tirs.
type effets struct {
	marques    []marque
	poussieres []poussiere
	eclairs    map[int]float64 // cible → instant de l'impact, pour l'éclat
}

func (e *effets) impact(p *jeu.Partie, imp jeu.Impact) {
	if imp.Cible >= 0 {
		d, h := p.Cibles[imp.Cible].Plaque.PointSurPlaque(imp.Pos)
		e.marques = append(e.marques, marque{imp.Cible, d, h})
		if e.eclairs == nil {
			e.eclairs = map[int]float64{}
		}
		e.eclairs[imp.Cible] = imp.Temps
		return
	}
	e.poussieres = append(e.poussieres, poussiere{imp.Pos, imp.Temps})
	if len(e.poussieres) > 30 {
		e.poussieres = e.poussieres[1:]
	}
}

// repere renvoie la base d'une plaque : droite et haut vus du tireur, normale.
func repere(c jeu.Cible) (droite, h, n vec) {
	n = c.Plaque.Normale.Mul(1 / c.Plaque.Normale.Norme())
	droite = vec{X: n.Z, Z: -n.X}
	droite = droite.Mul(1 / droite.Norme())
	return droite, n.Vectoriel(droite), n
}

// dessinerCibles : portique, chaînes et plaque qui se balance.
func dessinerCibles(p *jeu.Partie, e *effets) {
	acier := rl.NewColor(70, 74, 80, 255)
	bois := rl.NewColor(110, 82, 52, 255)
	for i, c := range p.Cibles {
		droite, h, n := repere(c)
		r := c.Plaque.Rayon
		pivot := c.Plaque.Centre.Add(h.Mul(r + 0.25))
		// Portique : deux poteaux et une traverse.
		for _, s := range []float64{-1, 1} {
			pied := c.Pied.Add(droite.Mul(s * (r + 0.3)))
			sommet := pied.Add(haut.Mul(pivot.Y - c.Pied.Y + 0.05))
			rl.DrawCylinderEx(v3(pied), v3(sommet), 0.03, 0.03, 6, bois)
		}
		g, d := pivot.Add(droite.Mul(-(r + 0.3))), pivot.Add(droite.Mul(r+0.3))
		rl.DrawCylinderEx(v3(g), v3(d), 0.025, 0.025, 6, bois)

		// La plaque tourne autour de la traverse.
		rot := func(q vec) vec { return pivot.Add(tourner(q.Sub(pivot), droite, c.Angle)) }
		centre := rot(c.Plaque.Centre)
		nn := tourner(n, droite, c.Angle)
		for _, s := range []float64{-0.5, 0.5} {
			accroche := rot(c.Plaque.Centre.Add(droite.Mul(s * r)).Add(h.Mul(r * 0.85)))
			rl.DrawLine3D(v3(pivot.Add(droite.Mul(s*r))), v3(accroche), rl.DarkGray)
		}
		couleur := acier
		if t0, ok := e.eclairs[i]; ok && p.Temps-t0 < 0.12 {
			couleur = rl.NewColor(235, 235, 225, 255)
		}
		rl.DrawCylinderEx(v3(centre.Sub(nn.Mul(0.006))), v3(centre.Add(nn.Mul(0.006))), float32(r), float32(r), 32, couleur)

		// Traces de plomb, juste devant la face.
		hh := tourner(h, droite, c.Angle)
		for _, m := range e.marques {
			if m.cible == i {
				q := centre.Add(droite.Mul(m.droite)).Add(hh.Mul(m.hautM)).Add(nn.Mul(0.008))
				rl.DrawCylinderEx(v3(q), v3(q.Add(nn.Mul(0.001))), float32(0.012+r*0.04), 0.01, 10, rl.NewColor(150, 152, 156, 255))
			}
		}
	}
}

// dessinerDrapeaux : le drapeau se lève avec la force du vent et flotte.
func dessinerDrapeaux(p *jeu.Partie) {
	v, prov := p.Vent.Au(p.Temps)
	vers := balistique.Direction(prov + 180) // le vent souffle vers là
	cote := vec{X: -vers.Z, Z: vers.X}
	angle := math.Min(85, 12+v*16) * math.Pi / 180
	for k, d := range p.Drapeaux {
		sommet := d.Pied.Add(haut.Mul(d.Hauteur))
		rl.DrawCylinderEx(v3(d.Pied), v3(sommet), 0.025, 0.02, 6, rl.NewColor(120, 120, 115, 255))
		long := 0.9
		battement := 0.06 * math.Min(v, 6) * math.Sin(p.Temps*9+float64(k)*1.7)
		pointe := sommet.Add(vers.Mul(long * math.Sin(angle))).Add(haut.Mul(-0.2 - long*math.Cos(angle))).Add(cote.Mul(battement))
		bas := sommet.Add(haut.Mul(-0.4))
		rouge := rl.NewColor(200, 64, 40, 255)
		rl.DrawTriangle3D(v3(sommet), v3(bas), v3(pointe), rouge)
		rl.DrawTriangle3D(v3(sommet), v3(pointe), v3(bas), rouge) // l'autre face
	}
}

// dessinerTable : la table de tir de Grigori, devant le tireur.
func dessinerTable(p *jeu.Partie, poste *rl.Model) {
	if p.SansTable {
		return
	}
	sol := p.Oeil.Y - 1.25
	if poste != nil {
		// Le poste de tir de Blender : table, sacs de sable, caisse, carnet.
		rl.DrawModel(*poste, rl.NewVector3(float32(p.Oeil.X), float32(sol), float32(p.Oeil.Z)), 1, rl.White)
		return
	}
	devant := balistique.Direction(0)
	c := p.Oeil.Add(devant.Mul(0.55))
	plateau := rl.NewColor(122, 92, 60, 255)
	rl.DrawCube(rl.NewVector3(float32(c.X), float32(sol+0.82), float32(c.Z)), 0.9, 0.06, 1.4, plateau)
	for _, dx := range []float64{-0.38, 0.38} {
		for _, dz := range []float64{-0.62, 0.62} {
			rl.DrawCube(rl.NewVector3(float32(c.X+dx), float32(sol+0.4), float32(c.Z+dz)), 0.06, 0.8, 0.06, plateau)
		}
	}
}

// dessinerBalle : la balle et sa trace dans l'air, qui s'efface après
// l'impact. Quand la caméra la suit, la trace n'est pas dessinée : elle
// passerait juste devant l'objectif.
func dessinerBalle(p *jeu.Partie, modele *rl.Model, suivie bool, depuisImpact float64) {
	opacite := float32(1)
	if p.Balle == nil {
		opacite = float32(math.Max(0, 1-depuisImpact/0.6))
	}
	if suivie {
		opacite = 0
	}
	for i := 1; i < len(p.Trace) && opacite > 0; i++ {
		a := float32(i) / float32(len(p.Trace))
		rl.DrawLine3D(v3(p.Trace[i-1]), v3(p.Trace[i]), rl.Fade(rl.NewColor(230, 230, 220, 255), (0.15+0.5*a)*opacite))
	}
	if p.Balle == nil || modele == nil {
		return
	}
	// La balle en vraie grandeur, pointe dans le sens du vol, qui est à
	// peu près celui de son axe (la balle stable suit sa trajectoire).
	v := p.Balle.Vel.Mul(1 / p.Balle.Vel.Norme())
	axe, angle := orienter(v)
	rl.DrawModelEx(*modele, v3(p.Balle.Pos), axe, angle, rl.NewVector3(1, 1, 1), rl.White)
}

// dessinerPoussieres : nuages qui grossissent et s'effacent en deux secondes.
func dessinerPoussieres(p *jeu.Partie, e *effets) {
	for _, d := range e.poussieres {
		age := p.Temps - d.debut
		if age > 2 {
			continue
		}
		a := float32(0.55 * (1 - age/2))
		// Sous la pluie, une gerbe de boue basse au lieu d'un nuage de poussière.
		couleur, monte := rl.NewColor(196, 170, 128, 255), 0.35
		switch {
		case p.Conditions.Neige: // une gerbe de neige poudreuse
			couleur, monte = rl.NewColor(240, 243, 247, 255), 0.45
		case p.Conditions.Pluie > jeu.SansPluie:
			couleur, monte = rl.NewColor(92, 76, 60, 255), 0.12
		}
		for k := range 5 {
			ang := float64(k) * 2 * math.Pi / 5
			off := vec{X: math.Cos(ang) * 0.12 * age, Y: 0.05 + monte*age*float64(k%3+1)/3, Z: math.Sin(ang) * 0.12 * age}
			rl.DrawSphere(v3(d.pos.Add(off)), float32(0.06+0.22*age), rl.Fade(couleur, a))
		}
	}
}
