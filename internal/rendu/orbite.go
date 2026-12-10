package rendu

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Distances de la caméra qui suit la balle, à recul 1.
const (
	reculBalle  = 0.11 // m, autour de la balle
	reculImpact = 1.6  // m, autour de l'impact
)

// orbite : la caméra qui suit la balle tourne autour d'elle à la souris.
// Les angles sont pris dans le repère du vol : azimut 0 = juste derrière,
// positif vers la droite ; site positif vers le haut.
type orbite struct {
	azimutDeg, siteDeg float64
	recul              float64 // facteur de distance, réglé à la molette
}

// orbiteDefaut : de trois quarts arrière, un peu au-dessus et à droite ; la
// cible reste dans le champ, devant la balle.
var orbiteDefaut = orbite{azimutDeg: 25, siteDeg: 8, recul: 1}

// camera renvoie la caméra qui regarde centre depuis l'orbite, dans le
// repère de la direction de vol dir, à la distance base × recul.
func (o orbite) camera(centre, dir vec, base float64) rl.Camera3D {
	droite := dir.Vectoriel(haut)
	if n := droite.Norme(); n > 1e-9 {
		droite = droite.Mul(1 / n)
	} else {
		droite = vec{Z: 1}
	}
	a, s := o.azimutDeg*math.Pi/180, o.siteDeg*math.Pi/180
	off := dir.Mul(-math.Cos(a)).Add(droite.Mul(math.Sin(a))).Mul(math.Cos(s)).Add(haut.Mul(math.Sin(s)))
	pos := centre.Add(off.Mul(base * o.recul))
	return rl.Camera3D{Position: v3(pos), Target: v3(centre), Up: v3(haut), Fovy: 40, Projection: rl.CameraPerspective}
}

// commandesOrbite : souris et molette pendant le suivi de la balle et la vue
// de l'impact. Tant que le joueur bouge la caméra, la vue de l'impact reste.
func (e *etat) commandesOrbite() {
	d := rl.GetMouseDelta()
	if d.X != 0 || d.Y != 0 {
		e.orbite.azimutDeg = math.Mod(e.orbite.azimutDeg+float64(d.X)*0.3, 360)
		e.orbite.siteDeg = math.Max(-70, math.Min(80, e.orbite.siteDeg-float64(d.Y)*0.3))
		e.garderImpact()
	}
	if w := rl.GetMouseWheelMove(); w != 0 {
		e.orbite.recul = math.Max(0.4, math.Min(8, e.orbite.recul*math.Pow(1.15, -float64(w))))
		e.garderImpact()
	}
	if rl.IsKeyPressed(rl.KeyR) {
		e.orbite = orbiteDefaut
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && !e.suivie {
		e.finSuivi = 0 // retour au tireur
	}
}

// garderImpact prolonge la vue de l'impact quand le joueur la regarde.
func (e *etat) garderImpact() {
	if !e.suivie && e.finSuivi > 0 {
		e.finSuivi = math.Max(e.finSuivi, e.p.Temps+2)
	}
}

// auDessusDuSol remonte la caméra si l'orbite la fait passer sous le relief.
func (e *etat) auDessusDuSol(c rl.Camera3D) rl.Camera3D {
	sol := float32(e.p.Relief.Hauteur(float64(c.Position.X), float64(c.Position.Z))) + 0.03
	c.Position.Y = max(c.Position.Y, sol)
	return c
}
