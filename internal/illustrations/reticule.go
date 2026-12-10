package illustrations

import (
	"fmt"
	"math"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

// Le réticule est dessiné dans un cercle de 200 unités de diamètre, à
// l'échelle du champ de vision au grossissement maximal.
const (
	cote200 = 200.0
	centre  = 100.0
	rayon   = 96.0
)

// reticule : contexte de dessin d'un réticule.
type reticule struct {
	*svg
	k       float64 // unités de dessin par mrad
	couleur string  // couleur des éléments éclairés
}

// mrad convertit un angle en mrad en unités de dessin.
func (r *reticule) mrad(v float64) float64 { return v * r.k }

// Reticule dessine le réticule d'une lunette, vu à travers l'oculaire.
// mun sert à placer les chevrons de longue distance d'un réticule à tambour.
func Reticule(l *optiques.Lunette, mun *munitions.Catalogue) (string, error) {
	if l.ChampDeg <= 0 || l.GrossMin <= 0 || l.GrossMax < l.GrossMin {
		return "", fmt.Errorf("%s : champ ou grossissement invalide", l.ID)
	}
	champMrad := l.ChampDeg * math.Pi / 180 * 1000 * l.GrossMin / l.GrossMax
	r := &reticule{svg: &svg{}, k: 2 * rayon / champMrad, couleur: "#111"}
	if l.Eclairage {
		r.couleur = "#b3261e"
	}

	r.f(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" width="%g" height="%g">`+"\n",
		cote200, cote200+22, (cote200)*2, (cote200+22)*2)
	r.f(`<rect width="%g" height="%g" rx="6" fill="#1c1c1c"/>`+"\n", cote200, cote200+22)
	r.f(`<defs><clipPath id="champ"><circle cx="%g" cy="%g" r="%g"/></clipPath></defs>`+"\n", centre, centre, rayon)
	r.f(`<circle cx="%g" cy="%g" r="%g" fill="#e3e8e2"/>`+"\n", centre, centre, rayon)
	r.f(`<g clip-path="url(#champ)">` + "\n")

	var err error
	switch l.Reticule.Type {
	case "pointe":
		r.pointe()
	case "chevrons":
		err = r.chevrons(l, mun)
	case "grille":
		r.grille()
	case "mil-dot":
		r.milDot()
	default:
		err = fmt.Errorf("%s : type de réticule %q inconnu", l.ID, l.Reticule.Type)
	}
	if err != nil {
		return "", err
	}
	r.f("</g>\n")
	r.f(`<circle cx="%g" cy="%g" r="%g" fill="none" stroke="#000" stroke-width="3"/>`+"\n", centre, centre, rayon)

	legende := fmt.Sprintf("%s · réticule %s", l.Nom, l.Reticule.Type)
	if l.GrossMax > l.GrossMin {
		legende += fmt.Sprintf(" · vu à %s×", mm(l.GrossMax))
	}
	r.texte(centre, cote200+14, 8, `text-anchor="middle" fill="#e8e8e8"`, legende)
	r.f("</svg>\n")
	return r.b.String(), nil
}

// pointe : réticule de la PU, une pointe verticale et deux barres horizontales.
func (r *reticule) pointe() {
	r.f(`<path d="M96 200 L104 200 L101.3 110 L100 100 L98.7 110 Z" fill="#111"/>` + "\n")
	r.f(`<rect x="0" y="98.4" width="86" height="3.2" fill="#111"/>` + "\n")
	r.f(`<rect x="114" y="98.4" width="86" height="3.2" fill="#111"/>` + "\n")
}

// chevron dessine un chevron dont la pointe est le point visé.
func (r *reticule) chevron(x, y, taille, epaisseur float64) {
	r.f(`<path d="M%.2f %.2f L%.2f %.2f L%.2f %.2f" fill="none" stroke="%s" stroke-width="%.2f" stroke-linejoin="miter"/>`+"\n",
		x-taille, y+taille*1.4, x, y, x+taille, y+taille*1.4, r.couleur, epaisseur)
}

// chevrons : réticule de la PSO-1.
func (r *reticule) chevrons(l *optiques.Lunette, mun *munitions.Catalogue) error {
	r.chevron(centre, centre, 4, 1.3)

	// Trois petits chevrons sous le principal, pour les distances au-delà du
	// dernier repère du tambour (1 100, 1 200 et 1 300 m sur la PSO-1).
	if l.Hausse.Type == optiques.Tambour {
		decalages, err := auDela(l.Hausse, mun)
		if err != nil {
			return err
		}
		for _, d := range decalages {
			r.chevron(centre, centre+r.mrad(d), 2.2, 0.8)
		}
	}

	// Échelle horizontale en millièmes, de part et d'autre du chevron.
	m := balistique.MilliemeRusse
	r.f(`<path d="M%.2f %.2f H%.2f M%.2f %.2f H%.2f" stroke="#111" stroke-width="0.8"/>`+"\n",
		centre-r.mrad(10*m), centre, centre-r.mrad(1*m), centre+r.mrad(1*m), centre, centre+r.mrad(10*m))
	for i := 1; i <= 10; i++ {
		h := 2.5
		if i%5 == 0 {
			h = 5
		}
		for _, sens := range []float64{-1, 1} {
			x := centre + sens*r.mrad(float64(i)*m)
			r.f(`<path d="M%.2f %.2f v%.2f" stroke="#111" stroke-width="0.8"/>`+"\n", x, centre, -h)
		}
	}
	r.texte(centre-r.mrad(10*m), centre-7, 6, `text-anchor="middle" fill="#111"`, "10")
	r.texte(centre+r.mrad(10*m), centre-7, 6, `text-anchor="middle" fill="#111"`, "10")

	// Courbe de distance : hauteur d'un homme debout (1,70 m) de 200 à 1 000 m.
	if l.Reticule.Telemetre != "" {
		x0, x1, y0 := 34.0, 84.0, 150.0
		d := fmt.Sprintf("M%.2f %.2f", x0, y0-r.mrad(1700/200.0))
		for dist := 250.0; dist <= 1000; dist += 50 {
			x := x0 + (dist-200)/800*(x1-x0)
			d += fmt.Sprintf(" L%.2f %.2f", x, y0-r.mrad(1700/dist))
		}
		r.f(`<path d="%s M%.2f %.2f H%.2f" fill="none" stroke="#111" stroke-width="0.8"/>`+"\n", d, x0, y0, x1)
		for i, n := range []string{"2", "4", "6", "8", "10"} {
			x := x0 + float64(i)*(x1-x0)/4
			r.texte(x, y0+7, 5.5, `text-anchor="middle" fill="#111"`, n)
		}
		if l.Reticule.Telemetre == "masque" {
			// Le trait d'encre de Grigori.
			r.f(`<path d="M%.2f %.2f Q%.2f %.2f %.2f %.2f" stroke="#1f2f6b" stroke-width="5" stroke-linecap="round" opacity="0.85" fill="none"/>`+"\n",
				x0-4, y0-4, (x0+x1)/2, y0-12, x1+4, y0-6)
		}
	}
	return nil
}

// auDela renvoie, en mrad sous le chevron principal, la visée pour les trois
// distances qui suivent le dernier repère du tambour.
func auDela(h optiques.Reglage, mun *munitions.Catalogue) ([]float64, error) {
	tb, err := h.TambourBDC(mun, 0.05)
	if err != nil {
		return nil, err
	}
	cal, m, err := mun.Trouver(h.Calibre, h.Munition)
	if err != nil {
		return nil, err
	}
	arme := balistique.Arme{HauteurLunetteM: 0.05, ZeroM: cal.ZeroM, AtmoZero: balistique.Standard()}
	tir := balistique.Tir{Proj: m.Projectile(cal), Arme: arme, Atmo: arme.AtmoZero}
	pts, err := balistique.Simuler(tir, h.PasM, h.PasM*float64(h.Reperes+3))
	if err != nil {
		return nil, err
	}
	dernier := tb.Elev[len(tb.Elev)-1]
	var dec []float64
	for _, p := range pts[h.Reperes:] {
		dec = append(dec, -p.ChuteMrad-dernier)
	}
	return dec, nil
}

// grille : croisée graduée en mrad et grille de points sous le centre.
func (r *reticule) grille() {
	r.f(`<path d="M0 100 H200 M100 0 V200" stroke="#111" stroke-width="0.5"/>` + "\n")
	for i := 1; i <= 50; i++ {
		v := float64(i) * 0.2
		h := 1.6
		if i%5 == 0 {
			h = 3.5
		}
		for _, s := range []float64{-1, 1} {
			x := centre + s*r.mrad(v)
			r.f(`<path d="M%.2f %.2f v%.2f M%.2f %.2f h%.2f" stroke="#111" stroke-width="0.4"/>`+"\n",
				x, centre-h/2, h, centre-h/2, centre+s*r.mrad(v), h)
		}
	}
	for i := 2; i <= 6; i += 2 {
		v := float64(i)
		r.texte(centre+r.mrad(v), centre-5, 4.5, `text-anchor="middle" fill="#111"`, fmt.Sprint(i))
		r.texte(centre-r.mrad(v), centre-5, 4.5, `text-anchor="middle" fill="#111"`, fmt.Sprint(i))
	}
	// Grille de points : une ligne par mrad sous le centre, de plus en plus large.
	for ligne := 1; ligne <= 8; ligne++ {
		for j := -min(ligne, 5); j <= min(ligne, 5); j++ {
			if j == 0 {
				continue
			}
			r.f(`<circle cx="%.2f" cy="%.2f" r="0.9" fill="%s"/>`+"\n",
				centre+r.mrad(float64(j)), centre+r.mrad(float64(ligne)), r.couleur)
		}
	}
	r.f(`<circle cx="100" cy="100" r="1.1" fill="%s"/>`+"\n", r.couleur)
}

// milDot : croisée fine avec des points tous les mrad, et de gros traits au-delà.
func (r *reticule) milDot() {
	e := r.mrad(5)
	r.f(`<path d="M%.2f 100 H%.2f M100 %.2f V%.2f" stroke="#111" stroke-width="0.6"/>`+"\n",
		centre-e, centre+e, centre-e, centre+e)
	r.f(`<path d="M0 100 H%.2f M%.2f 100 H200 M100 0 V%.2f M100 %.2f V200" stroke="#111" stroke-width="4"/>`+"\n",
		centre-e, centre+e, centre-e, centre+e)
	for i := 1; i <= 4; i++ {
		v := r.mrad(float64(i))
		for _, p := range [][2]float64{{centre + v, centre}, {centre - v, centre}, {centre, centre + v}, {centre, centre - v}} {
			r.f(`<circle cx="%.2f" cy="%.2f" r="%.2f" fill="#111"/>`+"\n", p[0], p[1], r.mrad(0.125))
		}
	}
}
