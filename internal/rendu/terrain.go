package rendu

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/monde"
)

// Direction du soleil (vers le soleil) : sud-est, 40° au-dessus de l'horizon.
var soleil = func() balistique.Vec3 {
	d := balistique.Direction(135).Mul(math.Cos(40 * math.Pi / 180))
	d.Y = math.Sin(40 * math.Pi / 180)
	return d
}()

// terrain : un relief prêt à dessiner.
type terrain struct {
	modele   rl.Model
	position rl.Vector3
}

// nouveauTerrain construit le maillage d'une grille et sa texture.
// L'image de hauteurs reprend exactement les 256 niveaux de la grille
// quantifiée : le sol dessiné est celui que touche la balle.
func nouveauTerrain(g *monde.Grille, couleur func(x, z, h, pente float64) rl.Color, texelsParMaille int) terrain {
	bas, haut := g.Etendue()
	etendue := math.Max(haut-bas, 1e-6)
	hauteurs := make([]byte, 4*g.NX*g.NZ)
	for i := range g.NX {
		for j := range g.NZ {
			v := byte(math.Round((g.H[i*g.NZ+j] - bas) / etendue * monde.Niveaux))
			k := 4 * (j*g.NX + i) // pixel (i, j) : i le long de X, j le long de Z
			hauteurs[k], hauteurs[k+1], hauteurs[k+2], hauteurs[k+3] = v, v, v, 255
		}
	}
	img := rl.NewImage(hauteurs, int32(g.NX), int32(g.NZ), 1, rl.UncompressedR8g8b8a8)
	taille := rl.NewVector3(float32(g.Pas*float64(g.NX-1)), float32(etendue), float32(g.Pas*float64(g.NZ-1)))
	mesh := rl.GenMeshHeightmap(*img, taille)
	modele := rl.LoadModelFromMesh(mesh)

	// Texture : couleur du sol et éclairage du soleil, calculés une fois.
	w, h := (g.NX-1)*texelsParMaille, (g.NZ-1)*texelsParMaille
	pix := make([]byte, 4*w*h)
	for u := range w {
		for v := range h {
			x := g.X0 + (float64(u)+0.5)/float64(w)*g.Pas*float64(g.NX-1)
			z := g.Z0 + (float64(v)+0.5)/float64(h)*g.Pas*float64(g.NZ-1)
			e := g.Pas / 2
			dx := (g.Hauteur(x+e, z) - g.Hauteur(x-e, z)) / (2 * e)
			dz := (g.Hauteur(x, z+e) - g.Hauteur(x, z-e)) / (2 * e)
			n := balistique.Vec3{X: -dx, Y: 1, Z: -dz}
			n = n.Mul(1 / n.Norme())
			lum := 0.45 + 0.65*math.Max(0, n.Dot(soleil))
			c := couleur(x, z, g.Hauteur(x, z), math.Hypot(dx, dz))
			k := 4 * (v*w + u)
			pix[k] = byte(math.Min(255, float64(c.R)*lum))
			pix[k+1] = byte(math.Min(255, float64(c.G)*lum))
			pix[k+2] = byte(math.Min(255, float64(c.B)*lum))
			pix[k+3] = 255
		}
	}
	tex := rl.LoadTextureFromImage(rl.NewImage(pix, int32(w), int32(h), 1, rl.UncompressedR8g8b8a8))
	rl.GenTextureMipmaps(&tex)
	rl.SetTextureFilter(tex, rl.FilterTrilinear)
	rl.SetMaterialTexture(modele.Materials, rl.MapDiffuse, tex)

	return terrain{modele: modele, position: rl.NewVector3(float32(g.X0), float32(bas), float32(g.Z0))}
}

func (t terrain) dessiner() { rl.DrawModel(t.modele, t.position, 1, rl.White) }

// couleurVallee : terre ocre au fond, roche sur les pentes, quelques taches.
func couleurVallee(x, z, _, pente float64) rl.Color {
	n := tache(x, z)
	terre := melange(rl.NewColor(184, 156, 112, 255), rl.NewColor(160, 136, 98, 255), n)
	roche := melange(rl.NewColor(128, 116, 104, 255), rl.NewColor(104, 96, 90, 255), n)
	return melange(terre, roche, lisse(0.25, 0.7, pente))
}

// brume : couleur de l'air au loin, qui se mélange au relief avec la distance.
var brume = rl.NewColor(176, 198, 214, 255)

// couleurMontagnes : roche, neige sur les sommets, et brume avec la distance.
func couleurMontagnes(x, z, h, pente float64) rl.Color {
	c := couleurVallee(x, z, h, pente)
	c = melange(c, rl.NewColor(236, 238, 242, 255), lisse(800, 1100, h+80*tache(x, z))*(1-lisse(0.7, 1.4, pente)))
	return melange(c, brume, 0.75*lisse(400, 4500, math.Hypot(x, z)))
}

// montagnes : un grand relief décoratif autour de la vallée, que la balle ne
// peut pas atteindre. Il reste sous la vallée là où elle existe.
func montagnes(rayonVallee float64) *monde.Grille {
	n, pas := 129, 80.0
	demi := pas * float64(n-1) / 2
	g := &monde.Grille{X0: -demi, Z0: -demi, Pas: pas, NX: n, NZ: n, H: make([]float64, n*n)}
	for i := range n {
		for j := range n {
			x, z := g.X0+float64(i)*pas, g.Z0+float64(j)*pas
			r := math.Hypot(x, z)
			// Le long de la vallée (nord-sud), les montagnes s'éloignent davantage.
			axe := math.Hypot(x*0.45, z)
			h := -60 + 220*lisse(rayonVallee*0.95, rayonVallee*2.2, axe) + 1300*lisse(rayonVallee*1.8, 5000, axe)
			h += 380 * lisse(rayonVallee, 3000, r) * (0.6*bruitDoux(x/900, z/900) + 0.4*bruitDoux(x/300, z/300))
			g.H[i*n+j] = h
		}
	}
	return g
}

func melange(a, b rl.Color, t float64) rl.Color {
	t = math.Max(0, math.Min(1, t))
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return rl.NewColor(m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 255)
}

func lisse(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

// tache : variation douce entre 0 et 1, pour casser l'uniformité du sol.
func tache(x, z float64) float64 { return 0.5 + 0.5*bruitDoux(x/23, z/23) }

// bruitDoux : somme de sinus, suffisante pour un décor.
func bruitDoux(x, z float64) float64 {
	return 0.5*math.Sin(x*1.7+z*0.6) + 0.3*math.Sin(x*-0.8+z*2.3+1.3) + 0.2*math.Sin(x*3.1+z*-2.7+0.7)
}
