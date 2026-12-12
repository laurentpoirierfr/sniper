package jeu

import "fmt"

// Chapitre : une étape de l'histoire (docs/HISTOIRE.md). Mission est
// l'identifiant de sa mission dans Missions, vide tant qu'il reste à faire.
type Chapitre struct {
	Numero int
	// Etiquette : ce qui remplace le numéro à l'écran (« Épilogue »).
	Etiquette   string
	Titre, Arme string
	Resume      string
	Mission     string
	Stand       string
}

// Chapitres : l'histoire dans l'ordre. Chacun s'ouvre quand le précédent
// est réussi.
var Chapitres = []Chapitre{
	{Numero: 0, Etiquette: "Prologue", Titre: "L'arrivée", Arme: "Jumelles",
		Resume:  "Avec Bilal, au-dessus de la vallée : repérer, et estimer les distances à l'échelle des jumelles.",
		Mission: "prologue", Stand: "arrivee"},
	{Numero: 1, Titre: "Le stand du vieil homme", Arme: "TOZ-8, .22 LR",
		Resume:  "Grigori t'apprend à lire le vent et à régler la lunette, sur trois plaques d'acier.",
		Mission: "chapitre1", Stand: "grigori"},
	{Numero: 2, Titre: "La route en lacets", Arme: "SVD et PSO-1, 7,62×54R",
		Resume:  "Depuis la crête, arrêter le barrage du Collecteur sans toucher un homme.",
		Mission: "chapitre2", Stand: "lacets"},
	{Numero: 3, Titre: "L'air mince", Arme: ".308 de Lina",
		Resume:  "À 3 000 m, vers le haut, le relais du col : la table de Lina ment.",
		Mission: "chapitre3", Stand: "cirque"},
	{Numero: 4, Titre: "Nuit sans lune", Arme: "VSS, 9×39 subsonique",
		Resume:  "En silence, plonger le camp dans le noir pour libérer les démineurs.",
		Mission: "chapitre4", Stand: "camp"},
	{Numero: 5, Titre: "Vallée contre vallée", Arme: ".338 Lapua",
		Resume:  "Au-delà de 1 200 m, trois vents à lire, et un homme sur la crête.",
		Mission: "chapitre5", Stand: "versants"},
	{Numero: 6, Titre: "L'Écho", Arme: ".338 Lapua",
		Resume:  "Au col, dans le couloir du vent : repérer Youssef, faire taire sa radio, puis choisir.",
		Mission: "chapitre6", Stand: "col"},
	{Numero: 7, Etiquette: "Épilogue", Titre: "Le col", Arme: "La lunette seule",
		Resume:  "La neige tombe, le convoi passe : regarder, sans tirer.",
		Mission: "epilogue", Stand: "col-hiver"},
}

// Nom renvoie « 6 · L'Écho » ou « Épilogue · Le col ».
func (c Chapitre) Nom() string {
	return c.Marque() + " · " + c.Titre
}

// Marque renvoie le numéro du chapitre, ou son étiquette.
func (c Chapitre) Marque() string {
	if c.Etiquette != "" {
		return c.Etiquette
	}
	return fmt.Sprint(c.Numero)
}

// Ouvert dit si le chapitre i (indice dans Chapitres) se joue : il
// existe, et le précédent est réussi. Le prologue, et le chapitre 1 qui le
// suit, sont toujours ouverts : le prologue se joue si l'on veut.
func Ouvert(i int, reussie func(mission string) bool) bool {
	c := Chapitres[i]
	if c.Mission == "" {
		return false
	}
	return i == 0 || Chapitres[i-1].Numero == 0 || reussie(Chapitres[i-1].Mission)
}

// ChapitreNumero renvoie l'indice dans Chapitres du chapitre de ce numéro
// (0 : le prologue), ou −1.
func ChapitreNumero(n int) int {
	for i, c := range Chapitres {
		if c.Numero == n {
			return i
		}
	}
	return -1
}

// Options renvoie de quoi ouvrir la partie du chapitre : son stand, son
// arme et sa mission.
func (c Chapitre) Options() OptionsStand {
	return OptionsStand{Stand: c.Stand, Mission: c.Mission}
}
