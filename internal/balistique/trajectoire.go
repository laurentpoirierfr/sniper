package balistique

import (
	"errors"
	"math"
)

// bcVersSI convertit un coefficient balistique en lb/in² vers kg/m².
const bcVersSI = 703.0696

// Vec3 est un vecteur 3D (X vers la cible, Y vers le haut, Z vers la droite).
type Vec3 struct{ X, Y, Z float64 }

func (a Vec3) Add(b Vec3) Vec3    { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3    { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Mul(k float64) Vec3 { return Vec3{a.X * k, a.Y * k, a.Z * k} }
func (a Vec3) Dot(b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Norme() float64     { return math.Sqrt(a.Dot(a)) }

// Vectoriel renvoie le produit vectoriel a × b.
func (a Vec3) Vectoriel(b Vec3) Vec3 {
	return Vec3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}

// Projectile : caractéristiques d'une munition.
type Projectile struct {
	MasseKg   float64
	DiametreM float64
	VitesseMS float64 // vitesse à la bouche
	BCG1      float64 // coefficient balistique G1 (lb/in²)
}

// Vent souffle sur une portion du trajet.
// Les zones s'enchaînent dans l'ordre : la zone s'applique jusqu'à JusquAM mètres
// de distance horizontale (0 = jusqu'au bout).
type Vent struct {
	JusquAM   float64
	VitesseMS float64
	DeHeure   float64 // provenance façon horloge : 12 = de face, 3 = de la droite, 9 = de la gauche, 6 = de dos
}

// Vecteur renvoie la vitesse de l'air (vers où il souffle).
func (v Vent) Vecteur() Vec3 {
	a := v.DeHeure * math.Pi / 6 // 30° par heure
	src := Vec3{math.Cos(a), 0, math.Sin(a)}
	return src.Mul(-v.VitesseMS)
}

// Arme : montage lunette et réglage du zéro.
type Arme struct {
	HauteurLunetteM float64    // axe lunette au-dessus de l'axe du canon
	ZeroM           float64    // distance de zérotage
	AtmoZero        Atmosphere // conditions lors du zérotage
}

// Tir rassemble tout ce qui influence un coup.
type Tir struct {
	Proj         Projectile
	Arme         Arme
	Atmo         Atmosphere
	Vents        []Vent
	AngleSiteDeg float64 // inclinaison de la ligne de visée : + vers le haut, − vers le bas
	ElevMrad     float64 // correction de hausse affichée sur la tourelle (+ = vers le haut)
	DeriveMrad   float64 // correction de dérive affichée (+ = vers la droite)
	// Effets : dérive gyroscopique et rotation de la Terre, dans le repère
	// du tireur (voir VersTireur) ; la valeur nulle n'en met aucun.
	Effets Effets
}

// Point d'une trajectoire, exprimé par rapport à la ligne de visée.
type Point struct {
	DistanceM  float64 // le long de la ligne de visée
	TempsS     float64
	VitesseMS  float64
	Mach       float64
	EnergieJ   float64
	ChuteM     float64 // écart vertical à la ligne de visée (− = sous le point visé)
	DeriveM    float64 // écart latéral (+ = à droite)
	ChuteMrad  float64
	DeriveMrad float64
	Position   Vec3 // position dans le monde (bouche du canon = origine)
}

// Balle : état d'un projectile en vol, avancé pas à pas.
// Le jeu l'utilise directement pour la caméra qui suit la balle.
type Balle struct {
	Pos, Vel Vec3
	T        float64
	proj     Projectile
	rho, son float64
	vent     ChampVent // nil = air calme
	effets   Effets
}

// NouvelleBalle crée une balle tirée depuis l'origine du repère du tireur
// (X vers la cible), avec les zones de vent données dans ce repère.
func NouvelleBalle(p Projectile, atmo Atmosphere, vents []Vent, vel Vec3) *Balle {
	return NouvelleBalleMonde(p, atmo, zonesTireur(vents), Vec3{}, vel)
}

// NouvelleBalleMonde crée une balle dans le repère du monde, partant de pos.
// vent peut être nil (air calme).
func NouvelleBalleMonde(p Projectile, atmo Atmosphere, vent ChampVent, pos, vel Vec3) *Balle {
	return &Balle{Pos: pos, Vel: vel, proj: p, rho: atmo.Densite(), son: atmo.VitesseSon(), vent: vent}
}

func (b *Balle) acceleration(pos, vel Vec3) Vec3 {
	rel := vel
	if b.vent != nil {
		rel = vel.Sub(b.vent.VentEn(pos))
	}
	v := rel.Norme()
	k := b.rho * CdG1(v/b.son) * math.Pi / (8 * b.proj.BCG1 * bcVersSI)
	a := rel.Mul(-k * v).Add(Vec3{0, -gravite, 0})
	if b.effets.Terre != (Vec3{}) {
		a = a.Sub(b.effets.Terre.Vectoriel(vel).Mul(2)) // Coriolis
	}
	return a
}

// Avancer fait progresser la balle de dt secondes en un seul pas
// (méthode de Runge-Kutta d'ordre 2). Le pas doit rester petit (0,5 ms) :
// pour une image du jeu, utiliser Voler, qui découpe le temps.
func (b *Balle) Avancer(dt float64) {
	a1 := b.acceleration(b.Pos, b.Vel)
	midPos := b.Pos.Add(b.Vel.Mul(dt / 2))
	midVel := b.Vel.Add(a1.Mul(dt / 2))
	a2 := b.acceleration(midPos, midVel)
	b.Pos = b.Pos.Add(midVel.Mul(dt))
	b.Vel = b.Vel.Add(a2.Mul(dt))
	if g := b.effets.Gyro; g != 0 {
		// La dérive gyroscopique, sur le côté de la trajectoire.
		droite := b.Vel.Vectoriel(Vec3{0, 1, 0})
		if n := droite.Norme(); n > 0 {
			d := g * (math.Pow(b.T+dt, 1.83) - math.Pow(b.T, 1.83))
			b.Pos = b.Pos.Add(droite.Mul(d / n))
		}
	}
	b.T += dt
}

// Mach renvoie la vitesse de la balle en nombre de Mach.
func (b *Balle) Mach() float64 { return b.Vel.Norme() / b.son }

// Energie renvoie l'énergie cinétique en joules.
func (b *Balle) Energie() float64 {
	v := b.Vel.Norme()
	return 0.5 * b.proj.MasseKg * v * v
}

const pasTemps = 0.0005

// geometrie de la ligne de visée pour un angle de site.
type visee struct {
	u, n, oeil Vec3
}

func nouvelleVisee(siteRad, hauteur float64) visee {
	s, c := math.Sin(siteRad), math.Cos(siteRad)
	return visee{
		u:    Vec3{c, s, 0},
		n:    Vec3{-s, c, 0},
		oeil: Vec3{-hauteur * s, hauteur * c, 0},
	}
}

// VitesseDepart calcule le vecteur vitesse à la bouche pour un tir.
func VitesseDepart(t Tir, angleZero float64) Vec3 {
	site := t.AngleSiteDeg * math.Pi / 180
	tangage := site + angleZero + t.ElevMrad/1000
	lacet := t.DeriveMrad / 1000
	v := t.Proj.VitesseMS
	return Vec3{
		v * math.Cos(tangage) * math.Cos(lacet),
		v * math.Sin(tangage),
		v * math.Cos(tangage) * math.Sin(lacet),
	}
}

// ecartA renvoie l'écart vertical à la ligne de visée à une distance donnée (tir à plat, sans vent).
func ecartA(p Projectile, atmo Atmosphere, hauteur, distance, angle float64) float64 {
	b := NouvelleBalle(p, atmo, nil, Vec3{p.VitesseMS * math.Cos(angle), p.VitesseMS * math.Sin(angle), 0})
	prevX, prevY := 0.0, 0.0
	for b.T < 10 {
		b.Avancer(pasTemps)
		if b.Pos.X >= distance {
			f := (distance - prevX) / (b.Pos.X - prevX)
			return prevY + (b.Pos.Y-prevY)*f - hauteur
		}
		prevX, prevY = b.Pos.X, b.Pos.Y
	}
	return math.Inf(-1)
}

// ErrHorsPortee : la munition n'atteint pas la distance de zéro.
var ErrHorsPortee = errors.New("distance de zéro hors de portée")

// AngleZero calcule l'angle entre l'axe du canon et la ligne de visée (rad)
// pour que la balle croise la ligne de visée à la distance de zéro.
func AngleZero(p Projectile, a Arme) (float64, error) {
	lo, hi := -0.01, 0.1
	if ecartA(p, a.AtmoZero, a.HauteurLunetteM, a.ZeroM, hi) < 0 {
		return 0, ErrHorsPortee
	}
	for i := 0; i < 60; i++ {
		mid := (lo + hi) / 2
		if ecartA(p, a.AtmoZero, a.HauteurLunetteM, a.ZeroM, mid) > 0 {
			hi = mid
		} else {
			lo = mid
		}
	}
	return (lo + hi) / 2, nil
}

// Simuler calcule la trajectoire et renvoie un point tous les `pas` mètres
// le long de la ligne de visée, jusqu'à `distanceMax`.
// L'angle de zéro est recalculé à chaque appel : pour des appels répétés
// avec la même arme et la même munition, utiliser SimulerAvecZero.
func Simuler(t Tir, pas, distanceMax float64) ([]Point, error) {
	az, err := AngleZero(t.Proj, t.Arme)
	if err != nil {
		return nil, err
	}
	return SimulerAvecZero(t, az, pas, distanceMax), nil
}

// SimulerAvecZero fait comme Simuler avec un angle de zéro déjà calculé par AngleZero.
func SimulerAvecZero(t Tir, az, pas, distanceMax float64) []Point {
	vis := nouvelleVisee(t.AngleSiteDeg*math.Pi/180, t.Arme.HauteurLunetteM)
	b := NouvelleBalle(t.Proj, t.Atmo, t.Vents, VitesseDepart(t, az))
	b.AvecEffets(t.Effets)

	var pts []Point
	prochain := pas
	prev := *b
	for b.T < 15 && prochain <= distanceMax+1e-9 {
		prev = *b
		b.Avancer(pasTemps)
		if b.Vel.Norme() < 30 {
			break
		}
		d1 := b.Pos.Sub(vis.oeil).Dot(vis.u)
		for d1 >= prochain && prochain <= distanceMax+1e-9 {
			d0 := prev.Pos.Sub(vis.oeil).Dot(vis.u)
			f := (prochain - d0) / (d1 - d0)
			pos := prev.Pos.Add(b.Pos.Sub(prev.Pos).Mul(f))
			vel := prev.Vel.Add(b.Vel.Sub(prev.Vel).Mul(f))
			r := pos.Sub(vis.oeil)
			v := vel.Norme()
			chute, derive := r.Dot(vis.n), r.Z
			pts = append(pts, Point{
				DistanceM:  prochain,
				TempsS:     prev.T + pasTemps*f,
				VitesseMS:  v,
				Mach:       v / b.son,
				EnergieJ:   0.5 * t.Proj.MasseKg * v * v,
				ChuteM:     chute,
				DeriveM:    derive,
				ChuteMrad:  chute / prochain * 1000,
				DeriveMrad: derive / prochain * 1000,
				Position:   pos,
			})
			prochain += pas
		}
	}
	return pts
}
