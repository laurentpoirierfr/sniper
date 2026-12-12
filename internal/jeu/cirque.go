package jeu

import "math"

// L'air mince (chapitre 3) : à 3 000 m, au fond d'un cirque enneigé, sous
// le col. Sur la pente d'en face, les Hommes du Col ont monté un relais :
// un panneau solaire, une parabole, et le mât qui porte le boîtier radio
// par lequel le Collecteur parle à ses hommes de l'autre côté du col. Un
// homme le garde. On tire vers le haut, avec la .308 de Lina et sa table,
// calculée au niveau de la mer.

func planCirque() plan {
	const tx = -604 // sur un nœud de la grille
	v := grandeVallee(3000)
	v.PenteFond = 0
	// Un fond presque plat, puis la pente qui se redresse jusqu'au col.
	v.Profil = func(x float64) float64 {
		s := x - tx
		if s <= 0 {
			return 0
		}
		return 0.149*s + 0.00061*s*s
	}
	return plan{
		vallee:     v,
		table:      tx,
		drapeaux:   []float64{150, 300, 450, 560},
		decalDrap:  -40,
		conditions: Conditions{AltitudeM: 3000, TempC: -3, HumiditePct: 40, VentMS: 3.5, VentHeure: 2, Rafales: RafalesMoyennes, Neige: true},
		defaut:     [3]string{"308win", "", "tactique-525"},
		peupler:    peuplerCirque,
		tableMer:   true,
	}
}

// peuplerCirque pose le relais, tourné vers le tireur, et son gardien.
func peuplerCirque(p *Partie, tx float64) {
	face := func(x, z float64) float64 { return math.Atan2(p.Oeil.Z-z, p.Oeil.X-x) }
	at := func(nom, modele string, s, z float64) int {
		x := tx + s
		return p.poser(nom, modele, 1, x, z, face(x, z))
	}
	panneau := at("Le panneau solaire", "panneau", 460, -26)
	parabole := at("La parabole", "parabole", 540, 28)
	relais := at("Le relais", "relais", 610, -12)
	at("Le gardien du relais", "homme", 604, 5)

	p.viserObjet(panneau, "Le panneau solaire", 0, 0, 0.95, 0.25)
	p.viserObjet(parabole, "La parabole", 0.05, 0, 1.55, 0.25)
	p.viserObjet(relais, "Le boîtier du relais", 0.38, 0, 2.05, 0.18)
}
