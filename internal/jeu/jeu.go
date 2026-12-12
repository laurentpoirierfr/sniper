// Package jeu contient l'état et les règles d'une partie, sans rendu :
// le tireur, son arme et sa lunette, le vent, les cibles et le carnet.
// Le rendu (internal/rendu) lit cet état et transmet les commandes du joueur.
package jeu

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/monde"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

type vec = balistique.Vec3

// Cible : une plaque en acier sur son poteau.
type Cible struct {
	Nom      string
	Plaque   monde.Plaque
	Pied     vec     // pied du poteau, au sol
	Distance float64 // distance à l'œil du tireur
	// Balancement de la plaque après un impact : angle (rad) et vitesse angulaire.
	Angle, VitesseAngle float64
	Touches             int
	// Objet : la cible est une partie de cet objet (le moteur d'un
	// pick-up) plutôt qu'une plaque ; −1 pour une plaque.
	Objet int
}

// Materiel dit si la cible est du matériel plutôt qu'une plaque.
func (c Cible) Materiel() bool { return c.Objet >= 0 }

// Drapeau : un indicateur de vent planté sur le pas de tir.
type Drapeau struct {
	Pied    vec
	Hauteur float64
	// CerfVolant : un cerf-volant de Bilal, Hauteur m au bout de sa ficelle,
	// plutôt qu'un drapeau.
	CerfVolant bool
}

// Vent : vent moyen et rafales, qui changent lentement avec le temps.
type Vent struct {
	VitesseMS     float64 // vitesse moyenne
	ProvenanceDeg float64 // azimut d'où il vient
	Rafales       float64 // amplitude relative des rafales (0,3 = ±30 %)
	Tournant      float64 // amplitude des changements de direction, en degrés
	// Phase : décalage, en s, des rafales : deux zones ne soufflent pas
	// ensemble.
	Phase float64
}

// ZoneVent : le vent qui souffle jusqu'à l'abscisse JusquA (X du monde, le
// long de la ligne de tir) ; la dernière zone vaut aussi au-delà.
type ZoneVent struct {
	JusquA float64
	Vent   Vent
}

// Au renvoie la vitesse et la provenance du vent à l'instant t.
func (v Vent) Au(t float64) (vitesse, provenance float64) {
	t += v.Phase
	r := 1 + v.Rafales*(0.6*math.Sin(t*0.43)+0.3*math.Sin(t*1.37+1)+0.1*math.Sin(t*3.1+2))
	d := v.Tournant * (0.7*math.Sin(t*0.21+0.5) + 0.3*math.Sin(t*0.83))
	return math.Max(0, v.VitesseMS*r), v.ProvenanceDeg + d
}

// Reflet : le soleil dans une lunette, qui brille par instants : ce qui
// trahit un tireur. Toutes les Periode s, pendant Duree s.
type Reflet struct {
	Pos                   vec
	Periode, Duree, Phase float64
}

// Eclat renvoie l'éclat du reflet à l'instant t, de 0 à 1.
func (r Reflet) Eclat(t float64) float64 {
	u := math.Mod(t+r.Phase, r.Periode)
	if u < 0 || u >= r.Duree {
		return 0
	}
	return math.Sin(math.Pi * u / r.Duree)
}

// Impact : ce que la balle a touché, pour les effets (poussière, son, plaque).
type Impact struct {
	Pos      vec
	Cible    int     // indice de la cible touchée, -1 pour le sol
	Objet    int     // indice de l'objet touché, −1 sinon
	Temps    float64 // instant de l'impact (temps de la partie)
	Distance float64
}

// Entree : une ligne du carnet de tir, notée automatiquement.
type Entree struct {
	Cible       string  // cible visée
	Distance    float64 // m
	VentMS      float64 // vent au moment du tir
	VentHeure   float64 // provenance façon horloge, par rapport à la visée
	Tambour     float64 // position du tambour de hausse
	ClicsDerive int
	Touche      bool
	// Écart du passage de la balle dans le plan de la cible visée, vu du tireur
	// (+ = à droite, + = en haut), en mètres. Absent si la balle n'y est pas arrivée.
	Ecart                  bool
	EcartDroite, EcartHaut float64
}

