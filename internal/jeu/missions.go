package jeu

import "fmt"

// Missions : les missions du jeu, par identifiant ; chacune se construit
// pour la partie de son stand, dont elle connaît les cibles.
var Missions = map[string]func(p *Partie) *Mission{
	"chapitre1": lecon,
}

// lecon : le chapitre 1. Trois plaques à 50, 100 et 150 m, dix cartouches
// de .22 LR, et Grigori qui regarde par-dessus l'épaule.
func lecon(p *Partie) *Mission {
	g := func(t string) Replique { return Replique{"Grigori", t} }
	m := &Mission{
		ID: "chapitre1", Titre: "La leçon du vieil homme",
		Cartouches: 10,
		Briefing: []Replique{
			g("Trois plaques : cinquante, cent, cent cinquante mètres. La TOZ est réglée à cinquante."),
			g("Avant de toucher au tambour, regarde les drapeaux. Ils te disent le vent ; la balle te dira si tu les as écoutés."),
			g("Dix cartouches. Pas une de plus : à la .22, on apprend à compter."),
			{"Lina", "Et le carnet ?"},
			g("Il se remplit tout seul. Tab pour l'ouvrir. Lis-le avant chaque coup."),
		},
		Repliques: []Declencheur{
			{Quand: Manque, Repliques: []Replique{g("La balle ne ment pas. C'est toi qui mens sur le vent.")}},
			{Quand: Touche, Cible: 0, Repliques: []Replique{g("Cinquante. Le zéro est bon ; le reste dépend de toi.")}},
			{Quand: Touche, Cible: 1, Repliques: []Replique{g("Cent. Tu as vu combien elle descend déjà ?")}},
			{Quand: Touche, Cible: 2, Repliques: []Replique{g("Cent cinquante, à la .22. Peu de gens la touchent du premier coup.")}},
			{Quand: DerniereBalle, Repliques: []Replique{g("Dernière cartouche. Respire. Attends que le drapeau retombe.")}},
			{Quand: Reussite, Repliques: []Replique{g("Bien. Note le réglage de chaque plaque : demain le vent sera différent, mais ta main s'en souviendra.")}},
			{Quand: Echec, Repliques: []Replique{g("Ce n'est rien. Le carnet garde tes erreurs ; c'est à ça qu'il sert. On recommence.")}},
		},
	}
	for i, c := range p.Cibles {
		m.Objectifs = append(m.Objectifs, Objectif{Texte: fmt.Sprintf("Toucher la %s", minuscule(c.Nom)), Cible: i})
	}
	return m
}

// minuscule met la première lettre en minuscule (« Plaque de 50 m » →
// « plaque de 50 m »).
func minuscule(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	if r[0] >= 'A' && r[0] <= 'Z' {
		r[0] += 'a' - 'A'
	}
	return string(r)
}
