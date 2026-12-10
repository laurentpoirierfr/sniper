package illustrations

import (
	"fmt"
	"math"
	"strings"

	"github.com/laurentpoirierfr/sniper/internal/munitions"
)

// Toutes les cartouches sont dessinées à la même échelle (unité du dessin :
// le millimètre), dans un cadre assez large pour la plus longue (12,7×108).
const (
	largeurCadre = 170.0
	hauteurCadre = 52.0
	margeGauche  = 8.0
	axe          = 26.0 // ordonnée de l'axe de la cartouche
)

// Point : point du profil supérieur d'une cartouche, en mm : X le long de la
// cartouche depuis le culot, R le rayon.
type Point struct{ X, R float64 }

// Cartouche dessine le profil d'une cartouche à l'échelle, vue de côté,
// culot à gauche, avec ses dimensions.
func Cartouche(c *munitions.Calibre) (string, error) {
	if c.EtuiMM <= 0 || c.LongueurMM <= c.EtuiMM || c.CulotMM <= 0 || c.DiametreMM <= 0 {
		return "", fmt.Errorf("%s : dimensions de la cartouche incomplètes", c.ID)
	}
	if c.LongueurMM > largeurCadre-2*margeGauche {
		return "", fmt.Errorf("%s : cartouche de %g mm trop longue pour le cadre", c.ID, c.LongueurMM)
	}
	etui, balle, err := ProfilCartouche(c)
	if err != nil {
		return "", err
	}
	plomb := c.ID == "22lr" // balle nue en plomb ; les autres sont chemisées

	s := &svg{}
	s.f(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" width="%g" height="%g">`+"\n",
		largeurCadre, hauteurCadre, largeurCadre*4, hauteurCadre*4)
	s.f(`<rect width="%g" height="%g" rx="3" fill="#f4f1ea"/>`+"\n", largeurCadre, hauteurCadre)
	s.texte(margeGauche, 8, 5, `font-weight="bold" fill="#2b2b2b"`, c.Nom)

	couleurBalle, bordBalle := "#b8733a", "#6e3f17"
	if plomb {
		couleurBalle, bordBalle = "#8d9196", "#4a4d52"
	}
	s.f(`<path d="%s" fill="%s" stroke="%s" stroke-width="0.3"/>`+"\n", chemin(balle), couleurBalle, bordBalle)
	s.f(`<path d="%s" fill="#d1a94f" stroke="#7a5a17" stroke-width="0.3"/>`+"\n", chemin(etui))

	// Cotes : longueur totale et longueur de l'étui, sous la cartouche.
	bas := axe + 11 + 7 // sous la plus grosse cartouche, au même endroit pour toutes
	cote(s, margeGauche, margeGauche+c.LongueurMM, bas+5, "longueur "+mm(c.LongueurMM)+" mm")
	cote(s, margeGauche, margeGauche+c.EtuiMM, bas, "étui "+mm(c.EtuiMM)+" mm")

	// Légende et échelle (1 cm), en haut à droite.
	x := largeurCadre - margeGauche
	s.texte(x, 8, 3.2, `text-anchor="end" fill="#555"`,
		fmt.Sprintf("balle %s mm · culot %s mm (%s)", mm(c.DiametreMM), mm(c.CulotMM), c.TypeCulot))
	s.f(`<path d="M%.2f 13 h-10 M%.2f 12.2 v1.6 M%.2f 12.2 v1.6" stroke="#2b2b2b" stroke-width="0.4"/>`+"\n", x, x, x-10)
	s.texte(x-12, 14, 2.8, `text-anchor="end" fill="#2b2b2b"`, "1 cm")
	s.f("</svg>\n")
	return s.b.String(), nil
}

// cote dessine une ligne de cote horizontale avec son texte.
func cote(s *svg, x0, x1, y float64, txt string) {
	s.f(`<path d="M%.2f %.2f v-1.5 M%.2f %.2f v-1.5 M%.2f %.2f H%.2f" stroke="#666" stroke-width="0.25" fill="none"/>`+"\n",
		x0, y, x1, y, x0, y-0.75, x1)
	s.texte((x0+x1)/2, y-1.3, 2.8, `text-anchor="middle" fill="#444"`, txt)
}

