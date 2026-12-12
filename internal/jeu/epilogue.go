package jeu

import "math"

// L'épilogue : le col, le lendemain, sous la neige qui tombe. Le convoi de
// Pierres Claires s'est arrêté dans l'ensellement pour mettre les chaînes ;
// après lui, le col fermera jusqu'au printemps. On ne tire plus : on
// regarde. Sur l'autre épaule, ce que le chapitre 6 a laissé : Youssef
// debout, si Lina a baissé son fusil ; ses sacs et son fusil brisé, si
// elle a tiré.

func planColHiver() plan {
	pl := planCol()
	pl.conditions = Conditions{AltitudeM: 3400, TempC: -4, HumiditePct: 90, VentMS: 1.5, VentHeure: 3, Rafales: RafalesLegeres, Pluie: Bruine, Neige: true}
	pl.zones = nil
	pl.peupler = peuplerColHiver
	return pl
}

// La fin du chapitre 6 retenue pour l'épilogue : sans carnet, celle du tir.
func (p *Partie) finEcho() string {
	if p.Fins["chapitre6"] == FinBaisse {
		return FinBaisse
	}
	return FinTir
}

// peuplerColHiver : les trois camions du convoi, en travers de la ligne de
// visée, qui vont vers l'est ; sur l'autre épaule, Youssef ou ce qu'il a
// laissé.
func peuplerColHiver(p *Partie, tx float64) {
	for k, z := range []float64{14, -2, -18} {
		nom := []string{"Le premier camion", "Le deuxième camion", "Le dernier camion"}[k]
		p.poser(nom, "camion", 1, tx+360+3*float64(k), z, math.Pi/2)
	}
	x, z := tx+780, 18.0
	cap := math.Atan2(p.Oeil.Z-z, p.Oeil.X-x)
	p.Relief.Aplanir(x, z, 4)
	y := Objet{Pied: vec{X: x, Y: p.Relief.Hauteur(x, z), Z: z}, Cap: cap}
	at := func(nom, modele string, variante int, dx, dy float64) int {
		q := y.point(dx, dy, 0)
		return p.poser(nom, modele, variante, q.X, q.Z, cap)
	}
	at("Les sacs de l'Écho", "sacs", 1, 1.2, 0)
	if p.finEcho() == FinBaisse {
		at("Youssef", "homme", 2, 0.4, 0.6)
	} else {
		at("Le fusil de l'Écho", "arme", 2, 1.15, 0) // brisé
	}
}

// epilogue : regarder passer le convoi, et l'autre épaule, sans tirer.
func epilogue(p *Partie) *Mission {
	g := func(t string) Replique { return Replique{"Grigori", t} }
	l := func(t string) Replique { return Replique{"Lina", t} }
	interdits := map[int]string{}
	var premier, dernier, epaule Objet
	for i, o := range p.Objets {
		switch o.Nom {
		case "Le premier camion":
			premier = o
		case "Le dernier camion":
			dernier = o
		case "Youssef", "Le fusil de l'Écho":
			epaule = o
		}
		interdits[i] = "on ne tire plus : c'est fini"
	}
	cabine := func(o Objet) vec { return o.point(2.6, 0, 2.2) }
	regard := epaule.point(0, 0, 1.6)
	texte := "Youssef, sur l'autre épaule"
	vu := []Replique{
		g("Il est debout. Il ne se cache plus."),
		l("Il nous regarde ?"),
		g("Il regarde le convoi. Comme nous."),
		g("Ce soir, il descendra au village. Nasrin a déjà mis une assiette de plus. Elle dit que c'est pour moi."),
	}
	if p.finEcho() == FinTir {
		regard = epaule.point(0.25, 0, 0.46)
		texte = "Ce qu'il a laissé"
		vu = []Replique{
			g("Ses sacs. Et son fusil, brisé, là où il l'a laissé."),
			l("Il est parti ?"),
			g("Par l'autre versant, avant la neige. Sans arme, on ne reste pas au col."),
			g("Il a laissé la lunette tournée vers nous. C'est une façon de dire au revoir. Ou à bientôt."),
		}
	}
	obs := func(q vec, r float64) *Observation { return &Observation{Point: q, Rayon: r, Duree: 2} }
	return &Mission{
		ID: "epilogue", Titre: "Le col",
		Briefing: []Replique{
			g("Elle est venue dans la nuit. Six semaines, j'avais dit. Le col en a décidé autrement."),
			l("Le convoi ?"),
			g("Au col. Ils mettent les chaînes. Après lui, plus rien ne passera avant le printemps."),
			g("Pas besoin de tirer, aujourd'hui. Regarde, c'est tout. C'est aussi ça, le métier."),
			l("Et lui ?"),
			g("Regarde l'autre épaule. Tu verras bien."),
		},
		Objectifs: []Objectif{
			{Texte: "Le premier camion", Cible: -1, Observe: obs(cabine(premier), 3)},
			{Texte: texte, Cible: -1, Observe: obs(regard, 1.5)},
			{Texte: "Le dernier camion", Cible: -1, Observe: obs(cabine(dernier), 3)},
		},
		Silence:         "on ne tire plus : c'est fini",
		ObjetsInterdits: interdits,
		Repliques: []Declencheur{
			{Quand: Repere, Cible: 0, Repliques: []Replique{
				g("Le premier. Le ciment pour la centrale."),
				l("Bilal a peint « Pierres Claires » sur la bâche. Il en est fier."),
			}},
			{Quand: Repere, Cible: 1, Repliques: vu},
			{Quand: Repere, Cible: 2, Repliques: []Replique{g("Le dernier. Ils remettent le moteur en route.")}},
			{Quand: Reussite, Repliques: []Replique{
				l("Le col est fermé."),
				g("Jusqu'au printemps. Le Collecteur aussi attendra le printemps."),
				g("Le carnet est à toi, maintenant. Note la date. Col, neige, vent nul."),
				g("Rien à corriger."),
			}},
			{Quand: Echec, Repliques: []Replique{g("Pourquoi ? C'est fini, Lina. Range-le.")}},
		},
	}
}
