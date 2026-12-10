// Commande volkov : le jeu. Pour l'instant, le stand de Grigori (chapitre 1).
//
//	go run ./cmd/volkov
//	go run ./cmd/volkov -calibre 762x54r -lunette pso1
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
	calibre := flag.String("calibre", "", "identifiant du calibre (défaut : .22 LR de la TOZ-8)")
	munition := flag.String("munition", "", "identifiant de la munition (défaut du calibre si vide)")
	lunette := flag.String("lunette", "", "identifiant de la lunette (défaut : celle de la TOZ)")
	calme := flag.Bool("calme", false, "air calme, sans vent")
	capture := flag.String("capture", "", "tire une fois, enregistre une image PNG et quitte (vérification du rendu)")
	vueLunette := flag.Bool("vue-lunette", false, "commencer dans la lunette")
	cameraBalle := flag.Bool("camera-balle", false, "la caméra suit la balle")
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
	if o.Calibre != "" && o.Lunette == "" {
		o.Lunette = "tactique-525"
	}
	if o.Calibre == "" && o.Lunette != "" {
		o.Calibre = "22lr"
	}
	p, err := jeu.NouveauStand(cat, lun, o)
	if err != nil {
		log.Fatal(err)
	}
	rendu.Lancer(p, rendu.Options{Capture: *capture, Lunette: *vueLunette, CameraBalle: *cameraBalle})
}
