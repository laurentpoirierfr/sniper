// Commande images : dessine les illustrations des catalogues et les range
// dans data/calibres.json et data/lunettes.json (champ "image", data URI SVG
// en base64), ainsi que dans docs/images/ pour les fiches.
//
//	go run ./cmd/images
//
// Les JSON ne sont pas réécrits par encoding/json, pour garder leur mise en
// page : seule la ligne "image" de chaque entrée est remplacée, ou ajoutée
// juste après la ligne "en_jeu".
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/laurentpoirierfr/sniper/internal/illustrations"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

func main() {
	racine := "."
	if len(os.Args) > 1 {
		racine = os.Args[1]
	}
	if err := run(racine); err != nil {
		log.Fatal(err)
	}
}

func run(racine string) error {
	// Les catalogues sont relus sur disque : les données embarquées dans le
	// binaire peuvent dater de la compilation.
	mun, err := lire[munitions.Catalogue](filepath.Join(racine, "data/calibres.json"))
	if err != nil {
		return err
	}
	lun, err := lire[optiques.Catalogue](filepath.Join(racine, "data/lunettes.json"))
	if err != nil {
		return err
	}
	dossier := filepath.Join(racine, "docs/images")
	if err := os.MkdirAll(dossier, 0o755); err != nil {
		return err
	}

	images := map[string]string{}
	for i := range mun.Calibres {
		c := &mun.Calibres[i]
		svg, err := illustrations.Cartouche(c)
		if err != nil {
			return err
		}
		images[c.ID] = svg
		if err := os.WriteFile(filepath.Join(dossier, "calibre-"+c.ID+".svg"), []byte(svg), 0o644); err != nil {
			return err
		}
	}
	if err := ranger(filepath.Join(racine, "data/calibres.json"), images); err != nil {
		return err
	}

	images = map[string]string{}
	for i := range lun.Lunettes {
		l := &lun.Lunettes[i]
		svg, err := illustrations.Reticule(l, mun)
		if err != nil {
			return err
		}
		images[l.ID] = svg
		if err := os.WriteFile(filepath.Join(dossier, "lunette-"+l.ID+".svg"), []byte(svg), 0o644); err != nil {
			return err
		}
	}
	return ranger(filepath.Join(racine, "data/lunettes.json"), images)
}

func lire[T any](chemin string) (*T, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, fmt.Errorf("%s : %w", chemin, err)
	}
	return &v, nil
}

// ranger remplace ou ajoute la ligne "image" de chaque entrée du JSON.
// Une entrée commence par sa ligne "id", indentée de six espaces.
func ranger(chemin string, images map[string]string) error {
	const indent = "      "
	b, err := os.ReadFile(chemin)
	if err != nil {
		return err
	}
	var out []string
	id := ""
	ranges := 0
	for _, ligne := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(ligne, indent+`"image":`) {
			continue // remplacée après "en_jeu"
		}
		out = append(out, ligne)
		if v, ok := strings.CutPrefix(ligne, indent+`"id": "`); ok {
			id = strings.TrimSuffix(v, `",`)
		}
		if strings.HasPrefix(ligne, indent+`"en_jeu":`) {
			svg, ok := images[id]
			if !ok {
				return fmt.Errorf("%s : pas d'image pour %q", chemin, id)
			}
			valeur, _ := json.Marshal(illustrations.DataURI(svg))
			out = append(out, indent+`"image": `+string(valeur)+",")
			ranges++
		}
	}
	if ranges != len(images) {
		return fmt.Errorf("%s : %d images rangées pour %d entrées", chemin, ranges, len(images))
	}
	res := strings.Join(out, "\n")
	var verif any
	if err := json.Unmarshal([]byte(res), &verif); err != nil {
		return fmt.Errorf("%s : JSON invalide après ajout des images : %w", chemin, err)
	}
	if res == string(b) {
		return nil
	}
	return os.WriteFile(chemin, []byte(res), 0o644)
}
