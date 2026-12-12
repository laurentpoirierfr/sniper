package jeu

import (
	"fmt"
	"math"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/monde"
)

// Le prologue : l'arrivée. Lina vient de monter avec le convoi de Pierres
// Claires ; Bilal l'emmène sur une butte au-dessus de Darra-ye Sang. Aux
// jumelles, sans arme : repérer le village et l'homme qui les regarde,
// estimer à l'échelle du réticule la distance d'un camion, d'un pick-up et
// de la maison du meunier.

const (
	hautCamion = 3.3  // un camion bâché (Gabarits)
	hautPickup = 1.85 // un pick-up
	hautMaison = 6.0  // une maison à étage, jusqu'au toit
)

func planArrivee() plan {
	v := grandeVallee(1988)
	v.HauteurParoi = 300
	return plan{
		vallee:       v,
		table:        -600,
		drapeaux:     []float64{350, 700, 1000},
		decalDrap:    -70,
		cerfsVolants: true,
		jumelles:     true,
		sansTable:    true,
		conditions:   Conditions{AltitudeM: 2200, TempC: 14, HumiditePct: 35, VentMS: 3, VentHeure: 9, Rafales: RafalesLegeres},
		defaut:       [3]string{"308win", "175", "tactique-525"},
		peupler:      peuplerArrivee,
	}
}

// Les maisons du village : abscisse depuis le poste, z, type (0 : maison
// basse, 1 : à étage) et quart de tour. La première est celle du meunier.
var village = []struct {
	x, z    float64
	typ, qt int
}{
	{900, -20, 1, 0}, {960, -75, 0, 1}, {985, 35, 0, 0}, {1010, 95, 1, 1}, {1045, -30, 0, 2},
	{1085, 60, 0, 3}, {1105, -95, 1, 0}, {1135, 10, 0, 1}, {945, 85, 0, 2},
}

// peuplerArrivee : le camion de Pierres Claires sur la route, le pick-up
// des Hommes du Col et l'homme qui guette, le village au fond.
func peuplerArrivee(p *Partie, tx float64) {
	p.poser("Le camion de Pierres Claires", "camion", 1, tx+420, -35, math.Pi/2)
	p.poser("Le pick-up des Hommes du Col", "pickup", 1, tx+650, 25, -math.Pi/2+0.3)
	x, z := tx+652.0, 29.5
	p.poser("Le guetteur", "homme", 1, x, z, math.Atan2(p.Oeil.Z-z, p.Oeil.X-x))
	for _, m := range village {
		t := TypesImmeubles[m.typ]
		lx, lz := t.Longueur, t.Largeur
		if m.qt%2 == 1 {
			lx, lz = lz, lx
		}
		x, z := tx+m.x, m.z
		bas := math.Inf(1)
		for _, c := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
			bas = math.Min(bas, p.Relief.Hauteur(x+c[0]*lx/2, z+c[1]*lz/2))
		}
		p.Blocs = append(p.Blocs, monde.Bloc{
			Min:  balistique.Vec3{X: x - lx/2, Y: bas - 2, Z: z - lz/2},
			Max:  balistique.Vec3{X: x + lx/2, Y: bas + t.Hauteur(), Z: z + lz/2},
			Type: m.typ, Quart: m.qt,
		})
	}
}

// estimation : l'objectif d'estimer la distance du point q, à r m près ;
// la bonne réponse, arrondie à 10 m, est à la place bonne parmi les trois.
func (p *Partie) estimation(q vec, r float64, bonne int) (*Estimation, float64) {
	d := q.Sub(p.Oeil).Norme()
	dix := func(v float64) float64 { return 10 * math.Round(v/10) }
	juste := dix(d)
	autres := []float64{dix(0.7 * d), dix(1.45 * d)}
	e := &Estimation{Point: q, Rayon: r, Bonne: bonne}
	for i, k := 0, 0; i < 3; i++ {
		if i == bonne {
			e.Choix[i] = juste
			continue
		}
		e.Choix[i] = autres[k]
		k++
	}
	return e, d
}

