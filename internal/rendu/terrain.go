package rendu

import (
	"math"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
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
	modele rl.Model
}

// epingles garde en place la mémoire Go des maillages, que raylib lit
// directement : elle ne doit jamais être déplacée ni libérée.
var epingles runtime.Pinner

// nouveauTerrain construit le maillage d'une grille et sa texture.
// Le maillage reprend exactement les altitudes de la grille et la même
// découpe en triangles : le sol dessiné est celui que touche la balle.
func nouveauTerrain(g *monde.Grille, couleur func(x, z, h, pente float64) rl.Color, texelsParMaille int) terrain {
	nx, nz := g.NX, g.NZ
	sommets := make([]float32, 0, 3*nx*nz)
	coords := make([]float32, 0, 2*nx*nz)
	normales := make([]float32, 0, 3*nx*nz)
	for i := range nx {
		for j := range nz {
			x, z := g.X0+float64(i)*g.Pas, g.Z0+float64(j)*g.Pas
			sommets = append(sommets, float32(x), float32(g.H[i*nz+j]), float32(z))
			coords = append(coords, float32(i)/float32(nx-1), float32(j)/float32(nz-1))
			n := normale(g, x, z)
			normales = append(normales, float32(n.X), float32(n.Y), float32(n.Z))
		}
	}
	// Deux triangles par maille, coupée par la diagonale (i, j+1)–(i+1, j),
	// dans le sens qui les rend visibles d'en haut.
	indices := make([]uint16, 0, 6*(nx-1)*(nz-1))
	k := func(i, j int) uint16 { return uint16(i*nz + j) }
	for i := range nx - 1 {
		for j := range nz - 1 {
			indices = append(indices, k(i, j), k(i, j+1), k(i+1, j), k(i+1, j), k(i, j+1), k(i+1, j+1))
		}
	}
	epingles.Pin(&sommets[0])
	epingles.Pin(&coords[0])
	epingles.Pin(&normales[0])
	epingles.Pin(&indices[0])
	mesh := rl.Mesh{
		VertexCount: int32(nx * nz), TriangleCount: int32(len(indices) / 3),
		Vertices: &sommets[0], Texcoords: &coords[0], Normals: &normales[0], Indices: &indices[0],
	}
	epingles.Pin(&mesh)
	rl.UploadMesh(&mesh, false)
	modele := rl.LoadModelFromMesh(mesh)

	// Texture : couleur du sol et éclairage du soleil, calculés une fois.
	w, h := (nx-1)*texelsParMaille, (nz-1)*texelsParMaille
	pix := make([]byte, 4*w*h)
	for u := range w {
		for v := range h {
			x := g.X0 + (float64(u)+0.5)/float64(w)*g.Pas*float64(nx-1)
			z := g.Z0 + (float64(v)+0.5)/float64(h)*g.Pas*float64(nz-1)
			n := normale(g, x, z)
			lum := 0.45 + 0.65*math.Max(0, n.Dot(soleil))
			c := couleur(x, z, g.Hauteur(x, z), math.Sqrt(1-n.Y*n.Y)/n.Y)
			q := 4 * (v*w + u)
			pix[q] = byte(math.Min(255, float64(c.R)*lum))
			pix[q+1] = byte(math.Min(255, float64(c.G)*lum))
			pix[q+2] = byte(math.Min(255, float64(c.B)*lum))
			pix[q+3] = 255
		}
	}
	tex := rl.LoadTextureFromImage(rl.NewImage(pix, int32(w), int32(h), 1, rl.UncompressedR8g8b8a8))
	rl.GenTextureMipmaps(&tex)
	rl.SetTextureFilter(tex, rl.FilterTrilinear)
	rl.SetMaterialTexture(modele.Materials, rl.MapDiffuse, tex)
	return terrain{modele: modele}
}

// normale renvoie la normale unitaire du relief en un point.
func normale(g *monde.Grille, x, z float64) balistique.Vec3 {
	e := g.Pas / 2
	dx := (g.Hauteur(x+e, z) - g.Hauteur(x-e, z)) / (2 * e)
	dz := (g.Hauteur(x, z+e) - g.Hauteur(x, z-e)) / (2 * e)
	n := balistique.Vec3{X: -dx, Y: 1, Z: -dz}
	return n.Mul(1 / n.Norme())
}

func (t terrain) dessiner() { rl.DrawModel(t.modele, rl.NewVector3(0, 0, 0), 1, rl.White) }

// couleurVallee : terre ocre au fond, roche sur les pentes, quelques taches.
func couleurVallee(x, z, _, pente float64) rl.Color {
	n := tache(x, z)
	terre := melange(rl.NewColor(184, 156, 112, 255), rl.NewColor(160, 136, 98, 255), n)
	roche := melange(rl.NewColor(128, 116, 104, 255), rl.NewColor(104, 96, 90, 255), n)
	return melange(terre, roche, lisse(0.25, 0.7, pente))
}

// couleurSol renvoie la couleur du sol d'un paysage, enneigé ou non. La
// neige tient sur les pentes douces ; les pentes raides restent en roche.
func couleurSol(paysage string, neige bool) func(x, z, h, pente float64) rl.Color {
	base := couleurVallee
	switch paysage {
	case jeu.Foret:
		base = func(x, z, _, pente float64) rl.Color {
			n := tache(x, z)
			humus := melange(rl.NewColor(96, 98, 62, 255), rl.NewColor(78, 72, 52, 255), n)
			roche := melange(rl.NewColor(110, 106, 96, 255), rl.NewColor(92, 88, 82, 255), n)
			return melange(humus, roche, lisse(0.3, 0.8, pente))
		}
	case jeu.Ville:
		base = func(x, z, h, pente float64) rl.Color {
			return melange(couleurVallee(x, z, h, pente), rl.NewColor(150, 142, 130, 255), 0.4)
		}
	}
	if !neige {
		return base
	}
	return func(x, z, h, pente float64) rl.Color {
		n := tache(x, z)
		blanc := melange(rl.NewColor(240, 242, 246, 255), rl.NewColor(214, 222, 232, 255), n)
		return melange(blanc, base(x, z, h, pente), lisse(0.6, 1.1, pente))
	}
}