// Partie : l'état complet d'une partie au stand.
type Partie struct {
	Lieu string
	// Conditions : la météo et l'altitude choisies, dont viennent Atmo et Vent.
	Conditions Conditions
	Atmo       balistique.Atmosphere
	Relief     *monde.Grille
	Cibles     []Cible
	Drapeaux   []Drapeau
	// Lumieres : les lampes et les feux, la nuit.
	Lumieres []Lumiere
	// Reflets : les lunettes qui brillent au soleil.
	Reflets []Reflet
	// Zones : le vent change le long de la ligne de tir ; vide, il est le
	// même partout (Vent).
	Zones []ZoneVent
	// ConseilPoste : le conseil (R) ne connaît que le vent du poste.
	ConseilPoste bool
	// Le décor qui arrête la balle : arbres, immeubles, et la tour du
	// tireur (indice dans Blocs, −1 sans tour). Paysage : Aride, Foret, Ville.
	Arbres  []monde.Arbre
	Blocs   []monde.Bloc
	Rochers []monde.Rocher
	// Objets : véhicules, matériel et gens, qui arrêtent la balle.
	Objets []Objet
	// Route : le milieu de la route, de point en point ; vide sans route.
	Route []vec
	// Plantes : herbes, buissons et cailloux, pour le décor seulement.
	Plantes []Plante
	Tour    int
	Paysage string
	// Mission : le but de la partie ; nil au stand d'exercice.
	Mission *Mission
	// SansTable : pas de table de tir devant le tireur.
	SansTable bool
	// TableMer : la hausse conseillée (R) vient de la table de Lina,
	// calculée au niveau de la mer et pour un tir à plat ; la dérive, elle,
	// reste celle du vent du moment.
	TableMer bool
	Vent     Vent
	Temps    float64

	// Le tireur.
	Oeil        vec
	AzimutDeg   float64 // où il regarde
	SiteDeg     float64
	Oscillation float64 // amplitude du tremblement, en mrad (0 = parfaitement stable)
	souffle     float64 // réserve de souffle, de 0 à 1
	retient     bool

	// Son arme.
	Calibre         *munitions.Calibre
	Munition        *munitions.Munition
	Arme            balistique.Arme
	Lunette         *optiques.Lunette
	Tambour         *balistique.TambourBDC // nil si la hausse est une tourelle
	Hausse          balistique.Tourelle    // si la hausse est une tourelle
	Derive          balistique.Tourelle
	ChevronsAuDela  []float64 // mrad sous le chevron, à hausse maximale
	PositionTambour float64   // repère du tambour (ou clics de hausse si tourelle)
	ClicsDerive     int
	angleZero       float64
	// MiseAuPoint : distance de parallaxe de la lunette, en m.
	MiseAuPoint float64
	// Eclairage : intensité du réticule éclairé, de 0 (éteint) à 5.
	Eclairage int

	// La balle en vol.
	Balle      *balistique.Balle
	Trace      []vec // positions récentes de la balle
	cibleVisee int
	ecartNote  bool
	entree     Entree

	conseil *Conseil // dernier conseil calculé

	Impacts []Impact
	Carnet  []Entree
	// Jumelles : on observe aux jumelles, sans arme : on ne tire pas.
	Jumelles bool
	// Fins : les fins choisies aux chapitres déjà joués (OptionsStand.Fins).
	Fins map[string]string
	// Latitude : en degrés nord, pour l'effet de Coriolis.
	Latitude float64
	// Fusil : l'arme qui porte la lunette ; DispersionMrad, l'écart type de
	// l'angle de départ, l'arme et la munition ensemble, et EcartVitesseMS,
	// celui de la vitesse à la bouche (0 : un tir parfait, sans tremblement).
	Fusil          Fusil
	DispersionMrad float64
	EcartVitesseMS float64
	// Canon : la température du canon, en °C ; Chauffe : il chauffe à
	// chaque coup, et cela compte (pas pour un tir parfait).
	Canon   float64
	Chauffe bool
	// CoupsDepuisNettoyage : les coups tirés depuis le dernier nettoyage
	// du canon.
	CoupsDepuisNettoyage int
	alea                 *rand.Rand
	effets               balistique.Effets
	// riposteT : quand arrive la balle de l'adversaire (0 : aucune).
	riposteT float64
}

