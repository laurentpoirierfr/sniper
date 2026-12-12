// Commande volkov : le jeu.
//
//	go run ./cmd/volkov                    # les chapitres de l'histoire
//	go run ./cmd/volkov -mode exercice     # choix du stand, de l'arme et des conditions
//	go run ./cmd/volkov -chapitre 1        # un chapitre, sans passer par le choix
//	go run ./cmd/volkov -stand tour -calibre 308win -lunette tactique-525   # sans passer par le choix
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/laurentpoirierfr/sniper/internal/carnet"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
	"github.com/laurentpoirierfr/sniper/internal/rendu"
)

// version : posée à la compilation par GoReleaser (-X main.version=…).
var version = "dev"

func main() {
	mode := flag.String("mode", "", "vide : les chapitres ; exercice : le stand d'exercice ; prologue : le prologue, aux jumelles ; grigori : le chapitre 1")
	chapitre := flag.Int("chapitre", 0, "joue ce chapitre tout de suite, même s'il n'est pas encore ouvert")
	jumelles := flag.Bool("jumelles", false, "commence aux jumelles")
	objectif := flag.Int("objectif", 0, "pointe ce que l'objectif n de la mission demande de regarder (1 = le premier)")
	fin := flag.String("fin", "", "avec -chapitre : la fin choisie au chapitre 6, tir ou baisse, au lieu de celle du carnet")
	stand := flag.String("stand", "", "stand de tir : vallee, foret, montee, descente, tour ou grigori")
	neige := flag.Bool("neige", false, "sol enneigé")
	calibre := flag.String("calibre", "", "identifiant du calibre ; donné, la partie commence sans écran de choix")
	munition := flag.String("munition", "", "identifiant de la munition (défaut du calibre si vide)")
	lunette := flag.String("lunette", "", "identifiant de la lunette")
	calme := flag.Bool("calme", false, "air calme, sans vent")
	capture := flag.String("capture", "", "enregistre une image PNG et quitte : l'écran de choix, ou un tir si la partie commence directement")
	captureVol := flag.Bool("capture-vol", false, "avec -capture, prend l'image pendant le vol de la balle")
	cheminCarnet := flag.String("carnet", "", "fichier du carnet de tir (par défaut, dans le dossier de configuration ; « aucun » pour ne rien garder)")
	pageCarnet := flag.Int("page-carnet", 0, "ouvre le carnet à cette page (1 = la partie en cours)")
	vueLunette := flag.Bool("vue-lunette", false, "commencer dans la lunette")
	cameraBalle := flag.Bool("camera-balle", false, "la caméra suit la balle")
	cible := flag.Int("cible", 0, "numéro de la plaque visée au départ (1 = la plus proche)")
	hausse := flag.Float64("hausse", -1, "position de départ de la hausse : repère du tambour, ou clics de la tourelle")
	grossissement := flag.Float64("grossissement", 0, "grossissement de départ d'une lunette variable")
	d := jeu.ConditionsStand
	alt := flag.Float64("alt", d.AltitudeM, "altitude du stand (m)")
	temp := flag.Float64("temp", d.TempC, "température (°C)")
	hum := flag.Float64("hum", d.HumiditePct, "humidité relative (%)")
	vent := flag.Float64("vent", d.VentMS, "vent moyen (m/s)")
	heure := flag.Float64("heure", d.VentHeure, "provenance du vent façon horloge, par rapport à la ligne de tir (3 = de la droite)")
	rafales := flag.Int("rafales", int(d.Rafales), "force des rafales : 0 aucune, 1 légères, 2 moyennes, 3 fortes")
	pluie := flag.Int("pluie", int(d.Pluie), "pluie : 0 aucune, 1 bruine, 2 pluie, 3 averse")
	wayland := flag.Bool("wayland", false, "fenêtre Wayland native (sans icône dans la barre des tâches) plutôt que XWayland")
	voirVersion := flag.Bool("version", false, "affiche la version et quitte")
	flag.Parse()
	if *voirVersion {
		fmt.Println("Le Carnet de Volkov", version)
		return
	}

	cat, err := munitions.Charger()
	if err != nil {
		log.Fatal(err)
	}
	lun, err := optiques.Charger()
	if err != nil {
		log.Fatal(err)
	}
	// Les conditions ne s'appliquent que si l'une d'elles est donnée : sinon,
	// chaque stand garde les siennes.
	var cond *jeu.Conditions
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "alt", "temp", "hum", "vent", "heure", "rafales", "pluie", "neige":
			cond = &jeu.Conditions{AltitudeM: *alt, TempC: *temp, HumiditePct: *hum,
				VentMS: *vent, VentHeure: *heure, Rafales: jeu.Rafales(*rafales), Pluie: jeu.Pluie(*pluie), Neige: *neige}
		}
	})
	o := jeu.OptionsStand{SansVent: *calme, Calibre: *calibre, Munition: *munition, Lunette: *lunette, Conditions: cond}
	opts := rendu.Options{Jumelles: *jumelles, Capture: *capture, Lunette: *vueLunette, CameraBalle: *cameraBalle, Grossissement: *grossissement, CaptureVol: *captureVol, PageCarnet: *pageCarnet, Wayland: *wayland}
	// Le carnet se garde d'une partie à l'autre, sauf pour les captures.
	chemin := *cheminCarnet
	switch {
	case chemin == "aucun" || chemin == "" && *capture != "":
		chemin = ""
	case chemin == "":
		var err error
		if chemin, err = carnet.Chemin(); err != nil {
			log.Printf("carnet en mémoire seulement : %v", err)
			chemin = ""
		}
	}
	c, err := carnet.Ouvrir(chemin)
	if err != nil {
		log.Fatal(err)
	}
	opts.Carnet = c

	joue := -1 // l'indice dans jeu.Chapitres du chapitre à jouer tout de suite
	switch *mode {
	case "grigori":
		*chapitre = 1
	case "prologue":
		joue = jeu.ChapitreNumero(0)
	case "", "exercice":
	default:
		log.Fatalf("mode %q inconnu : exercice, prologue ou grigori", *mode)
	}
	if *chapitre != 0 {
		if joue = jeu.ChapitreNumero(*chapitre); joue < 0 || jeu.Chapitres[joue].Mission == "" {
			log.Fatalf("chapitre %d : il n'existe pas encore", *chapitre)
		}
	}
	if joue >= 0 {
		ch := jeu.Chapitres[joue]
		*stand, o.Mission = ch.Stand, ch.Mission
		o.Fins = c.Fins()
		if *fin != "" {
			o.Fins["chapitre6"] = *fin
		}
	}
	if _, err := jeu.TrouverStand(*stand); err != nil {
		log.Fatal(err)
	}
	o.Stand = *stand
	preparer := func(o jeu.OptionsStand) (*jeu.Partie, error) {
		o.SansVent = *calme
		p, err := jeu.Ouvrir(cat, lun, o)
		if err == nil && *cible > 0 {
			err = p.Viser(*cible - 1)
		}
		if err == nil && *objectif > 0 {
			err = p.Regarder(*objectif - 1)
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

	// Sans arme ni chapitre donnés, le jeu commence par l'écran de choix :
	// les chapitres, ou le stand d'exercice.
	if joue < 0 && *calibre == "" && *lunette == "" {
		page := rendu.PageChapitres
		if *mode == "exercice" || *stand != "" {
			page = rendu.PageExercice
		}
		rendu.Lancer(nil, &rendu.Menu{
			Munitions: cat, Lunettes: lun, Fabrique: preparer, Page: page,
			Choix: jeu.OptionsStand{Stand: *stand, Calibre: "762x54r", Munition: "7n1", Lunette: "pso1", Conditions: cond},
		}, opts)
		return
	}
	p, err := preparer(o)
	if err != nil {
		log.Fatal(err)
	}
	opts.Recommencer = func() (*jeu.Partie, error) { return preparer(o) }
	rendu.Lancer(p, nil, opts)
}
