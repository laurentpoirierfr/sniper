// Commande table : affiche la table de tir d'une munition dans des conditions données.
//
//	go run ./cmd/table -calibre 762x54r -alt 2200 -temp 28 -hum 20 -vent 6 -heure 3 -site -15
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
)

func main() {
	calID := flag.String("calibre", "308win", "identifiant du calibre (voir -liste)")
	munID := flag.String("munition", "", "identifiant de la munition (défaut du calibre si vide)")
	liste := flag.Bool("liste", false, "lister les calibres et munitions")
	alt := flag.Float64("alt", 0, "altitude du tireur (m)")
	temp := flag.Float64("temp", 15, "température (°C)")
	hum := flag.Float64("hum", 50, "humidité relative (%)")
	vent := flag.Float64("vent", 0, "vitesse du vent (m/s)")
	heure := flag.Float64("heure", 3, "provenance du vent façon horloge (3 = de droite)")
	site := flag.Float64("site", 0, "angle de site en degrés (+ vers le haut)")
	max := flag.Float64("max", 1000, "distance maximale (m)")
	pas := flag.Float64("pas", 100, "pas de la table (m)")
	lat := flag.Float64("lat", 36.5, "latitude du tireur, en degrés nord (Coriolis)")
	azimut := flag.Float64("azimut", 0, "direction du tir, en degrés depuis le nord (Coriolis)")
	sansEffets := flag.Bool("sans-effets", false, "sans dérive gyroscopique ni Coriolis")
	poudre := flag.Float64("poudre", math.NaN(), "température de la poudre (°C ; défaut : celle de l'air)")
	flag.Parse()

	cat, err := munitions.Charger()
	if err != nil {
		log.Fatal(err)
	}
	if *liste {
		for _, c := range cat.Calibres {
			fmt.Printf("%-9s %s\n", c.ID, c.Nom)
			for _, m := range c.Munitions {
				fmt.Printf("          └ %-8s %s\n", m.ID, m.Nom)
			}
		}
		return
	}
	cal, mun, err := cat.Trouver(*calID, *munID)
	if err != nil {
		log.Fatal(err)
	}
	arme := balistique.Arme{HauteurLunetteM: 0.05, ZeroM: cal.ZeroM, AtmoZero: balistique.Standard()}
	atmo := balistique.Atmosphere{AltitudeM: *alt, TempC: *temp, HumiditePct: *hum}
	tir := balistique.Tir{
		Proj: mun.Projectile(cal), Arme: arme, Atmo: atmo, AngleSiteDeg: *site,
		Vents: []balistique.Vent{{VitesseMS: *vent, DeHeure: *heure}},
	}
	sg := cal.Stabilite(mun, atmo)
	if !*sansEffets {
		tir.Effets = balistique.Effets{
			Gyro:  balistique.CoeffGyro(sg),
			Terre: balistique.VersTireur(balistique.RotationTerre(*lat), *azimut),
		}
	}
	// Le zéro se fait à 15 °C, avec la vitesse nominale ; la poudre, à la
	// température de l'air, change ensuite la vitesse à la bouche.
	az, err := balistique.AngleZero(tir.Proj, arme)
	if err != nil {
		log.Fatal(err)
	}
	if math.IsNaN(*poudre) {
		*poudre = *temp
	}
	tir.Proj.VitesseMS = cal.VitesseA(mun, *poudre)
	pts := balistique.SimulerAvecZero(tir, az, *pas, *max)
	fmt.Printf("%s — %s   (zéro %.0f m au niveau de la mer)\n", cal.Nom, mun.Nom, cal.ZeroM)
	fmt.Printf("Altitude %.0f m, %.0f °C, humidité %.0f %%, densité de l'air %.3f kg/m³, vent %.1f m/s de %.0f h, site %+.0f°\n",
		*alt, *temp, *hum, atmo.Densite(), *vent, *heure, *site)
	fmt.Printf("Poudre à %.0f °C : %.0f m/s à la bouche (%.0f m/s à 15 °C)\n\n", *poudre, tir.Proj.VitesseMS, mun.VitesseMS)
	if !*sansEffets {
		fmt.Printf("Stabilité %.2f (pas de %.0f mm), dérive gyroscopique et Coriolis à %.1f° N, tir vers %.0f°\n\n", sg, cal.PasRayureM()*1000, *lat, *azimut)
	}
	fmt.Fprintf(os.Stdout, "%7s %8s %7s %6s %9s %9s %9s %9s %8s\n",
		"Dist.", "Temps", "Vit.", "Mach", "Énergie", "Chute", "Hausse", "Dérive", "Correct.")
	fmt.Fprintf(os.Stdout, "%7s %8s %7s %6s %9s %9s %9s %9s %8s\n",
		"m", "s", "m/s", "", "J", "cm", "mrad", "cm", "mrad")
	for _, p := range pts {
		fmt.Printf("%7.0f %8.3f %7.0f %6.2f %9.0f %9.1f %9.2f %9.1f %8.2f\n",
			p.DistanceM, p.TempsS, p.VitesseMS, p.Mach, p.EnergieJ,
			z(p.ChuteM*100), z(-p.ChuteMrad), z(p.DeriveM*100), z(-p.DeriveMrad))
	}
}

// z évite l'affichage de « -0.00 ».
func z(v float64) float64 {
	if v > -0.005 && v < 0.005 {
		return 0
	}
	return v
}
