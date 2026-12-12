// Commande vitrine : montre un modèle du jeu seul, de près, avec le shader
// du jeu (couleurs cuites et grain des matières), pour le juger.
//
//	go run ./cmd/vitrine -modele pickup-1
//	go run ./cmd/vitrine -modele fusil-svd -distance 0.6 -capture svd.png
//
// La souris fait tourner le modèle, la molette approche, G montre ou cache
// le grain.
package main

import (
	"flag"
	"log"

	"github.com/laurentpoirierfr/sniper/internal/rendu"
)

func main() {
	modele := flag.String("modele", "pickup-1", "nom du modèle (internal/rendu/modeles, sans .glb)")
	capture := flag.String("capture", "", "enregistre une image PNG et quitte")
	azimut := flag.Float64("azimut", 35, "direction de la caméra autour du modèle, en degrés")
	site := flag.Float64("site", 20, "hauteur de la caméra, en degrés")
	distance := flag.Float64("distance", 0, "distance de la caméra, en m (0 : tout le modèle)")
	regard := flag.Float64("regard", 0.5, "hauteur regardée, en fraction de celle du modèle")
	sansGrain := flag.Bool("sans-grain", false, "sans le grain des matières, pour comparer")
	flag.Parse()
	if err := rendu.Vitrine(*modele, *capture, *azimut, *site, *distance, *regard, *sansGrain); err != nil {
		log.Fatal(err)
	}
}
