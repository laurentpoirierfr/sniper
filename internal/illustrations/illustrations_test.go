package illustrations

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

// xmlValide vérifie qu'un SVG est du XML bien formé, avec une racine <svg>.
func xmlValide(t *testing.T, nom, svg string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(svg))
	racine := ""
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("%s : XML invalide : %v", nom, err)
		}
		if el, ok := tok.(xml.StartElement); ok && racine == "" {
			racine = el.Name.Local
		}
	}
	if racine != "svg" {
		t.Fatalf("%s : racine %q, svg attendu", nom, racine)
	}
}

// aJour vérifie que l'image rangée dans le JSON est celle que l'on dessine.
func aJour(t *testing.T, nom, uri, svg string) {
	t.Helper()
	rangee, err := DecoderDataURI(uri)
	if err != nil {
		t.Fatalf("%s : %v", nom, err)
	}
	if rangee != svg {
		t.Errorf("%s : image du JSON périmée, lancer make doc", nom)
	}
}

func TestCartouches(t *testing.T) {
	cat, err := munitions.Charger()
	if err != nil {
		t.Fatal(err)
	}
	for i := range cat.Calibres {
		c := &cat.Calibres[i]
		svg, err := Cartouche(c)
		if err != nil {
			t.Fatal(err)
		}
		xmlValide(t, c.ID, svg)
		aJour(t, c.ID, c.Image, svg)
	}
}

func TestReticules(t *testing.T) {
	mun, err := munitions.Charger()
	if err != nil {
		t.Fatal(err)
	}
	lun, err := optiques.Charger()
	if err != nil {
		t.Fatal(err)
	}
	for i := range lun.Lunettes {
		l := &lun.Lunettes[i]
		svg, err := Reticule(l, mun)
		if err != nil {
			t.Fatal(err)
		}
		xmlValide(t, l.ID, svg)
		aJour(t, l.ID, l.Image, svg)
	}
}

func TestDimensionsIncompletes(t *testing.T) {
	if _, err := Cartouche(&munitions.Calibre{ID: "x", DiametreMM: 7.8}); err == nil {
		t.Fatal("cartouche sans dimensions acceptée")
	}
	c := &munitions.Calibre{ID: "x", DiametreMM: 7.8, EtuiMM: 50, LongueurMM: 70, CulotMM: 12, TypeCulot: "carré"}
	if _, err := Cartouche(c); err == nil {
		t.Fatal("type de culot inconnu accepté")
	}
}

func TestDataURI(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg"/>`
	if s, err := DecoderDataURI(DataURI(svg)); err != nil || s != svg {
		t.Fatalf("aller-retour : %q, %v", s, err)
	}
	if _, err := DecoderDataURI("data:image/png;base64,AAAA"); err == nil {
		t.Fatal("data URI PNG acceptée")
	}
}
