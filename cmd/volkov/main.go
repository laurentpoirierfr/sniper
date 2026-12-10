// Commande volkov : le jeu.
//
//	go run ./cmd/volkov                    # stand d'exercice : choix de l'arme, plaques de 100 à 1 000 m
//	go run ./cmd/volkov -mode grigori      # le stand de Grigori (chapitre 1), à la .22 LR
//	go run ./cmd/volkov -calibre 308win -lunette tactique-525   # stand d'exercice sans passer par le choix
package main

import (
	"flag"
	"log"

	"github.com/laurentpoirierfr/sniper/internal/jeu"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
	"github.com/laurentpoirierfr/sniper/internal/rendu"
)

func main() {
	mode := flag.String("mode", "exercice", "exercice (stand de 1 000 m) ou grigori (chapitre 1)")
	calibre := flag.String("calibre", "", "identifiant du calibre ; donné, la partie commence sans écran de choix")
	munition := flag.String("munition", "", "identifiant de la munition (défaut du calibre si vide)")
	lunette := flag.String("lunette", "", "identifiant de la lunette")
	calme := flag.Bool("calme", false, "air calme, sans vent")
	capture := flag.String("capture", "", "enregistre une image PNG et quitte : l'écran de choix, ou un tir si la partie commence directement")
	vueLunette := flag.Bool("vue-lunette", false, "commencer dans la lunette")
	cameraBalle := flag.Bool("camera-balle", false, "la caméra suit la balle")
	cible := flag.Int("cible", 0, "numéro de la plaque visée au départ (1 = la plus proche)")
	hausse := flag.Float64("hausse", -1, "position de départ de la hausse : repère du tambour, ou clics de la tourelle")
	grossissement := flag.Float64("grossissement", 0, "grossissement de départ d'une lunette variable")
	flag.Parse()

	cat, err := munitions.Charger()
	if err != nil {
		log.Fatal(err)
	}
	lun, err := optiques.Charger()
	if err != nil {
		log.Fatal(err)
	}
	o := jeu.OptionsStand{SansVent: *calme, Calibre: *calibre, Munition: *munition, Lunette: *lunette}
	opts := rendu.Options{Capture: *capture, Lunette: *vueLunette, CameraBalle: *cameraBalle, Grossissement: *grossissement}

	fabrique := jeu.NouvelExercice
	if *mode == "grigori" {
		fabrique = jeu.NouveauStand
	} else if *mode != "exercice" {
		log.Fatalf("mode %q inconnu : exercice ou grigori", *mode)
	}
	preparer := func(o jeu.OptionsStand) (*jeu.Partie, error) {
		o.SansVent = *calme
		p, err := fabrique(cat, lun, o)
		if err == nil && *cible > 0 {
			err = p.Viser(*cible - 1)
		}
		if err == nil && *hausse >= 0 {
			p.PositionTambour = 0
			p.TournerHausse(0)
			for p.PositionTambour < *hausse-1e-9 {
				avant := p.PositionTambour
				p.TournerHausse(1)
				if p.PositionTambour == avant {
					break // butée
				}
			}
		}
		return p, err
	}

	// Le stand d'exercice commence par le choix de l'arme, sauf si elle est donnée.
	if *mode == "exercice" && *calibre == "" && *lunette == "" {
		rendu.Lancer(nil, &rendu.Menu{
			Munitions: cat, Lunettes: lun, Fabrique: preparer,
			Choix: jeu.OptionsStand{Calibre: "762x54r", Munition: "7n1", Lunette: "pso1"},
		}, opts)
		return
	}
	p, err := preparer(o)
	if err != nil {
		log.Fatal(err)
	}
	rendu.Lancer(p, nil, opts)
}
