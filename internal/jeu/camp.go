package jeu

import "math"

// Nuit sans lune (chapitre 4) : les Hommes du Col retiennent quatre
// démineurs de Pierres Claires dans une tente, au fond d'un camp, au creux
// de la vallée. Deux projecteurs éclairent le camp ; deux gardes veillent
// au feu, la radio à côté d'eux. Lina, sur une butte, à la VSS : éteindre
// les projecteurs, faire taire la radio, sans qu'une balle tombe près du
// feu. La 9×39 subsonique est lente : à 200 m, elle tombe de près de 2 m.

func planCamp() plan {
	const tx = -604 // sur un nœud de la grille
	v := grandeVallee(404)
	v.PenteFond = 0
	// La butte du tireur domine un peu le creux où est le camp.
	v.Profil = func(x float64) float64 {
		s := x - tx
		if s <= 0 {
			return 0
		}
		return -14 * (1 - math.Exp(-s/110))
	}
	return plan{
		vallee:     v,
		table:      tx,
		sansTable:  true,
		conditions: Conditions{AltitudeM: 2200, TempC: 2, HumiditePct: 55, VentMS: 1.5, VentHeure: 3, Rafales: RafalesLegeres, Nuit: true},
		defaut:     [3]string{"9x39", "", "pso1-1"},
		peupler:    peuplerCamp,
	}
}

// Les lumières du camp : un projecteur éclaire comme le jour sur quelques
// mètres ; le feu, orangé, à peine plus loin que les gardes ; la lanterne
// posée près de la radio, juste ce qu'il faut pour la voir.
var (
	lumiereProjecteur = [3]float64{2.2, 2.0, 1.6}
	lumiereFeu        = [3]float64{1.5, 0.8, 0.35}
	lumiereLanterne   = [3]float64{1.4, 1.0, 0.5}
)

// peuplerCamp pose le camp : la tente, les projecteurs, le feu, les gardes
// et la radio.
func peuplerCamp(p *Partie, tx float64) {
	vers := func(x, z, cx, cz float64) float64 { return math.Atan2(cz-z, cx-x) }
	sol := func(s, z float64) vec { return vec{X: tx + s, Y: p.Relief.Hauteur(tx+s, z), Z: z} }

	tente := sol(262, 14)
	feu := sol(210, 16)
	p.poser("La tente des démineurs", "tente", 1, tente.X, tente.Z, vers(tente.X, tente.Z, feu.X, feu.Z))

	// Les projecteurs, tournés vers la tente et vers le chemin du camp.
	projecteur := func(nom string, s, z float64, vise vec) int {
		x := tx + s
		i := p.poser(nom, "projecteur", 1, x, z, vers(x, z, vise.X, vise.Z))
		pos := p.Objets[i].point(0.3, 0, 3.3)
		dir := vise.Sub(pos)
		p.Lumieres = append(p.Lumieres, Lumiere{Pos: pos, Couleur: lumiereProjecteur, Portee: 8, Objet: i, Dir: dir.Mul(1 / dir.Norme()), Ouverture: 0.55})
		return i
	}
	pt := projecteur("Le projecteur de la tente", 248, 2, tente)
	pm := projecteur("Le projecteur du mât", 172, -18, sol(200, 4))

	// Le feu, et les deux gardes qui le regardent.
	p.Lumieres = append(p.Lumieres, Lumiere{Pos: feu.Add(vec{Y: 0.6}), Couleur: lumiereFeu, Portee: 4, Objet: -1, Feu: true})
	for k, g := range [][2]float64{{208, 18.5}, {212.5, 14}} {
		x := tx + g[0]
		p.poser("Un garde", "homme", 1+k, x, g[1], vers(x, g[1], feu.X, feu.Z))
	}
	// La radio, sur sa caisse, à quelques pas du feu.
	radio := p.poser("La radio", "radio", 1, tx+214, 9, vers(tx+214, 9, p.Oeil.X, p.Oeil.Z))
	// La lanterne du radio, posée par terre à côté de la caisse.
	p.Lumieres = append(p.Lumieres, Lumiere{Pos: p.Objets[radio].point(0.2, -0.55, 0.25), Couleur: lumiereLanterne, Portee: 1.4, Objet: -1})

	p.viserObjet(pm, "Le projecteur du mât", 0.05, 0, 3.3, 0.2)
	p.viserObjet(radio, "La radio", 0, 0, 0.53, 0.15)
	p.viserObjet(pt, "Le projecteur de la tente", 0.05, 0, 3.3, 0.2)
}

// feuDuCamp renvoie la position du feu, s'il y en a un.
func (p *Partie) feuDuCamp() (vec, bool) {
	for _, l := range p.Lumieres {
		if l.Feu {
			return l.Pos, true
		}
	}
	return vec{}, false
}
