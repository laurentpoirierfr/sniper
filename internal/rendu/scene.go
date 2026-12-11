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
	if imp.Cible >= 0 && !p.Cibles[imp.Cible].Materiel() {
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
	face, eclair := peinture(p)
	bord := rl.NewColor(22, 22, 24, 255)
	bois := rl.NewColor(110, 82, 52, 255)
	for i, c := range p.Cibles {
		if c.Materiel() {
			continue // le modèle de l'objet est dessiné avec les autres
		}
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
		couleur := face
		if t0, ok := e.eclairs[i]; ok && p.Temps-t0 < 0.12 {
			couleur = eclair
		}
		// L'acier peint : la face, cerclée d'un bord noir, qui ressort sur les
		// fonds clairs comme sur les fonds sombres ; le dos reste brut. Face
		// et bord sont dans le même plan sans se recouvrir : au loin, la
		// profondeur ne départagerait pas deux disques à quelques mm.
		hh := tourner(h, droite, c.Angle)
		anneau(centre, droite, hh, nn, 0, r*0.84, couleur)
		anneau(centre, droite, hh, nn, r*0.84, r, bord)
		anneau(centre, droite, hh, nn.Mul(-1), 0, r, rl.NewColor(70, 74, 80, 255))

		// Traces de plomb, peintes sur la face : sans test de profondeur,
		// pour la même raison.
		rl.DrawRenderBatchActive()
		rl.DisableDepthTest()
		for _, m := range e.marques {
			if m.cible == i {
				q := centre.Add(droite.Mul(m.droite)).Add(hh.Mul(m.hautM))
				anneau(q, droite, hh, nn, 0, 0.012+r*0.04, rl.NewColor(120, 122, 128, 255))
			}
		}
		rl.DrawRenderBatchActive()
		rl.EnableDepthTest()
	}
}

// anneau dessine dans le plan (droite, haut) autour de c la couronne de
// rayons r0 à r1 (r0 = 0 : un disque), visible seulement du côté vers
// lequel pointe vers (les faces arrière ne sont pas dessinées).
func anneau(c, droite, haut, vers vec, r0, r1 float64, couleur rl.Color) {
	// Triangles dans le sens trigonométrique vus du côté de vers.
	pv := vec{X: droite.Y*haut.Z - droite.Z*haut.Y, Y: droite.Z*haut.X - droite.X*haut.Z, Z: droite.X*haut.Y - droite.Y*haut.X}
	devant := pv.Dot(vers) > 0
	const n = 32
	p := func(r float64, k int) rl.Vector3 {
		a := 2 * math.Pi * float64(k) / n
		return v3(c.Add(droite.Mul(r * math.Cos(a))).Add(haut.Mul(r * math.Sin(a))))
	}
	tri := func(a, b, d rl.Vector3) {
		if devant {
			rl.DrawTriangle3D(a, b, d, couleur)
		} else {
			rl.DrawTriangle3D(a, d, b, couleur)
		}
	}
	for k := range n {
		b0, b1 := p(r1, k), p(r1, k+1)
		if r0 == 0 {
			tri(v3(c), b0, b1)
			continue
		}
		a0, a1 := p(r0, k), p(r0, k+1)
		tri(a0, b0, b1)
		tri(a0, b1, a1)
	}
}

// peinture renvoie la couleur des plaques et celle de l'éclair d'un impact.
// Comme sur un vrai stand, l'acier est repeint pour trancher sur le fond :
// en blanc d'ordinaire, en orange vif sur la neige, où le blanc disparaît.
func peinture(p *jeu.Partie) (face, eclair rl.Color) {
	if p.Conditions.Neige {
		return rl.NewColor(255, 112, 24, 255), rl.NewColor(255, 236, 150, 255)
	}
	return rl.NewColor(240, 238, 230, 255), rl.NewColor(255, 190, 40, 255)
}

// dessinerDrapeaux : le drapeau se lève avec la force du vent et flotte.
func dessinerDrapeaux(p *jeu.Partie) {
	for k, d := range p.Drapeaux {
		// Le vent de sa zone, quand il change le long de la ligne de tir.
		v, prov := p.VentA(d.Pied).Au(p.Temps)
		vers := balistique.Direction(prov + 180) // le vent souffle vers là
		cote := vec{X: -vers.Z, Z: vers.X}
		angle := math.Min(85, 12+v*16) * math.Pi / 180
		if d.CerfVolant {
			dessinerCerfVolant(p, d, k, v, vers)
			continue
		}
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
