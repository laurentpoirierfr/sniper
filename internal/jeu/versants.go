package jeu

import "math"

// Vallée contre vallée (chapitre 5) : Lina tire d'un versant à l'autre, par
// un après-midi chaud, au-dessus du fond où coule la rivière de la
// centrale. En face, à plus de 1 200 m, les Hommes du Col ont monté une
// mitrailleuse qui tient la centrale et la route, avec leur générateur et
// leur pick-up. Trois vents : sur notre versant, au fond, à contre-sens,
// et en face. Plus loin encore, sur la crête, un homme les regarde faire.

// largeurVallee : la distance, le long de l'axe, du poste au pied du
// versant d'en face.
const largeurVallee = 1300

func planVersants() plan {
	const tx = -700
	v := grandeVallee(1205)
	v.Points, v.Pas = 256, 10 // 2,5 km de côté
	v.PenteFond, v.HauteurParoi, v.DemiCouloir = 0, 360, 260
	// Le fond, 230 m sous le poste, puis le versant d'en face qui monte.
	v.Profil = func(x float64) float64 {
		s := x - tx
		switch {
		case s <= 0:
			return 0
		case s <= largeurVallee:
			return -230 * math.Sin(math.Pi*s/largeurVallee)
		default:
			return 0.55 * (s - largeurVallee)
		}
	}
	return plan{
		vallee:     v,
		table:      tx,
		drapeaux:   []float64{150, 330, 560, 800, 1050, 1180},
		decalDrap:  -45,
		conditions: Conditions{AltitudeM: 1900, TempC: 24, HumiditePct: 20, Rafales: RafalesMoyennes},
		zones: []zonePlan{
			{jusqua: 380, vitesse: 3, heure: 10},  // notre versant : le vent descend, de la gauche
			{jusqua: 1060, vitesse: 6, heure: 3},  // le fond : il remonte la rivière, de la droite
			{jusqua: 1e9, vitesse: 2.5, heure: 9}, // en face : de la gauche, faible
		},
		defaut:  [3]string{"338lm", "300", "tactique-525"},
		peupler: peuplerVersants,
	}
}

// peuplerVersants pose la position d'en face, tournée vers nous, et l'homme
// de la crête.
func peuplerVersants(p *Partie, tx float64) {
	face := func(x, z float64) float64 { return math.Atan2(p.Oeil.Z-z, p.Oeil.X-x) }
	at := func(nom, modele string, variante int, s, z float64) int {
		x := tx + s
		return p.poser(nom, modele, variante, x, z, face(x, z))
	}
	mitrailleuse := at("La mitrailleuse", "mitrailleuse", 1, 1240, -30)
	at("Un servant", "homme", 1, 1246, -24)
	gen := at("Le générateur", "generateur", 1, 1330, 22)
	// Le pick-up, garé de travers : on voit son flanc, le capot à droite.
	pickup := p.poser("Le pick-up", "pickup", 1, tx+1425, -6, face(tx+1425, -6)+math.Pi/2)
	at("L'homme de la crête", "homme", 2, 1640, 40)

	p.viserObjet(mitrailleuse, "La mitrailleuse", -0.15, 0, 0.72, 0.35)
	p.viserObjet(gen, "Le générateur", 0, 0, 0.3, 0.3)
	p.viserObjet(pickup, "Le moteur du pick-up", 1.95, 0, 0.95, 0.35)
}
