// Commande sons : écrit en WAV la détonation d'une cartouche telle que le
// tireur l'entend sur un stand, échos compris, pour l'écouter sans jouer.
//
//	go run ./cmd/sons -calibre 308win -stand vallee -o coup.wav
//	go run ./cmd/sons -tous -dossier /tmp/sons   (chaque calibre, chaque stand)
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/laurentpoirierfr/sniper/internal/acoustique"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

const frequence = 44100

func main() {
	calibre := flag.String("calibre", "308win", "identifiant du calibre")
	munition := flag.String("munition", "", "identifiant de la munition (défaut du calibre si vide)")
	stand := flag.String("stand", "vallee", "stand de tir")
	sortie := flag.String("o", "coup.wav", "fichier WAV à écrire")
	tous := flag.Bool("tous", false, "tous les calibres sur tous les stands, dans -dossier")
	dossier := flag.String("dossier", ".", "avec -tous, où écrire les fichiers")
	flag.Parse()

	cat, err := munitions.Charger()
	if err != nil {
		log.Fatal(err)
	}
	lun, err := optiques.Charger()
	if err != nil {
		log.Fatal(err)
	}
	ecrire := func(cal, mun, st, chemin string) {
		p, err := jeu.Ouvrir(cat, lun, jeu.OptionsStand{Stand: st, Calibre: cal, Munition: mun})
		if err != nil {
			log.Fatal(err)
		}
		t, l := p.TirSonore(), p.Echos()
		s := acoustique.Detonation(t, l, frequence)
		if err := wav(chemin, s, t.Volume()); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s : %s %s sur %s, %.0f J, volume %.2f, %d échos, %.1f s\n",
			chemin, cal, p.Munition.ID, st, t.Energie(), t.Volume(), len(l.Reflets), float64(len(s))/frequence)
	}
	if !*tous {
		ecrire(*calibre, *munition, *stand, *sortie)
		return
	}
	for _, c := range cat.Calibres {
		for _, s := range jeu.Stands {
			ecrire(c.ID, "", s.ID, filepath.Join(*dossier, c.ID+"-"+s.ID+".wav"))
		}
	}
}

// wav écrit un fichier WAV mono 16 bits, au volume donné.
func wav(chemin string, s []float64, volume float64) error {
	n := len(s)
	b := make([]byte, 44+2*n)
	copy(b[0:], "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+2*n))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], frequence)
	binary.LittleEndian.PutUint32(b[28:], 2*frequence)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(2*n))
	for i, v := range s {
		v = math.Max(-1, math.Min(1, v*volume))
		binary.LittleEndian.PutUint16(b[44+2*i:], uint16(int16(v*28000)))
	}
	return os.WriteFile(chemin, b, 0o644)
}