// couleurMontagnesNeige : tout le relief lointain sous la neige, sauf les à-pics.
func couleurMontagnesNeige(x, z, h, pente float64) rl.Color {
	c := couleurSol(jeu.Aride, true)(x, z, h, pente)
	if _, eb := cartes(); eb != nil {
		c = melange(c, roche(x, z, h), lisse(0.9, 1.5, pente))
	}
	return melange(c, brume, 0.75*lisse(400, 4500, math.Hypot(x, z)))
}

// brume : couleur de l'air au loin, qui se mélange au relief avec la distance.
var brume = rl.NewColor(176, 198, 214, 255)

// roche : la roche nue des montagnes, en strates presque horizontales,
// ondulées, de teintes ocre, grise et rouille.
func roche(x, z, h float64) rl.Color {
	s := h/23 + 2.5*bruitDoux(x/700, z/700) + 0.6*bruitDoux(x/90, z/90)
	f := 0.5 + 0.5*math.Sin(s)
	g := 0.5 + 0.5*math.Sin(s*0.37+1.7)
	c := melange(rl.NewColor(132, 118, 102, 255), rl.NewColor(150, 128, 100, 255), f)
	c = melange(c, rl.NewColor(112, 104, 98, 255), 0.6*g)
	return melange(c, rl.NewColor(146, 104, 78, 255), 0.35*lisse(0.75, 1, f*g))
}

// couleurMontagnes : roche en strates sur les pentes, éboulis clairs au
// pied des ravines, terre sur les replats, neige sur les sommets, et
// brume avec la distance.
func couleurMontagnes(x, z, h, pente float64) rl.Color {
	_, eb := cartes()
	if eb == nil {
		c := couleurVallee(x, z, h, pente)
		c = melange(c, rl.NewColor(236, 238, 242, 255), lisse(800, 1100, h+80*tache(x, z))*(1-lisse(0.7, 1.4, pente)))
		return melange(c, brume, 0.75*lisse(400, 4500, math.Hypot(x, z)))
	}
	// Vu de loin, une tache plus large que celle du sol de la vallée.
	n := 0.5 + 0.5*bruitDoux(x/170, z/170)
	terre := melange(rl.NewColor(176, 150, 110, 255), rl.NewColor(150, 128, 96, 255), n)
	c := melange(terre, roche(x, z, h), lisse(0.35, 0.8, pente))
	// Les éboulis, au pied des ravines : seulement dans la montagne, pas
	// sur les replats que le jeu abaisse pour rejoindre la vallée.
	eboulis := melange(rl.NewColor(170, 150, 120, 255), rl.NewColor(150, 134, 110, 255), n)
	c = melange(c, eboulis, 0.8*lisse(0.1, 0.5, eb.en(x, z))*lisse(250, 600, h)*(1-lisse(0.9, 1.3, pente)))
	// La neige tient sur les sommets, au-dessus de 1 850 m environ, pas sur
	// les à-pics.
	neige := lisse(1800, 2000, h+120*bruitDoux(x/400, z/400)) * (1 - lisse(0.7, 1.2, pente))
	c = melange(c, rl.NewColor(236, 238, 242, 255), neige)
	// Le brouillard du shader voile déjà le lointain : un peu de brume suffit.
	return melange(c, brume, 0.4*lisse(800, 5000, math.Hypot(x, z)))
}

// montagnes : un grand relief décoratif autour de la vallée, que la balle ne
// peut pas atteindre. Il reste sous la vallée là où elle existe. Les crêtes
// et les ravines viennent de la carte de blender/montagnes.py, étirée à la
// hauteur voulue et écartée de la vallée.
func montagnes(rayonVallee, bas float64) *monde.Grille {
	rel, _ := cartes()
	n := 129
	if rel != nil {
		n = 255 // au plus 65 536 sommets par maillage
	}
	pas := 10240.0 / float64(n-1)
	demi := pas * float64(n-1) / 2
	g := &monde.Grille{X0: -demi, Z0: -demi, Pas: pas, NX: n, NZ: n, H: make([]float64, n*n)}
	for i := range n {
		for j := range n {
			x, z := g.X0+float64(i)*pas, g.Z0+float64(j)*pas
			r := math.Hypot(x, z)
			// Le long de la vallée (nord-sud), les montagnes s'éloignent davantage.
			axe := math.Hypot(x*0.45, z)
			// Dans la vallée, le fond passe sous son point le plus bas (bas) :
			// il ne doit pas recouvrir une pente qui descend.
			fond := math.Min(-60, bas-30)
			h := fond + (160-fond)*lisse(rayonVallee*0.95, rayonVallee*2.2, axe)
			if rel != nil {
				d := rel.en(x, z)
				// Sur les flancs, les montagnes montent dès la vallée ; dans
				// son axe, elles la ferment plus loin, un peu moins hautes.
				e := math.Max(lisse(rayonVallee*1.4, 4600, axe), 0.85*lisse(rayonVallee*1.3, 3400, r))
				h += e * (100 + 2000*math.Pow(d, 1.2))
			} else {
				h += 1300 * lisse(rayonVallee*1.8, 5000, axe)
				h += 380 * lisse(rayonVallee, 3000, r) * (0.6*bruitDoux(x/900, z/900) + 0.4*bruitDoux(x/300, z/300))
			}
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