// Regarder pointe ce qu'il faut observer, ou mesurer, pour l'objectif k de
// la mission.
func (p *Partie) Regarder(k int) error {
	if p.Mission == nil || k < 0 || k >= len(p.Mission.Objectifs) {
		return fmt.Errorf("pas d'objectif %d", k+1)
	}
	var q vec
	switch o := p.Mission.Objectifs[k]; {
	case o.Observe != nil:
		q = o.Observe.Point
	case o.Estime != nil:
		q = o.Estime.Point
	default:
		return fmt.Errorf("l'objectif %d ne se regarde pas", k+1)
	}
	pt := balistique.PointageVers(p.Oeil, q)
	p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
	return nil
}

// EstimationVisee renvoie l'objectif d'estimation que l'on regarde, ou −1.
func (p *Partie) EstimationVisee() int {
	if p.Mission == nil {
		return -1
	}
	return p.Mission.EstimationVisee(p.Oeil, p.Pointage().Visee())
}

// Observer fait avancer les objectifs d'observation de la mission : le
// tireur regarde-t-il, dans la lunette, ce qu'il doit repérer ?
func (p *Partie) Observer(dt float64, lunette bool) {
	if p.Mission != nil {
		p.Mission.observer(p.Oeil, p.Pointage().Visee(), lunette, dt)
	}
}

// Riposte renvoie la balle de l'adversaire quand elle arrive : un impact
// près du poste, qu'on voit sans l'entendre.
func (p *Partie) Riposte() (Impact, bool) {
	m := p.Mission
	if m == nil || p.riposteT == 0 || p.Temps < p.riposteT {
		return Impact{}, false
	}
	p.riposteT = 0
	if m.Etat != EnCours {
		return Impact{}, false
	}
	// Jamais deux fois au même endroit.
	a := float64(m.Coups) * 2.4
	pos := m.RipostePos.Add(vec{X: 0.12 * math.Cos(a), Z: 0.25 * math.Sin(a)})
	imp := Impact{Pos: pos, Cible: -1, Objet: -1, Temps: p.Temps, Distance: pos.Sub(p.Oeil).Norme()}
	p.Impacts = append(p.Impacts, imp)
	m.dire(Riposte, -1)
	return imp, true
}

// Obstacles renvoie ce que la balle peut toucher : le sol puis les plaques.
func (p *Partie) obstacles() []balistique.Obstacle {
	obs := []balistique.Obstacle{monde.Sol{Relief: p.Relief}}
	for _, c := range p.Cibles {
		obs = append(obs, c.Plaque)
	}
	for _, o := range p.Objets {
		obs = append(obs, o.Boite)
	}
	for _, a := range p.Arbres {
		obs = append(obs, a)
	}
	for _, b := range p.Blocs {
		obs = append(obs, b)
	}
	for _, r := range p.Rochers {
		obs = append(obs, r)
	}
	return obs
}

// Equiper donne au tireur une munition et une lunette, et règle le zéro.
func (p *Partie) Equiper(cat *munitions.Catalogue, lun *optiques.Catalogue, calibre, munition, lunette string) error {
	cal, mun, err := cat.Trouver(calibre, munition)
	if err != nil {
		return err
	}
	l, err := lun.Trouver(lunette)
	if err != nil {
		return err
	}
	p.Calibre, p.Munition, p.Lunette = cal, mun, l
	p.Fusil = Fusils[l.ID]
	p.Canon = p.Conditions.TempC
	p.CoupsDepuisNettoyage = coupsAuDepart
	if p.Oscillation > 0 {
		p.Chauffe = true
		q := cal.Qualite(mun)
		p.DispersionMrad = p.Fusil.DispersionMrad() * q.Facteur
		p.EcartVitesseMS = q.EcartVitesseMS
	}
	p.effets = p.effetsBalle()
	p.Arme = balistique.Arme{HauteurLunetteM: 0.05, ZeroM: cal.ZeroM, AtmoZero: balistique.Standard()}
	if p.angleZero, err = balistique.AngleZero(mun.Projectile(cal), p.Arme); err != nil {
		return err
	}
	if p.Derive, err = l.Derive.Tourelle(); err != nil {
		return err
	}
	p.Tambour, p.ChevronsAuDela = nil, nil
	switch l.Hausse.Type {
	case optiques.Tambour:
		if p.Tambour, err = l.Hausse.TambourBDC(cat, p.Arme.HauteurLunetteM); err != nil {
			return err
		}
		if p.ChevronsAuDela, err = l.Hausse.ViseesAuDela(cat, 3); err != nil {
			return err
		}
		// Le repère du zéro de l'arme.
		p.PositionTambour = p.Arme.ZeroM / l.Hausse.PasM
	default:
		if p.Hausse, err = l.Hausse.Tourelle(); err != nil {
			return err
		}
		p.PositionTambour = 0
	}
	p.ClicsDerive = 0
	p.MiseAuPoint = l.Parallaxe.DistanceM
	p.Eclairage = 0
	if l.Eclairage {
		p.Eclairage = 3
	}
	return nil
}

