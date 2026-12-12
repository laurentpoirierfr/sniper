package rendu

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
)

// Les objets du chapitre 2 (blender/col.py) : véhicules, matériel, gens,
// dessinés par lots comme les rochers ; la fumée du matériel touché ; les
// cerfs-volants de Bilal.

// modelesObjets : les modèles des objets, dans l'ordre où on les dessine.
var modelesObjets = []string{"pickup", "radio", "generateur", "fut", "camion", "homme", "abri", "tente", "panneau", "parabole", "relais", "projecteur", "mitrailleuse", "couche", "arme", "sacs"}

// placerObjets renvoie, pour chaque modèle, les matrices de placement de
// ses variantes : tourné vers son cap, posé sur son pied.
func placerObjets(p *jeu.Partie) map[string][][]rl.Matrix {
	res := map[string][][]rl.Matrix{}
	for _, o := range p.Objets {
		l := res[o.Modele]
		for len(l) < o.Variante {
			l = append(l, nil)
		}
		// L'avant du modèle regarde +X ; RotateY(a) l'envoie vers (cos a, −sin a).
		t := rl.MatrixMultiply(rl.MatrixRotateY(float32(-o.Cap)), rl.MatrixTranslate(float32(o.Pied.X), float32(o.Pied.Y), float32(o.Pied.Z)))
		l[o.Variante-1] = append(l[o.Variante-1], t)
		res[o.Modele] = l
	}
	return res
}

// dessinerFumees : le matériel touché fume, une colonne qui monte et que
// le vent couche.
func dessinerFumees(p *jeu.Partie) {
	for _, c := range p.Cibles {
		if !c.Materiel() || c.Touches == 0 {
			continue
		}
		v, prov := p.VentA(c.Plaque.Centre).Au(p.Temps)
		vers := balistique.Direction(prov + 180)
		base := c.Plaque.Centre
		for k := range 14 {
			t := math.Mod(p.Temps*0.18+float64(k)/14, 1)
			pos := base.Add(haut.Mul(0.3 + 7*t)).Add(vers.Mul(t * t * (2 + 1.5*v)))
			gris := uint8(60 + 70*t)
			rl.DrawSphere(v3(pos), float32(0.25+1.4*t), rl.Fade(rl.NewColor(gris, gris, gris, 255), float32(0.55*(1-t))))
		}
	}
}

// dessinerCerfVolant : le cerf-volant monte au bout de sa ficelle, couché
// par le vent d'autant plus qu'il souffle fort, et danse dans les rafales.
func dessinerCerfVolant(p *jeu.Partie, d jeu.Drapeau, k int, v float64, vers vec) {
	cote := vec{X: -vers.Z, Z: vers.X}
	// Par vent faible, il tient à peine en l'air ; par vent fort, la
	// ficelle se couche.
	elev := (70 - math.Min(40, v*6)) * math.Pi / 180
	danse := math.Sin(p.Temps*1.3+float64(k)*2.1) * (0.15 + 0.05*v)
	l := d.Hauteur / math.Sin(70*math.Pi/180)
	dir := vers.Mul(math.Cos(elev)).Add(haut.Mul(math.Sin(elev))).Add(cote.Mul(danse))
	kite := d.Pied.Add(dir.Mul(l))
	// La ficelle, qui pend un peu.
	prec := d.Pied
	for i := 1; i <= 8; i++ {
		f := float64(i) / 8
		q := d.Pied.Add(kite.Sub(d.Pied).Mul(f)).Add(haut.Mul(-0.08 * l * f * (1 - f)))
		rl.DrawLine3D(v3(prec), v3(q), rl.NewColor(40, 36, 30, 255))
		prec = q
	}
	// Le losange, face au vent, et sa queue.
	h := haut.Mul(0.9).Add(vers.Mul(-0.3))
	g, dd := cote.Mul(-0.45), cote.Mul(0.45)
	couleurs := []rl.Color{rl.NewColor(214, 48, 38, 255), rl.NewColor(240, 180, 30, 255), rl.NewColor(40, 110, 190, 255)}
	c := couleurs[k%len(couleurs)]
	a, b, e, f := kite.Add(h.Mul(0.6)), kite.Add(dd), kite.Add(h.Mul(-0.6)), kite.Add(g)
	for _, t := range [][3]vec{{a, b, e}, {a, e, f}} {
		rl.DrawTriangle3D(v3(t[0]), v3(t[1]), v3(t[2]), c)
		rl.DrawTriangle3D(v3(t[0]), v3(t[2]), v3(t[1]), c)
	}
	prec = e
	for i := 1; i <= 6; i++ {
		q := e.Add(vers.Mul(0.5 * float64(i))).Add(haut.Mul(-0.3 * float64(i))).Add(cote.Mul(0.25 * math.Sin(p.Temps*4+float64(i))))
		rl.DrawLine3D(v3(prec), v3(q), c)
		prec = q
	}
}