// ProfilCartouche calcule le profil supérieur de l'étui et de la balle, culot
// à gauche ; la cartouche est symétrique autour de son axe.
func ProfilCartouche(c *munitions.Calibre) (etui, balle []Point, err error) {
	rb := c.DiametreMM / 2
	r0 := c.CulotMM / 2
	var p []Point
	x := 0.0
	// Culot : bourrelet qui dépasse, gorge d'extraction ou ceinture.
	switch c.TypeCulot {
	case "bourrelet":
		rr, e := r0+0.9, math.Max(1.0, c.CulotMM*0.1)
		p = append(p, Point{0, rr}, Point{e, rr}, Point{e, r0})
		x = e
	case "gorge":
		e := math.Max(1.0, c.CulotMM*0.1)
		g := e * 0.9
		p = append(p, Point{0, r0 - 0.3}, Point{0.3, r0}, Point{e, r0}, Point{e, r0 - 0.9}, Point{e + g, r0 - 0.9}, Point{e + g + 0.6, r0})
		x = e + g + 0.6
	case "ceinture":
		e := 1.3
		g := 1.1
		ceinture := 4.0
		p = append(p, Point{0, r0 - 0.3}, Point{0.3, r0}, Point{e, r0}, Point{e, r0 - 0.9}, Point{e + g, r0 - 0.9},
			Point{e + g + 0.4, r0}, Point{e + g + ceinture, r0}, Point{e + g + ceinture, r0 - 0.5})
		r0 -= 0.5
		x = e + g + ceinture
	default:
		return nil, nil, fmt.Errorf("%s : type de culot %q inconnu (bourrelet, gorge, ceinture)", c.ID, c.TypeCulot)
	}

	rc := rb + 0.35 // rayon extérieur du collet
	droit := r0-rc < 0.5
	if droit {
		// Étui droit (.22 LR) : même diamètre jusqu'à la bouche.
		p = append(p, Point{c.EtuiMM, r0})
	} else {
		col := math.Max(c.DiametreMM*0.9, 4)        // longueur du collet
		ep := r0 * 0.97                             // rayon à l'épaulement, le corps est légèrement conique
		lep := (ep - rc) / math.Tan(32*math.Pi/180) // épaulement à 32°
		xe := c.EtuiMM - col - lep                  // début de l'épaulement
		if xe <= x {
			return nil, nil, fmt.Errorf("%s : étui trop court pour son épaulement", c.ID)
		}
		p = append(p, Point{xe, ep}, Point{xe + lep, rc}, Point{c.EtuiMM, rc})
	}
	p = append(p, Point{c.EtuiMM, rb}) // bouche : la balle sort

	// Balle : partie cylindrique puis ogive jusqu'à la pointe.
	vis := c.LongueurMM - c.EtuiMM
	og := math.Min(vis*0.8, c.DiametreMM*2.8)
	meplat := rb * 0.15
	if c.ID == "22lr" {
		meplat = rb * 0.45 // balle à bout rond
	}
	xo := c.LongueurMM - og
	balle = []Point{{c.EtuiMM - 2, rb}, {xo, rb}}
	// Ogive tangente : un arc de cercle de rayon rho, centré sous le début
	// de l'ogive (donc tangent à la partie cylindrique), qui finit en pointe
	// (ou sur un méplat) au bout de og.
	h := rb - meplat
	rho := (h*h + og*og) / (2 * h)
	for i := 1; i <= 16; i++ {
		d := og * float64(i) / 16 // distance au début de l'ogive
		balle = append(balle, Point{xo + d, rb - rho + math.Sqrt(rho*rho-d*d)})
	}
	return p, balle, nil
}

// chemin ferme un profil supérieur par sa symétrique, culot à gauche.
func chemin(p []Point) string {
	var b strings.Builder
	for i, q := range p {
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&b, "%s%.2f %.2f ", cmd, margeGauche+q.X, axe-q.R)
	}
	for i := len(p) - 1; i >= 0; i-- {
		fmt.Fprintf(&b, "L%.2f %.2f ", margeGauche+p[i].X, axe+p[i].R)
	}
	b.WriteString("Z")
	return b.String()
}