// ElevationMrad renvoie la hausse affichée sur la lunette.
func (p *Partie) ElevationMrad() float64 {
	if p.Tambour != nil {
		return p.Tambour.Elevation(p.PositionTambour)
	}
	return p.Hausse.Mrad(int(p.PositionTambour))
}

// DeriveMrad renvoie la correction de dérive affichée (+ = à droite).
func (p *Partie) DeriveMrad() float64 { return p.Derive.Mrad(p.ClicsDerive) }

// TournerHausse fait tourner le tambour ou la tourelle de hausse de n crans :
// un quart de repère pour un tambour, un clic pour une tourelle.
func (p *Partie) TournerHausse(n int) {
	if p.Tambour != nil {
		max := float64(len(p.Tambour.Elev) - 1)
		p.PositionTambour = math.Max(0, math.Min(max, math.Round((p.PositionTambour+0.25*float64(n))*4)/4))
		return
	}
	lim, _ := p.Lunette.Hausse.PlageMrad()
	p.PositionTambour = math.Max(0, math.Min(float64(p.Hausse.Clics(lim)), p.PositionTambour+float64(n)))
}

// TournerDerive fait tourner la tourelle de dérive de n clics (+ = à droite).
func (p *Partie) TournerDerive(n int) {
	lim, _ := p.Lunette.Derive.PlageMrad()
	m := p.Derive.Clics(lim)
	p.ClicsDerive = max(-m, min(m, p.ClicsDerive+n))
}

// DistanceTambour renvoie la distance correspondant à la position du tambour.
func (p *Partie) DistanceTambour() float64 {
	if p.Tambour == nil {
		return 0
	}
	return p.PositionTambour * p.Tambour.Pas
}

// RetenirSouffle : tant que le tireur retient son souffle, il tremble moins,
// mais la réserve s'épuise et, vide, le tremblement devient plus fort.
func (p *Partie) RetenirSouffle(oui bool) { p.retient = oui }

// Souffle renvoie la réserve de souffle, de 0 à 1.
func (p *Partie) Souffle() float64 { return p.souffle }

// Tremblement renvoie le décalage de visée dû à la respiration et au pouls,
// en mrad (droite, haut).
func (p *Partie) Tremblement() (droite, haut float64) {
	a := p.Oscillation
	switch {
	case p.retient && p.souffle > 0:
		a *= 0.2
	case p.souffle <= 0.05:
		a *= 2
	}
	t := p.Temps
	// Respiration : lente, surtout verticale ; pouls : petit et rapide.
	haut = a * (0.8*math.Sin(t*1.3) + 0.2*math.Sin(t*7.1))
	droite = a * (0.5*math.Sin(t*0.9+1) + 0.2*math.Sin(t*5.3))
	if p.retient && p.souffle > 0 {
		haut *= 0.3 // la respiration s'arrête, il ne reste que le pouls
	}
	return droite, haut
}

// Pointage renvoie la visée réelle, tremblement compris.
func (p *Partie) Pointage() balistique.Pointage {
	d, h := p.Tremblement()
	return balistique.Pointage{
		Oeil:      p.Oeil,
		AzimutDeg: p.AzimutDeg + d/1000*180/math.Pi,
		SiteDeg:   p.SiteDeg + h/1000*180/math.Pi,
	}
}

// VentActuel renvoie le vecteur du vent au poste de tir, à l'instant présent.
func (p *Partie) VentActuel() vec {
	v, prov := p.Vent.Au(p.Temps)
	return balistique.VentDeCap(v, prov)
}

// VentA renvoie le vent qui souffle en pos : celui de sa zone, ou celui du
// poste s'il n'y a pas de zones.
func (p *Partie) VentA(pos vec) Vent {
	for _, z := range p.Zones {
		if pos.X <= z.JusquA {
			return z.Vent
		}
	}
	if n := len(p.Zones); n > 0 {
		return p.Zones[n-1].Vent
	}
	return p.Vent
}

