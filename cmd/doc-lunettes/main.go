// Commande doc-lunettes : génère docs/LUNETTES.md à partir de data/lunettes.json.
// Les repères des tambours sont calculés par le moteur balistique.
//
//	go run ./cmd/doc-lunettes > docs/LUNETTES.md
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

const hauteurLunette = 0.05

var montagne = balistique.Atmosphere{AltitudeM: 2200, TempC: 25, HumiditePct: 20}

var nomsUnites = map[string]string{"mrad": "mrad", "moa": "MOA", "millieme": "millième"}

func grossissement(l *optiques.Lunette) string {
	g := fmt.Sprintf("%g×", l.GrossMin)
	if l.GrossMax > l.GrossMin {
		g = fmt.Sprintf("%g-%g× (%s plan focal)", l.GrossMin, l.GrossMax, l.PlanFocal)
	}
	return g
}

// unite écrit une valeur suivie de son unité, accordée au pluriel.
func unite(v float64, u string) string {
	nom := nomsUnites[u]
	if v > 1 && u == "millieme" {
		nom += "s"
	}
	return fmt.Sprintf("%g %s", v, nom)
}

// z évite d'écrire « -0.0 ».
func z(v float64) float64 {
	if v > -0.05 && v < 0.05 {
		return 0
	}
	return v
}

func reglage(r optiques.Reglage, mun *munitions.Catalogue) string {
	if r.Type == optiques.Tambour {
		cal, m, err := mun.Trouver(r.Calibre, r.Munition)
		if err != nil {
			log.Fatal(err)
		}
		return fmt.Sprintf("tambour gradué de %g à %g m, calculé pour la %s %s", r.PasM, r.PasM*float64(r.Reperes), cal.Nom, m.Nom)
	}
	tour, _ := r.Tourelle()
	plage, _ := r.PlageMrad()
	return fmt.Sprintf("tourelle, %s par clic (%.3f mrad), ± %s (± %.1f mrad, %d clics)",
		unite(r.Clic, r.Unite), tour.ClicMrad, unite(r.Plage, r.Unite), plage, tour.Clics(plage))
}

func main() {
	lun, err := optiques.Charger()
	if err != nil {
		log.Fatal(err)
	}
	mun, err := munitions.Charger()
	if err != nil {
		log.Fatal(err)
	}
	w := &strings.Builder{}
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }

	p("# Lunettes\n\n")
	p("> Fichier généré par `go run ./cmd/doc-lunettes > docs/LUNETTES.md` à partir de `data/lunettes.json`.\n")
	p("> Ne pas modifier à la main : modifier le JSON puis régénérer.\n\n")
	p("%s\n\n", lun.Note)

	p("## Vue d'ensemble\n\n")
	p("| Lunette | Origine | Année | Grossissement | Réticule | Hausse | Armes |\n|---|---|---|---|---|---|---|\n")
	for i := range lun.Lunettes {
		l := &lun.Lunettes[i]
		nom := l.Nom
		if l.Inventee {
			nom += " *(inventée)*"
		}
		p("| [%s](#%s) | %s | %d | %s | %s | %s | %s |\n", nom, l.ID, l.Origine, l.Annee, grossissement(l),
			l.Reticule.Type, l.Hausse.Type, strings.Join(l.Armes, ", "))
	}
	p("\n")

	for i := range lun.Lunettes {
		l := &lun.Lunettes[i]
		if err := l.Verifier(mun); err != nil {
			log.Fatal(err)
		}
		p("<a id=\"%s\"></a>\n\n## %s\n\n", l.ID, l.Nom)
		champ := fmt.Sprintf("%g°", l.ChampDeg)
		objectif := ""
		if l.ObjectifMM > 0 {
			objectif = fmt.Sprintf(" · objectif %g mm", l.ObjectifMM)
		}
		eclairage := "non éclairé"
		if l.Eclairage {
			eclairage = "réticule éclairé"
		}
		parallaxe := fmt.Sprintf("parallaxe réglée à %.0f m", l.Parallaxe.DistanceM)
		if l.Parallaxe.Reglable {
			parallaxe = fmt.Sprintf("parallaxe réglable de %.0f m à l'infini", l.Parallaxe.MinM)
		}
		p("*Origine : %s · %d · grossissement %s%s · champ %s · %s · %s*\n\n", l.Origine, l.Annee, grossissement(l), objectif, champ, eclairage, parallaxe)
		p("<img src=\"images/lunette-%s.svg\" alt=\"Réticule de la %s\" width=\"320\">\n\n", l.ID, l.Nom)
		p("%s\n\n", l.Description)
		p("**Histoire.** %s\n\n", l.Histoire)
		p("**Dans le jeu.** %s\n\n", l.EnJeu)
		p("**Réticule** (%s, graduations en %s). %s\n\n", l.Reticule.Type, nomsUnites[l.Reticule.Unite], l.Reticule.Description)
		p("**Hausse :** %s.  \n**Dérive :** %s.\n\n", reglage(l.Hausse, mun), reglage(l.Derive, mun))
		p("**Armes :** %s\n\n", strings.Join(l.Armes, ", "))

		if l.Hausse.Type == optiques.Tambour {
			tambour(p, l.Hausse, mun)
		}
	}
	if _, err := os.Stdout.WriteString(w.String()); err != nil {
		log.Fatal(err)
	}
}

// tambour écrit la table des repères : au niveau de la mer, le repère tombe
// juste ; en montagne, l'air plus léger fait passer la balle au-dessus.
func tambour(p func(string, ...any), r optiques.Reglage, mun *munitions.Catalogue) {
	tb, err := r.TambourBDC(mun, hauteurLunette)
	if err != nil {
		log.Fatal(err)
	}
	cal, m, _ := mun.Trouver(r.Calibre, r.Munition)
	arme := balistique.Arme{HauteurLunetteM: hauteurLunette, ZeroM: cal.ZeroM, AtmoZero: balistique.Standard()}
	tir := balistique.Tir{Proj: m.Projectile(cal), Arme: arme, Atmo: montagne}
	az, err := balistique.AngleZero(tir.Proj, arme)
	if err != nil {
		log.Fatal(err)
	}
	pts := balistique.SimulerAvecZero(tir, az, r.PasM, r.PasM*float64(r.Reperes))

	p("Repères du tambour, calculés pour **%s %s** au niveau de la mer à 15 °C. ", cal.Nom, m.Nom)
	p("Les deux dernières colonnes montrent le même repère à 2 200 m d'altitude et 25 °C : la balle passe au-dessus du point visé.\n\n")
	p("| Repère | Distance | Hausse du repère | Hausse juste à 2 200 m | Impact à 2 200 m |\n|---|---|---|---|---|\n")
	for i := 1; i <= r.Reperes && i-1 < len(pts); i++ {
		pt := pts[i-1]
		juste := -pt.ChuteMrad
		ecart := (tb.Elev[i] - juste) * pt.DistanceM / 1000 * 100
		p("| %d | %.0f m | %.1f mrad | %.1f mrad | %.0f cm trop haut |\n", i, pt.DistanceM, z(tb.Elev[i]), z(juste), ecart)
	}
	p("\n")
}