// avecRoute peint la route sur le sol : de la terre battue, plus claire,
// sur 6 m de large, les bords fondus dans le sol.
func avecRoute(p *jeu.Partie, sol func(x, z, h, pente float64) rl.Color) func(x, z, h, pente float64) rl.Color {
	if len(p.Route) < 2 {
		return sol
	}
	return func(x, z, h, pente float64) rl.Color {
		c := sol(x, z, h, pente)
		d := p.DistanceRoute(x, z)
		if d > 5 {
			return c
		}
		// Deux ornières plus sombres, et le milieu tassé.
		q := (d - 1.1) / 0.45
		ornieres := math.Exp(-q * q)
		terre := melange(rl.NewColor(132, 112, 86, 255), rl.NewColor(112, 94, 72, 255), tache(x*3, z*3))
		terre = melange(terre, rl.NewColor(92, 76, 58, 255), 0.6*ornieres)
		if p.Conditions.Neige {
			terre = melange(terre, rl.NewColor(225, 228, 232, 255), 0.5)
		}
		return melange(c, terre, 1-lisse(2.8, 4.2, d))
	}
}

// dessinerReflets : le soleil dans une lunette, un éclat bref qui garde la
// même taille apparente à toute distance.
func dessinerReflets(p *jeu.Partie, cam rl.Camera3D) {
	rl.BeginBlendMode(rl.BlendAdditive)
	for _, r := range p.Reflets {
		a := r.Eclat(p.Temps)
		if a <= 0 {
			continue
		}
		d := float32(r.Pos.Sub(vec{X: float64(cam.Position.X), Y: float64(cam.Position.Y), Z: float64(cam.Position.Z)}).Norme())
		rl.DrawSphere(v3(r.Pos), 0.0006*d*float32(a), rl.NewColor(255, 255, 245, 255))
		rl.DrawSphere(v3(r.Pos), 0.0016*d*float32(a), rl.Fade(rl.NewColor(255, 240, 200, 255), 0.35))
	}
	rl.EndBlendMode()
}

// dessinerLumieres : le halo des projecteurs allumés, et le feu, ses
// bûches et ses flammes, que le vent couche.
func dessinerLumieres(p *jeu.Partie) {
	v, prov := p.Vent.Au(p.Temps)
	vers := balistique.Direction(prov + 180)
	for k, l := range p.Lumieres {
		if !p.Allumee(l) {
			continue
		}
		if !l.Feu {
			// Le halo, à la taille de la lampe : un projecteur, une lanterne.
			r := float32(l.Portee)
			rl.DrawSphere(v3(l.Pos), 0.018*r, rl.NewColor(255, 246, 220, 255))
			rl.BeginBlendMode(rl.BlendAdditive)
			rl.DrawSphere(v3(l.Pos), 0.04*r, rl.Fade(rl.NewColor(255, 214, 150, 255), 0.5))
			rl.DrawSphere(v3(l.Pos), 0.07*r, rl.Fade(rl.NewColor(255, 200, 130, 255), 0.15))
			rl.EndBlendMode()
			continue
		}
		sol := l.Pos.Add(haut.Mul(-0.6))
		for b := range 4 {
			a := float64(b) * math.Pi / 4
			d := vec{X: math.Cos(a), Z: math.Sin(a)}.Mul(0.45)
			rl.DrawCylinderEx(v3(sol.Sub(d).Add(haut.Mul(0.08))), v3(sol.Add(d).Add(haut.Mul(0.08))), 0.06, 0.06, 6, rl.NewColor(60, 40, 26, 255))
		}
		rl.BeginBlendMode(rl.BlendAdditive)
		for f := range 7 {
			ph := p.Temps*(5+float64(f)) + float64(f*7+k)
			h := 0.45 + 0.35*math.Sin(ph)*math.Sin(ph*0.37)
			pied := sol.Add(vec{X: 0.18 * math.Cos(float64(f)*2.4), Y: 0.1, Z: 0.18 * math.Sin(float64(f)*2.4)})
			pointe := pied.Add(haut.Mul(h)).Add(vers.Mul(h * 0.15 * v))
			c := rl.NewColor(255, uint8(120+15*f), 40, 255)
			rl.DrawCylinderEx(v3(pied), v3(pointe), 0.13, 0.0, 6, rl.Fade(c, 0.55))
		}
		rl.EndBlendMode()
	}
}