// prologue : l'arrivée, aux jumelles.
func prologue(p *Partie) *Mission {
	b := func(t string) Replique { return Replique{"Bilal", t} }
	l := func(t string) Replique { return Replique{"Lina", t} }
	var camion, pickup, homme Objet
	for _, o := range p.Objets {
		switch o.Modele {
		case "camion":
			camion = o
		case "pickup":
			pickup = o
		case "homme":
			homme = o
		}
	}
	meunier := p.Blocs[0]
	// centre : le milieu d'une maison, à dessous m sous le toit.
	centre := func(k monde.Bloc, dessous float64) vec {
		return vec{X: (k.Min.X + k.Max.X) / 2, Y: k.Max.Y - dessous, Z: (k.Min.Z + k.Max.Z) / 2}
	}
	eCamion, dCamion := p.estimation(camion.Boite.Centre, 4, 1)
	ePickup, dPickup := p.estimation(pickup.Boite.Centre, 3, 2)
	eMaison, dMaison := p.estimation(centre(meunier, hautMaison/2), 7, 0)
	// Ce que Lina lit dans l'échelle, et ce qu'elle en tire.
	lecture := func(taille, d float64, quoi string) string {
		return fmt.Sprintf("%s, %.0f millièmes : %.0f mètres, à dix près.", quoi, taille*1000/d, 10*math.Round(d/10))
	}
	return &Mission{
		ID: "prologue", Titre: "L'arrivée",
		Silence: "aux jumelles, on ne tire pas",
		Briefing: []Replique{
			b("Voilà Darra-ye Sang. La vallée de pierre. Ma maison est en bas, celle du moulin."),
			l("Prête-moi tes yeux, Bilal. Moi, je prends les jumelles."),
			b("Pourquoi il y a des traits, dedans ?"),
			l("C'est une échelle. Un trait, un millième : un mètre, vu à mille mètres."),
			l("Si tu connais la taille d'une chose, tu sais où elle est. La taille en mètres, fois mille, divisée par les millièmes."),
			b("Et si je ne connais pas la taille ?"),
			l("Alors tu regardes encore."),
		},
		Objectifs: []Objectif{
			{Texte: "Repérer le village", Cible: -1, Observe: &Observation{Point: centre(p.Blocs[2], 1), Rayon: 25, Duree: 2}},
			{Texte: "La distance du camion (3,3 m de haut)", Cible: -1, Estime: eCamion},
			{Texte: "La distance du pick-up (1,85 m de haut)", Cible: -1, Estime: ePickup},
			{Texte: "Repérer celui qui guette", Cible: -1, Observe: &Observation{Point: homme.point(0, 0, 1.6), Rayon: 1.2, Duree: 2}},
			{Texte: "La distance de la maison du meunier (6 m jusqu'au toit)", Cible: -1, Estime: eMaison},
		},
		Repliques: []Declencheur{
			{Quand: Repere, Cible: 0, Repliques: []Replique{
				b("Le village ! Tu vois les cerfs-volants au-dessus des toits ? Le rouge, c'est le mien."),
				l("Il tire vers l'ouest. Le vent vient de l'est, là-haut."),
			}},
			{Quand: EstimeJuste, Cible: 1, Repliques: []Replique{l(lecture(hautCamion, dCamion, "Trois mètres trente")), b("C'est notre camion ! Ils déchargent déjà.")}},
			{Quand: EstimeFaux, Cible: 1, Repliques: []Replique{l("Non. Le camion fait trois mètres trente de haut. Compte les traits, du toit de la bâche aux roues.")}},
			{Quand: EstimeJuste, Cible: 2, Repliques: []Replique{l(lecture(hautPickup, dPickup, "Un mètre quatre-vingt-cinq")), b("Le pick-up des Hommes du Col. Ils sont toujours là, sur la route.")}},
			{Quand: EstimeFaux, Cible: 2, Repliques: []Replique{l("Non. Un pick-up, un mètre quatre-vingt-cinq. Plus c'est petit dans l'échelle, plus c'est loin.")}},
			{Quand: Repere, Cible: 3, Repliques: []Replique{
				l("Quelqu'un, près du pick-up. Il a des jumelles, lui aussi."),
				b("Ils regardent tout ce qui monte. Grigori dit qu'il faut les laisser regarder."),
				l("Grigori ?"),
				b("Le vieux Russe. Il répare les radios et les horloges. Il a un carnet, avec tous les vents dedans."),
			}},
			{Quand: EstimeJuste, Cible: 4, Repliques: []Replique{l(lecture(hautMaison, dMaison, "Six mètres")), b("Mon père est dans la cour ! Je le vois !")}},
			{Quand: EstimeFaux, Cible: 4, Repliques: []Replique{l("Non. Six mètres, du seuil au toit. À cette distance, un trait de trop change tout : mesure au plus juste.")}},
			{Quand: Reussite, Repliques: []Replique{
				l("Allons-y. Je veux rencontrer ton Russe."),
				b("Il va te dire que tu mens sur le vent. Il dit ça à tout le monde."),
			}},
		},
	}
}