// champFige : le vent par zones, figé à l'instant du départ du coup.
type champFige struct {
	p *Partie
	t float64
}

func (c champFige) VentEn(pos vec) vec {
	v, prov := c.p.VentA(pos).Au(c.t)
	return balistique.VentDeCap(v, prov)
}

// champVent : le vent que traverse la balle tirée maintenant.
func (p *Partie) champVent() balistique.ChampVent {
	if len(p.Zones) == 0 {
		return balistique.VentUniforme(p.VentActuel())
	}
	return champFige{p, p.Temps}
}

// HeureVent convertit une provenance en heure d'horloge par rapport à la visée.
func (p *Partie) HeureVent(provenance float64) float64 {
	h := math.Mod((provenance-p.AzimutDeg)/30, 12)
	if h <= 0 {
		h += 12
	}
	return h
}

// Tirer lâche le coup, si aucune balle n'est déjà en vol.
func (p *Partie) Tirer() bool {
	if p.Balle != nil || p.Jumelles || (p.Mission != nil && !p.Mission.PeutTirer()) {
		return false
	}
	if p.Mission != nil {
		p.Mission.tir()
	}
	pt := p.Pointage()
	tir := balistique.Tir{
		Proj: p.Munition.Projectile(p.Calibre), Arme: p.Arme, Atmo: p.Atmo,
		ElevMrad: p.ElevationMrad(), DeriveMrad: p.DeriveMrad(),
	}
	// La poudre, plus ou moins chaude, change la vitesse à la bouche.
	tir.Proj.VitesseMS = p.Calibre.VitesseA(p.Munition, p.TemperaturePoudre())
	bouche, vel := pt.Depart(tir, p.angleZero)
	// Le vent est figé pendant le vol, qui dure moins d'une seconde au
	// stand, deux à mille cinq cents mètres.
	p.Balle = balistique.NouvelleBalleMonde(tir.Proj, p.Atmo, p.champVent(), bouche, p.disperser(vel))
	// Le coup parti, le canon a chauffé et s'encrasse.
	if p.Chauffe {
		p.Canon += p.Fusil.ChauffeC
	}
	p.CoupsDepuisNettoyage++
	p.Balle.AvecEffets(p.effets)
	p.Trace = append(p.Trace[:0], bouche)

	p.cibleVisee = p.CibleVisee()
	v, prov := p.Vent.Au(p.Temps)
	p.entree = Entree{
		VentMS: v, VentHeure: p.HeureVent(prov),
		Tambour: p.PositionTambour, ClicsDerive: p.ClicsDerive,
	}
	if p.cibleVisee >= 0 {
		c := p.Cibles[p.cibleVisee]
		p.entree.Cible, p.entree.Distance = c.Nom, c.Distance
	}
	p.ecartNote = false
	return true
}

// CibleVisee renvoie la cible la plus proche du centre du réticule, ou -1.
func (p *Partie) CibleVisee() int {
	dir := p.Pointage().Visee()
	best, idx := 0.02, -1 // au plus 20 mrad du centre
	for i, c := range p.Cibles {
		v := c.Plaque.Centre.Sub(p.Oeil)
		ang := math.Acos(math.Min(1, v.Dot(dir)/v.Norme()))
		if ang < best {
			best, idx = ang, i
		}
	}
	return idx
}

