// Commande doc-calibres : génère docs/CALIBRES.md à partir de data/calibres.json
// et du moteur balistique (les tables de tir sont calculées, pas recopiées).
//
//	go run ./cmd/doc-calibres > docs/CALIBRES.md
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
)

var (
	mer      = balistique.Standard()
	montagne = balistique.Atmosphere{AltitudeM: 2200, TempC: 25, HumiditePct: 20}
	vent     = []balistique.Vent{{VitesseMS: 5, DeHeure: 3}}
)

func pasPour(portee float64) float64 {
	switch {
	case portee <= 400:
		return 50
	case portee <= 1200:
		return 100
	default:
		return 200
	}
}

func z(v float64) float64 {
	if v > -0.05 && v < 0.05 {
		return 0
	}
	return v
}

func main() {
	cat, err := munitions.Charger()
	if err != nil {
		log.Fatal(err)
	}
	w := &strings.Builder{}
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }

	p("# Calibres et munitions\n\n")
	p("> Fichier généré par `go run ./cmd/doc-calibres > docs/CALIBRES.md` à partir de `data/calibres.json`.\n")
	p("> Ne pas modifier à la main : modifier le JSON puis régénérer.\n\n")
	p("%s\n\n", cat.Note)
	p("Les tables de tir sont calculées par le moteur balistique du jeu (modèle de traînée G1), lunette à 5 cm au-dessus du canon, zéro réglé au niveau de la mer à 15 °C. ")
	p("La colonne « 2 200 m » montre la même munition en montagne afghane (25 °C, 20 %% d'humidité) : l'air plus léger fait moins chuter la balle, et le réglage fait au niveau de la mer ne tombe plus juste.\n\n")

	p("## Vue d'ensemble\n\n")
	p("| Calibre | Origine | Munitions | Portée en jeu | Armes |\n|---|---|---|---|---|\n")
	for _, c := range cat.Calibres {
		p("| [%s](#%s) | %s | %d | %.0f m | %s |\n", c.Nom, c.ID, c.Origine, len(c.Munitions), c.PorteeM, strings.Join(c.Armes, ", "))
	}
	p("\n")

	for _, c := range cat.Calibres {
		p("<a id=\"%s\"></a>\n\n## %s\n\n", c.ID, c.Nom)
		p("*Origine : %s · diamètre de balle %.2f mm · zéro %.0f m · portée en jeu %.0f m*\n\n", c.Origine, c.DiametreMM, c.ZeroM, c.PorteeM)
		p("![Cartouche %s à l'échelle](images/calibre-%s.svg)\n\n", c.Nom, c.ID)
		p("%s\n\n", c.Description)
		if c.Histoire != "" {
			p("**Histoire.** %s\n\n", c.Histoire)
		}
		p("**Dans le jeu.** %s\n\n", c.EnJeu)
		p("**Armes :** %s\n\n", strings.Join(c.Armes, ", "))

		p("| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |\n|---|---|---|---|---|---|\n")
		for _, m := range c.Munitions {
			e := 0.5 * m.MasseG / 1000 * m.VitesseMS * m.VitesseMS
			p("| %s | %.2f g | %.0f m/s | %.3f | %.0f J | %s |\n", m.Nom, m.MasseG, m.VitesseMS, m.BCG1, e, m.Note)
		}
		p("\n")

		_, mun, err := cat.Trouver(c.ID, "")
		if err != nil {
			log.Fatal(err)
		}
		arme := balistique.Arme{HauteurLunetteM: 0.05, ZeroM: c.ZeroM, AtmoZero: mer}
		pas := pasPour(c.PorteeM)
		ptsMer, err1 := balistique.Simuler(balistique.Tir{Proj: mun.Projectile(&c), Arme: arme, Atmo: mer, Vents: vent}, pas, c.PorteeM)
		ptsMont, err2 := balistique.Simuler(balistique.Tir{Proj: mun.Projectile(&c), Arme: arme, Atmo: montagne, Vents: vent}, pas, c.PorteeM)
		if err1 != nil || err2 != nil {
			log.Fatalf("%s : %v %v", c.ID, err1, err2)
		}
		p("Table de tir, munition **%s** (vent de 5 m/s venant de la droite) :\n\n", mun.Nom)
		p("| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |\n")
		p("|---|---|---|---|---|---|---|---|\n")
		for i, pt := range ptsMer {
			hm := "—"
			if i < len(ptsMont) {
				hm = fmt.Sprintf("%.1f mrad", z(-ptsMont[i].ChuteMrad))
			}
			p("| %.0f m | %.0f m/s | %.2f | %.0f cm | %.1f mrad | %s | %.0f cm à gauche | %.1f mrad à droite |\n",
				pt.DistanceM, pt.VitesseMS, pt.Mach, z(pt.ChuteM*100), z(-pt.ChuteMrad), hm, z(-pt.DeriveM*100), z(-pt.DeriveMrad))
		}
		p("\n")
	}
	if _, err := os.Stdout.WriteString(w.String()); err != nil {
		log.Fatal(err)
	}
}
