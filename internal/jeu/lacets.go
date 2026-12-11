package jeu

import "math"

// La route en lacets (chapitre 2) : le tireur est au rebord d'une crête,
// au-dessus de la route qui descend vers la vallée. Les Hommes du Col ont
// barré le deuxième lacet avec des fûts ; leur pick-up est garé plus haut,
// leur radio et leur générateur sont posés au bord de la route. Le convoi
// de Pierres Claires attend plus bas.

// lacets : le milieu de la route, en (distance le long de l'axe depuis le
// tireur, décalage latéral), en m.
var lacets = [][2]float64{{120, -170}, {250, 160}, {360, -160}, {470, 160}, {590, -150}, {720, 150}, {860, -120}}

// surLacet renvoie le point du lacet k (de lacets[k] à lacets[k+1]) à la
// fraction t, et la direction du lacet (cap, en radians, dans le sens de la
// descente).
func surLacet(k int, t float64) (s, z, cap float64) {
	a, b := lacets[k], lacets[k+1]
	return a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1]), math.Atan2(b[1]-a[1], b[0]-a[0])
}

func planLacets() plan {
	const tx = -604
	v := grandeVallee(1992)
	v.PenteFond, v.DemiCouloir, v.HauteurParoi = 0, 240, 260
	v.Profil = func(x float64) float64 {
		s := x - tx
		if s <= 0 {
			return 0
		}
		return -250 * (1 - math.Exp(-s/500))
	}
	return plan{
		vallee:       v,
		table:        tx,
		aplanir:      2,
		sansTable:    true,
		drapeaux:     []float64{160, 330, 520},
		decalDrap:    200,
		cerfsVolants: true,
		conditions:   Conditions{AltitudeM: 2600, TempC: 9, HumiditePct: 35, VentMS: 4, VentHeure: 9, Rafales: RafalesMoyennes},
		defaut:       armeDefaut,
		peupler:      peuplerLacets,
	}
}

// peuplerLacets pose la route, le barrage, le matériel et le convoi.
func peuplerLacets(p *Partie, tx float64) {
	for _, l := range lacets {
		x, z := tx+l[0], l[1]
		p.Route = append(p.Route, vec{X: x, Y: p.Relief.Hauteur(x, z), Z: z})
	}
	// Le pick-up, garé au bord du premier lacet, le nez vers la descente.
	s, z, cap := surLacet(1, 0.45)
	nx, nz := -math.Sin(cap), math.Cos(cap) // en travers de la route
	pickup := p.poser("Le pick-up", "pickup", 1, tx+s+2.6*nx, z+2.6*nz, cap)

	// Le barrage : cinq fûts en travers du deuxième lacet, et deux hommes
	// du côté de la montée, qui regardent vers le convoi.
	s, z, cap = surLacet(2, 0.45)
	nx, nz = -math.Sin(cap), math.Cos(cap)
	ux, uz := math.Cos(cap), math.Sin(cap)
	for k := -2; k <= 2; k++ {
		o := 1.25 * float64(k)
		p.poser("Un fût", "fut", 1+(k+2)%2, tx+s+o*nx, z+o*nz, 0.4*float64(k))
	}
	hommes := []int{
		p.poser("Un homme du barrage", "homme", 1, tx+s-3*ux+1.6*nx, z-3*uz+1.6*nz, cap),
		p.poser("Un homme du barrage", "homme", 2, tx+s-4.5*ux-1.2*nx, z-4.5*uz-1.2*nz, cap+0.5),
	}
	// La radio et le générateur, posés sur le talus au bord du lacet.
	radio := p.poser("La radio", "radio", 1, tx+s+15, z-30, cap+math.Pi)
	gen := p.poser("Le générateur", "generateur", 1, tx+s+78, z-44, cap+2)

	// Derrière elles, vus du tireur, l'abri de bâche bleue et la tente du
	// barrage : on les repère de loin, avant de chercher ce qu'ils abritent.
	derriere := func(i int, recul float64) (x, z, cap float64) {
		o := p.Objets[i].Pied
		dx, dz := o.X-p.Oeil.X, o.Z-p.Oeil.Z
		l := math.Hypot(dx, dz)
		return o.X + recul*dx/l, o.Z + recul*dz/l, math.Atan2(dz, dx) + math.Pi
	}
	x, zz, c := derriere(radio, 2.6)
	p.poser("L'abri", "abri", 1, x, zz, c)
	x, zz, c = derriere(gen, 3.2)
	p.poser("La tente", "tente", 1, x, zz, c+math.Pi/2)

	// Le convoi, arrêté dans le lacet du dessous, le nez vers la montée.
	var camions []int
	for _, t := range []float64{0.72, 0.92} {
		s, z, cap := surLacet(4, t)
		camions = append(camions, p.poser("Un camion du convoi", "camion", 1, tx+s, z, cap+math.Pi))
	}

	_, _ = hommes, camions // la mission les retrouve par leur modèle

	// Les cibles : le moteur sous le capot, le poste de radio, le groupe.
	p.viserObjet(pickup, "Le moteur du pick-up", 1.95, 0, 0.95, 0.32)
	p.viserObjet(radio, "La radio", 0, 0, 0.53, 0.15)
	p.viserObjet(gen, "Le générateur", 0, 0, 0.3, 0.24)
}
