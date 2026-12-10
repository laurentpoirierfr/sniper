package balistique

import "math"

// Repère du monde, utilisé par le jeu : X = nord, Y = haut, Z = est.
// Il est direct, comme le repère du tireur : un tireur qui regarde vers
// l'azimut 0 (le nord) a exactement le repère du tireur (X devant, Z à droite).
// Les azimuts se comptent en degrés depuis le nord, dans le sens des aiguilles
// d'une montre : 90 = est, 180 = sud, 270 = ouest.

// Direction renvoie le vecteur horizontal unitaire d'un azimut.
func Direction(azimutDeg float64) Vec3 {
	a := azimutDeg * math.Pi / 180
	return Vec3{math.Cos(a), 0, math.Sin(a)}
}

// VersMonde convertit un vecteur du repère d'un tireur qui regarde vers
// azimutDeg (X devant à l'horizontale, Y en haut, Z à droite) dans le repère du monde.
func VersMonde(local Vec3, azimutDeg float64) Vec3 {
	devant := Direction(azimutDeg)
	droite := Vec3{-devant.Z, 0, devant.X}
	return devant.Mul(local.X).Add(Vec3{0, local.Y, 0}).Add(droite.Mul(local.Z))
}

// ChampVent donne la vitesse de l'air (vers où il souffle) en un point du monde.
type ChampVent interface {
	VentEn(pos Vec3) Vec3
}

// VentUniforme : le même vent partout.
type VentUniforme Vec3

// VentEn implémente ChampVent.
func (v VentUniforme) VentEn(Vec3) Vec3 { return Vec3(v) }

// VentDeCap renvoie le vecteur d'un vent de vitesse donnée venant de l'azimut
// provenanceDeg (comme en météo : un vent du nord vient de 0 et souffle vers le sud).
func VentDeCap(vitesseMS, provenanceDeg float64) Vec3 {
	return Direction(provenanceDeg).Mul(-vitesseMS)
}

// zonesTireur adapte des zones de vent du repère du tireur (découpées selon X).
type zonesTireur []Vent

func (z zonesTireur) VentEn(pos Vec3) Vec3 {
	for _, v := range z {
		if v.JusquAM <= 0 || pos.X <= v.JusquAM {
			return v.Vecteur()
		}
	}
	return Vec3{}
}

// Pointage : où regarde le tireur, dans le repère du monde.
type Pointage struct {
	Oeil      Vec3    // position de l'œil, sur l'axe de la lunette
	AzimutDeg float64 // direction de la ligne de visée
	SiteDeg   float64 // inclinaison de la ligne de visée : + vers le haut
}

// PointageVers renvoie le pointage qui place le centre du réticule sur la cible.
func PointageVers(oeil, cible Vec3) Pointage {
	d := cible.Sub(oeil)
	return Pointage{
		Oeil:      oeil,
		AzimutDeg: math.Atan2(d.Z, d.X) * 180 / math.Pi,
		SiteDeg:   math.Atan2(d.Y, math.Hypot(d.X, d.Z)) * 180 / math.Pi,
	}
}

// Visee renvoie la direction unitaire de la ligne de visée.
func (p Pointage) Visee() Vec3 {
	return VersMonde(nouvelleVisee(p.SiteDeg*math.Pi/180, 0).u, p.AzimutDeg)
}

// Depart renvoie la position de la bouche du canon et la vitesse initiale de
// la balle dans le repère du monde. Le site du pointage remplace AngleSiteDeg
// du tir ; la hausse, la dérive et l'arme viennent du tir.
// angleZero vient d'AngleZero, calculé une fois pour l'arme et la munition.
func (p Pointage) Depart(t Tir, angleZero float64) (bouche, vitesse Vec3) {
	t.AngleSiteDeg = p.SiteDeg
	vis := nouvelleVisee(p.SiteDeg*math.Pi/180, t.Arme.HauteurLunetteM)
	bouche = p.Oeil.Sub(VersMonde(vis.oeil, p.AzimutDeg))
	vitesse = VersMonde(VitesseDepart(t, angleZero), p.AzimutDeg)
	return bouche, vitesse
}

// Obstacle : objet que la balle peut toucher (terrain, cible, rocher…).
type Obstacle interface {
	// Traverse indique si le segment a→b touche l'objet, et où :
	// f entre 0 (en a) et 1 (en b).
	Traverse(a, b Vec3) (f float64, touche bool)
}

// Impact : la balle a touché un obstacle.
type Impact struct {
	Obstacle int // indice dans la liste passée à Voler
	Pos, Vel Vec3
	TempsS   float64
	EnergieJ float64
}

// Voler fait avancer la balle de dt secondes, par petits pas, et s'arrête au
// premier obstacle touché. Le jeu l'appelle une fois par image, avec dt réduit
// pour le ralenti. Après un impact, la balle reste au point d'impact.
func (b *Balle) Voler(dt float64, obstacles []Obstacle) (Impact, bool) {
	for restant := dt; restant > 1e-12; {
		h := min(restant, pasTemps)
		prev := *b
		b.Avancer(h)
		restant -= h
		meilleur, idx := 2.0, -1
		for i, o := range obstacles {
			if f, ok := o.Traverse(prev.Pos, b.Pos); ok && f < meilleur {
				meilleur, idx = f, i
			}
		}
		if idx >= 0 {
			b.Pos = prev.Pos.Add(b.Pos.Sub(prev.Pos).Mul(meilleur))
			b.Vel = prev.Vel.Add(b.Vel.Sub(prev.Vel).Mul(meilleur))
			b.T = prev.T + h*meilleur
			return Impact{Obstacle: idx, Pos: b.Pos, Vel: b.Vel, TempsS: b.T, EnergieJ: b.Energie()}, true
		}
	}
	return Impact{}, false
}
