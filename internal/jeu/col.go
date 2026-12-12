package jeu

import "math"

// L'Écho (chapitre 6) : au col, à 3 400 m, sous la neige. Le vent
// s'engouffre dans le couloir entre les deux épaules du col. Sur l'épaule
// d'en face, à près de 800 m, Youssef est couché derrière son fusil, sa
// radio à côté de lui : c'est par elle que les Hommes du Col sauront quand
// le convoi monte. On ne tire jamais sur lui : on le repère, on fait taire
// la radio, puis on choisit : briser son fusil, ou baisser le sien.

func planCol() plan {
	const tx = -604 // sur un nœud de la grille
	v := grandeVallee(3400)
	v.PenteFond, v.DemiCouloir = 0, 140
	// L'ensellement du col, puis l'épaule d'en face qui remonte.
	v.Profil = func(x float64) float64 {
		s := x - tx
		switch {
		case s <= 0:
			return 0
		case s <= 700:
			return -55 * math.Sin(math.Pi*s/700)
		default:
			return 0.25 * (s - 700)
		}
	}
	return plan{
		vallee:     v,
		table:      tx,
		drapeaux:   []float64{120, 300, 450, 600, 740},
		decalDrap:  -35,
		conditions: Conditions{AltitudeM: 3400, TempC: -8, HumiditePct: 50, Rafales: RafalesFortes, Neige: true},
		zones: []zonePlan{
			{jusqua: 180, vitesse: 4, heure: 3},   // notre épaule : de la droite
			{jusqua: 620, vitesse: 8.5, heure: 2}, // le couloir : il siffle, de l'avant droit
			{jusqua: 1e9, vitesse: 3.5, heure: 4}, // son épaule : abritée, de l'arrière droit
		},
		defaut:  [3]string{"338lm", "300", "tactique-525"},
		peupler: peuplerCol,
	}
}

// peuplerCol pose Youssef, couché face à nous derrière deux sacs de
// sable, son fusil posé dessus et sa radio à côté ; le reflet de sa
// lunette.
//
// Le dernier tir doit rester juste : la cible est la cloche de sa lunette,
// à 46 cm du sol, et Youssef, couché, ne dépasse pas 40 cm ; une balle qui
// la manque de côté passe au-dessus de lui, une balle basse finit dans les
// sacs ou dans le fusil.
func peuplerCol(p *Partie, tx float64) {
	x, z := tx+780, 18.0
	cap := math.Atan2(p.Oeil.Z-z, p.Oeil.X-x)
	// Son poste, creusé à plat dans la pente : sur la pente, sa tête
	// dépasserait la ligne qui frôle son fusil.
	p.Relief.Aplanir(x, z, 4)
	youssef := p.poser("Youssef", "couche", 1, x, z, cap)
	y := p.Objets[youssef]
	at := func(nom, modele string, dx, dy float64) int {
		q := y.point(dx, dy, 0)
		return p.poser(nom, modele, 1, q.X, q.Z, cap)
	}
	at("Les sacs de l'Écho", "sacs", 1.2, 0)
	fusil := at("Le fusil de l'Écho", "arme", 1.15, 0)
	radio := at("La radio de l'Écho", "radio", 0.3, 2.2)

	f := p.Objets[fusil]
	p.Reflets = append(p.Reflets, Reflet{Pos: f.point(0.255, 0, 0.46), Periode: 7, Duree: 0.6, Phase: 2})
	p.viserObjet(radio, "La radio", 0, 0, 0.53, 0.16)
	p.viserObjet(fusil, "Son fusil", 0.25, 0, 0.46, 0.08)
}

