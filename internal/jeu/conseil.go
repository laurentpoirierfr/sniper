package jeu

import (
	"math"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

// Reglage : une position de la hausse et de la dérive de la lunette.
type Reglage struct {
	// Hausse : repère du tambour (au quart près) ou clics de la tourelle,
	// dans l'unité de PositionTambour.
	Hausse      float64
	ClicsDerive int
	// Ce que donne ce réglage, en mrad (+ = vers le haut, vers la droite).
	HausseMrad, DeriveMrad float64
	// HorsPlage : la lunette ne peut pas donner la correction nécessaire.
	HorsPlage bool
}

// Conseil : le réglage qui met la balle au centre de la plaque visée.
type Conseil struct {
	Cible    int
	Distance float64
	Reglage
	// Correction : le réglage déduit de l'écart du dernier tir sur cette
	// plaque, si le carnet en a un (ce que ferait un observateur).
	Correction    *Reglage
	calculeA      float64
	hausse, deriv float64
}

// passage simule un tir vers le centre de la plaque i, sans tremblement,
// avec les corrections données et le vent du moment, et renvoie l'écart du
// passage dans le plan de la plaque (+ = à droite, + = en haut).
func (p *Partie) passage(i int, elev, derive float64) (droite, haut float64, ok bool) {
	c := p.Cibles[i].Plaque
	pt := balistique.PointageVers(p.Oeil, c.Centre)
	tir := balistique.Tir{Proj: p.Munition.Projectile(p.Calibre), Arme: p.Arme, Atmo: p.Atmo, ElevMrad: elev, DeriveMrad: derive}
	// Le conseil connaît la température de l'air, pas celle du canon.
	tir.Proj.VitesseMS = p.Calibre.VitesseA(p.Munition, p.Conditions.TempC)
	bouche, vel := pt.Depart(tir, p.angleZero)
	champ := p.champVent()
	if p.ConseilPoste {
		champ = balistique.VentUniforme(p.VentActuel())
	}
	b := balistique.NouvelleBalleMonde(tir.Proj, p.Atmo, champ, bouche, vel)
	b.AvecEffets(p.effets)
	cote := func(v balistique.Vec3) float64 { return v.Sub(c.Centre).Dot(c.Normale) }
	avant := b.Pos
	for b.T < 5 {
		b.Voler(0.002, nil)
		if da, db := cote(avant), cote(b.Pos); da*db <= 0 && da != db {
			q := avant.Add(b.Pos.Sub(avant).Mul(da / (da - db)))
			d, h := c.PointSurPlaque(q)
			return d, h, true
		}
		avant = b.Pos
	}
	return 0, 0, false
}

// Conseiller renvoie le réglage qui met la balle au centre de la plaque
// visée, pour le vent du moment, et la correction tirée du dernier tir.
// Le calcul est gardé une demi-seconde, ou jusqu'au changement de plaque.
func (p *Partie) Conseiller() (Conseil, bool) {
	i := p.CibleVisee()
	if i < 0 {
		return Conseil{}, false
	}
	if c := p.conseil; c != nil && c.Cible == i && p.Temps-c.calculeA < 0.5 {
		c.Correction = p.correction(i)
		return *c, true
	}
	dist := p.Cibles[i].Distance
	elev, der := 0.0, 0.0
	for range 5 {
		d, h, ok := p.passage(i, elev, der)
		if !ok {
			return Conseil{}, false
		}
		elev -= h / dist * 1000
		der -= d / dist * 1000
	}
	if p.TableMer {
		elev = p.hausseTable(dist)
	}
	c := &Conseil{Cible: i, Distance: dist, calculeA: p.Temps, hausse: elev, deriv: der}
	c.Reglage = p.reglagePour(elev, der)
	p.conseil = c
	c.Correction = p.correction(i)
	return *c, true
}

// hausseTable : la hausse, en mrad, que donne pour cette distance une table
// calculée au niveau de la mer (15 °C, air sec) et pour un tir à plat.
func (p *Partie) hausseTable(dist float64) float64 {
	tir := balistique.Tir{Proj: p.Munition.Projectile(p.Calibre), Arme: p.Arme, Atmo: balistique.Standard()}
	pts := balistique.SimulerAvecZero(tir, p.angleZero, dist, dist)
	if len(pts) == 0 {
		return 0
	}
	return -pts[len(pts)-1].ChuteMrad
}

// reglagePour convertit des corrections en mrad dans les unités de la lunette.
func (p *Partie) reglagePour(elev, der float64) Reglage {
	var r Reglage
	if p.Tambour != nil {
		// Le repère, au quart près, qui donne l'élévation la plus proche.
		best := math.Inf(1)
		max := float64(len(p.Tambour.Elev) - 1)
		for pos := 0.0; pos <= max+1e-9; pos += 0.25 {
			if e := math.Abs(p.Tambour.Elevation(pos) - elev); e < best {
				best, r.Hausse = e, pos
			}
		}
		r.HausseMrad = p.Tambour.Elevation(r.Hausse)
		// Hors plage : au-delà du dernier repère ou en deçà du premier. Entre
		// deux quarts, l'écart peut dépasser 0,3 mrad avec une balle lente.
		r.HorsPlage = elev > p.Tambour.Elevation(max)+0.3 || elev < p.Tambour.Elevation(0)-0.3
	} else {
		lim, _ := p.Lunette.Hausse.PlageMrad()
		n := p.Hausse.Clics(elev)
		m := p.Hausse.Clics(lim)
		r.HorsPlage = n < 0 || n > m
		r.Hausse = float64(max(0, min(m, n)))
		r.HausseMrad = p.Hausse.Mrad(int(r.Hausse))
	}
	lim, _ := p.Lunette.Derive.PlageMrad()
	m := p.Derive.Clics(lim)
	n := p.Derive.Clics(der)
	r.HorsPlage = r.HorsPlage || n < -m || n > m
	r.ClicsDerive = max(-m, min(m, n))
	r.DeriveMrad = p.Derive.Mrad(r.ClicsDerive)
	return r
}

// correction : d'après l'écart noté au dernier tir sur la plaque i, le
// réglage qui ramène la balle au centre. Nil si le carnet n'en a pas.
func (p *Partie) correction(i int) *Reglage {
	if len(p.Carnet) == 0 {
		return nil
	}
	e := p.Carnet[len(p.Carnet)-1]
	if !e.Ecart || e.Cible != p.Cibles[i].Nom || e.Distance <= 0 {
		return nil
	}
	// Réglage au moment du tir, puis l'écart ramené en mrad.
	var elev float64
	if p.Tambour != nil {
		elev = p.Tambour.Elevation(e.Tambour)
	} else {
		elev = p.Hausse.Mrad(int(e.Tambour))
	}
	der := p.Derive.Mrad(e.ClicsDerive)
	// L'écart en hauteur est mesuré sur la plaque, verticale ; l'œil le voit
	// raccourci par l'angle de tir, comme l'écart vu dans la lunette.
	ligne := p.Cibles[i].Plaque.Centre.Sub(p.Oeil)
	haut := e.EcartHaut * math.Hypot(ligne.X, ligne.Z) / ligne.Norme()
	r := p.reglagePour(elev-haut/e.Distance*1000, der-e.EcartDroite/e.Distance*1000)
	return &r
}

// Appliquer règle la lunette.
func (p *Partie) Appliquer(r Reglage) {
	p.PositionTambour = r.Hausse
	p.ClicsDerive = r.ClicsDerive
}