// Avancer fait progresser la partie de dt secondes (temps réel) ; la balle
// avance de dt·ralenti (1 = vitesse normale).
func (p *Partie) Avancer(dt, ralenti float64) (Impact, bool) {
	p.Temps += dt
	p.refroidir(dt)
	if p.retient {
		p.souffle = math.Max(0, p.souffle-dt/6) // six secondes de souffle
	} else {
		p.souffle = math.Min(1, p.souffle+dt/4)
	}
	for i := range p.Cibles {
		c := &p.Cibles[i]
		// Oscillation amortie de la plaque suspendue.
		c.VitesseAngle += (-40*c.Angle - 1.5*c.VitesseAngle) * dt
		c.Angle += c.VitesseAngle * dt
	}
	if p.Balle == nil {
		return Impact{}, false
	}
	avant := p.Balle.Pos
	imp, touche := p.Balle.Voler(dt*ralenti, p.obstacles())
	p.noterPassage(avant, p.Balle.Pos)
	p.Trace = append(p.Trace, p.Balle.Pos)
	if len(p.Trace) > 400 {
		p.Trace = p.Trace[len(p.Trace)-400:]
	}
	if !touche && p.Balle.T < 5 && p.Balle.Pos.Y > p.Relief.Hauteur(p.Balle.Pos.X, p.Balle.Pos.Z)-1 {
		return Impact{}, false
	}
	// Impact, ou balle perdue (sortie du terrain ou trop longue).
	res := Impact{Pos: p.Balle.Pos, Cible: -1, Objet: -1, Temps: p.Temps, Distance: p.Balle.Pos.Sub(p.Oeil).Norme()}
	// Les obstacles sont le sol, puis les plaques, les objets, puis le décor.
	if k := imp.Obstacle - 1 - len(p.Cibles); touche && k >= 0 && k < len(p.Objets) {
		res.Objet = k
		p.Objets[k].Touches++
	}
	if touche && imp.Obstacle > 0 && imp.Obstacle <= len(p.Cibles) {
		res.Cible = imp.Obstacle - 1
		c := &p.Cibles[res.Cible]
		c.Touches++
		if c.Materiel() {
			res.Objet = c.Objet
			p.Objets[c.Objet].Touches++
		}
		c.VitesseAngle += 0.004 * imp.EnergieJ
		p.entree.Touche = res.Cible == p.cibleVisee
		if p.entree.Touche {
			// L'impact est dans le plan de la plaque : c'est l'écart exact.
			p.entree.EcartDroite, p.entree.EcartHaut = c.Plaque.PointSurPlaque(imp.Pos)
			p.entree.Ecart, p.ecartNote = true, true
		}
	}
	p.Carnet = append(p.Carnet, p.entree)
	p.Impacts = append(p.Impacts, res)
	p.Balle = nil
	if p.Mission != nil {
		haut := 0.0
		if p.entree.Ecart && !p.entree.Touche {
			haut = p.entree.EcartHaut
		}
		p.Mission.impact(res.Cible, res.Objet, haut, res.Pos)
		if p.Mission.riposte {
			// L'autre a vu d'où venait le coup : il répond, un peu après.
			p.Mission.riposte = false
			p.riposteT = p.Temps + 1.6
		}
	}
	return res, true
}

// noterPassage relève où la balle traverse le plan de la cible visée.
func (p *Partie) noterPassage(a, b vec) {
	if p.ecartNote || p.cibleVisee < 0 {
		return
	}
	pl := p.Cibles[p.cibleVisee].Plaque
	da, db := a.Sub(pl.Centre).Dot(pl.Normale), b.Sub(pl.Centre).Dot(pl.Normale)
	if (da*db > 0 && math.Abs(db) > 1e-9) || da == db {
		return
	}
	pt := a.Add(b.Sub(a).Mul(da / (da - db)))
	p.entree.EcartDroite, p.entree.EcartHaut = pl.PointSurPlaque(pt)
	p.entree.Ecart, p.ecartNote = true, true
}

// Resume décrit une entrée du carnet en une ligne.
func (e Entree) Resume() string {
	cible := e.Cible
	if cible == "" {
		cible = "aucune cible"
	}
	res := "manqué"
	if e.Touche {
		res = "touché"
	}
	s := fmt.Sprintf("%s (%.0f m) : %s", cible, e.Distance, res)
	if e.Ecart {
		s += fmt.Sprintf(", %s, %s", sens(e.EcartDroite, "à droite", "à gauche"), sens(e.EcartHaut, "haut", "bas"))
	}
	return s
}

func sens(v float64, plus, moins string) string {
	m := moins
	if v >= 0 {
		m = plus
	}
	return fmt.Sprintf("%.0f cm %s", math.Abs(v)*100, m)
}

// Viser tourne le tireur vers le centre d'une cible.
func (p *Partie) Viser(i int) error {
	if i < 0 || i >= len(p.Cibles) {
		return fmt.Errorf("cible %d inexistante (1 à %d)", i+1, len(p.Cibles))
	}
	pt := balistique.PointageVers(p.Oeil, p.Cibles[i].Plaque.Centre)
	p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
	return nil
}