// lEcho : le chapitre 6. Repérer Youssef au reflet de sa lunette, faire
// taire sa radio, puis choisir : son fusil, ou rien.
func lEcho(p *Partie) *Mission {
	g := func(t string) Replique { return Replique{"Grigori", t} }
	l := func(t string) Replique { return Replique{"Lina", t} }
	var youssef, radio, fusil int
	for i, o := range p.Objets {
		if o.Modele == "couche" {
			youssef = i
		}
	}
	for i, c := range p.Cibles {
		switch p.Objets[c.Objet].Modele {
		case "radio":
			radio = i
		case "arme":
			fusil = i
		}
	}
	tete := p.Objets[youssef].point(0.85, 0, 0.29)
	m := &Mission{
		ID: "chapitre6", Titre: "L'Écho",
		Cartouches: 8,
		Briefing: []Replique{
			g("Le col. Le vent y passe comme l'eau dans une gorge : il ne fait que ça."),
			l("Il est là ?"),
			g("Depuis l'aube. Il attend son vent, comme je le lui ai appris."),
			g("Cherche le reflet. Le soleil a tourné : sa lunette brille, une fois, puis plus rien. Garde-le dans la tienne."),
			l("Et après ?"),
			g("Sa radio. Tant qu'elle parle, les hommes du Collecteur sauront quand le convoi monte."),
			g("Trois vents : le nôtre, celui du couloir qui siffle, et le sien, à l'abri. Le conseil ne connaît que le nôtre."),
			g("Lui, on ne le touche pas. Tu m'entends, Lina ? Lui, non."),
		},
		Objectifs: []Objectif{
			{Texte: "Repérer l'Écho", Cible: -1, Observe: &Observation{Point: tete, Rayon: 1.5, Duree: 2}},
			{Texte: "Faire taire sa radio", Cible: radio},
			{Texte: "Briser son fusil, ou baisser le tien", Cible: fusil},
		},
		Choix:      true,
		Ripostes:   []int{1, 3},
		RipostePos: vec{X: p.Oeil.X + 0.85, Y: p.Relief.Hauteur(p.Oeil.X+0.85, p.Oeil.Z) + 1.05, Z: p.Oeil.Z + 0.05},
		Repliques: []Declencheur{
			{Quand: Repere, Cible: 0, Repliques: []Replique{
				g("Là. Sous le rocher fendu, couché derrière son fusil."),
				l("Il nous voit ?"),
				g("Depuis le début."),
			}},
			{Quand: Riposte, Repliques: []Replique{
				l("Le sac a sauté, à un mètre de moi. Je n'ai pas entendu le coup."),
				g("Personne ne l'entend jamais. C'est pour ça qu'on l'appelle l'Écho."),
				g("Il ne manque pas, Lina. Il répond : il te dit qu'il te voit. Pas plus."),
			}},
			{Quand: Manque, Repliques: []Replique{g("Le couloir l'a prise. Regarde les drapeaux du milieu, pas les nôtres.")}},
			{Quand: ManqueHaut, Repliques: []Replique{g("Haut. Là-haut, l'air ne porte rien : c'est ta hausse.")}},
			{Quand: ManqueBas, Repliques: []Replique{g("Bas. Le froid alourdit l'air. Compte-le.")}},
			{Quand: Touche, Cible: radio, Repliques: []Replique{g("La radio. En bas, ils n'entendront plus rien.")}},
			{Quand: ChoixOuvert, Repliques: []Replique{
				g("Il ne bouge pas. Il pourrait partir, il ne part pas."),
				l("Qu'est-ce qu'il attend ?"),
				g("Que quelqu'un choisisse. Son fusil est devant lui, sur le sac. C'est petit, et le couloir souffle."),
				g("Ou tu baisses le tien. Je ne te dirai pas quoi faire, Lina."),
			}},
			{Quand: Touche, Cible: fusil, Repliques: []Replique{
				g("Le fusil."),
				l("Il se relève."),
				g("Il lève la main. Vers nous."),
				g("Il redescendra par l'autre versant. Sans arme, on ne reste pas au col."),
			}},
			{Quand: Baisse, Repliques: []Replique{
				l("Je ne tire pas."),
				g("…"),
				g("Alors moi, je me lève."),
				l("Grigori, à découvert ?"),
				g("Il me voit. Il me regarde longtemps."),
				g("Il range son fusil. La neige arrive : il le sait aussi."),
			}},
			{Quand: DerniereBalle, Repliques: []Replique{g("Dernière. Attends que le couloir se taise.")}},
			{Quand: Echec, Repliques: []Replique{g("On redescend. Il sera encore là demain. Le col aussi.")}},
		},
		ObjetsInterdits: map[int]string{youssef: "Youssef a été touché"},
	}
	return m
}
