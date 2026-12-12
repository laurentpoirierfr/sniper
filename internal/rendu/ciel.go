package rendu

import (
	"bytes"
	"image"
	"image/draw"
	_ "image/jpeg" // les panoramas du ciel
	_ "image/png"  // l'image de garde
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/jeu"
	"github.com/laurentpoirierfr/sniper/internal/rendu/modeles"
)

// La voûte : le ciel calculé par blender/ciel.py, un panorama
// équirectangulaire de l'horizon au zénith, posé sur une demi-sphère qui
// suit l'œil. Le milieu de l'image regarde le nord (+X), l'est (+Z) est
// aux trois quarts. Sous l'horizon, la voûte prolonge la première rangée.
type voute struct {
	modele           rl.Model
	clair, couvert   rl.Texture2D
	hClair, hCouvert rl.Color // l'horizon du panorama, face au nord
	ok               bool
}

// rayonVoute : la voûte est dessinée sans écrire la profondeur, avant le
// reste ; son rayon n'a qu'à tenir entre les plans de coupe.
const rayonVoute = 50

// chargerPanorama décode un panorama embarqué en texture, et mesure la
// couleur de son horizon face au nord, sur ±70°.
func chargerPanorama(nom string) (rl.Texture2D, rl.Color, bool) {
	b, err := modeles.Fichiers.ReadFile(nom)
	if err != nil {
		return rl.Texture2D{}, rl.Color{}, false
	}
	src, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return rl.Texture2D{}, rl.Color{}, false
	}
	img := image.NewRGBA(src.Bounds())
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	var s [3]int
	n := 0
	for x := w * 11 / 36; x < w*25/36; x++ {
		c := img.RGBAAt(x, h-3)
		s[0], s[1], s[2] = s[0]+int(c.R), s[1]+int(c.G), s[2]+int(c.B)
		n++
	}
	horizon := rl.NewColor(uint8(s[0]/n), uint8(s[1]/n), uint8(s[2]/n), 255)
	tex := rl.LoadTextureFromImage(rl.NewImage(img.Pix, int32(w), int32(h), 1, rl.UncompressedR8g8b8a8))
	rl.GenTextureMipmaps(&tex)
	rl.SetTextureFilter(tex, rl.FilterTrilinear)
	rl.SetTextureWrap(tex, rl.WrapClamp)
	return tex, horizon, true
}

// maillageVoute : une sphère vue de l'intérieur, des rangées serrées près
// de l'horizon, où la lunette regarde.
func maillageVoute(hauteurImage int32) rl.Mesh {
	lats := []float64{-40, -5, 0}
	for l := 1.0; l < 20; l++ {
		lats = append(lats, l)
	}
	for l := 20.0; l <= 90; l += 5 {
		lats = append(lats, l)
	}
	const nLon = 128
	bas := 1 - 0.5/float32(hauteurImage) // le milieu de la rangée de l'horizon
	var sommets, coords []float32
	for _, lat := range lats {
		la := lat * math.Pi / 180
		v := float32(1 - lat/90)
		if lat <= 0 {
			v = bas
		}
		v = min(v, bas)
		for i := range nLon + 1 {
			u := float64(i) / nLon
			az := 2*math.Pi*u - math.Pi // u = 0,5 : le nord ; u = 0,75 : l'est
			sommets = append(sommets,
				float32(rayonVoute*math.Cos(la)*math.Cos(az)),
				float32(rayonVoute*math.Sin(la)),
				float32(rayonVoute*math.Cos(la)*math.Sin(az)))
			coords = append(coords, float32(u), v)
		}
	}
	var indices []uint16
	k := func(r, i int) uint16 { return uint16(r*(nLon+1) + i) }
	for r := range len(lats) - 1 {
		for i := range nLon {
			indices = append(indices, k(r, i), k(r+1, i), k(r, i+1), k(r, i+1), k(r+1, i), k(r+1, i+1))
		}
	}
	epingles.Pin(&sommets[0])
	epingles.Pin(&coords[0])
	epingles.Pin(&indices[0])
	mesh := rl.Mesh{
		VertexCount: int32(len(sommets) / 3), TriangleCount: int32(len(indices) / 3),
		Vertices: &sommets[0], Texcoords: &coords[0], Indices: &indices[0],
	}
	epingles.Pin(&mesh)
	rl.UploadMesh(&mesh, false)
	return mesh
}

func chargerVoute() voute {
	var v voute
	var ok1, ok2 bool
	v.clair, v.hClair, ok1 = chargerPanorama("ciel-clair.jpg")
	v.couvert, v.hCouvert, ok2 = chargerPanorama("ciel-couvert.jpg")
	if !ok1 || !ok2 {
		return voute{}
	}
	v.modele = rl.LoadModelFromMesh(maillageVoute(v.clair.Height))
	v.ok = true
	return v
}

func (v voute) fermer() {
	if !v.ok {
		return
	}
	// Le maillage vit dans la mémoire de Go (épinglée), comme celui du
	// relief : raylib ne doit pas le libérer.
	rl.UnloadTexture(v.clair)
	rl.UnloadTexture(v.couvert)
}

// teinteVers renvoie la teinte qui amène la couleur mesurée m sur la
// couleur voulue c (sans pouvoir éclaircir).
func teinteVers(m, c rl.Color) rl.Color {
	f := func(a, b uint8) uint8 {
		if a == 0 {
			return 255
		}
		return uint8(math.Min(255, math.Round(255*float64(b)/float64(a))))
	}
	return rl.NewColor(f(m.R, c.R), f(m.G, c.G), f(m.B, c.B), 255)
}

// dessiner pose la voûte autour de l'œil : le panorama clair par beau
// temps, couvert sous la pluie, teinté pour que l'horizon ait la couleur
// de l'air lointain, où le relief se fond. Renvoie faux sans panorama.
func (v voute) dessiner(cam rl.Camera3D, cond jeu.Conditions) bool {
	if cond.Nuit {
		dessinerEtoiles(cam)
		return true
	}
	if !v.ok {
		return false
	}
	pl := cond.Pluie
	_, horizon := ciel(cond)
	tex, mesure := v.clair, v.hClair
	if pl > jeu.SansPluie {
		tex, mesure = v.couvert, v.hCouvert
	}
	rl.SetMaterialTexture(v.modele.Materials, rl.MapDiffuse, tex)
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.DrawModel(v.modele, cam.Position, 1, teinteVers(mesure, horizon))
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
	return true
}

// etoile : une direction du ciel et son éclat, de 0 à 1.
type etoile struct {
	d     vec
	eclat float64
}

// etoiles : le ciel d'une nuit sans lune, toujours le même : des étoiles
// semées sur la voûte, et deux fois plus le long de la Voie lactée.
var etoiles = func() []etoile {
	alea := rand.New(rand.NewPCG(1986, 4))
	// La Voie lactée : un grand cercle incliné autour de ce pôle.
	pole := vec{X: 0.35, Y: 0.55, Z: 0.76}
	pole = pole.Mul(1 / pole.Norme())
	var res []etoile
	for len(res) < 2400 {
		d := vec{X: alea.NormFloat64(), Y: alea.NormFloat64(), Z: alea.NormFloat64()}
		d = d.Mul(1 / d.Norme())
		if d.Y < -0.03 {
			continue
		}
		// Loin du cercle, on garde une étoile sur trois.
		if b := math.Abs(d.Dot(pole)); b > 0.18 && alea.Float64() > 0.33 {
			continue
		}
		res = append(res, etoile{d: d, eclat: math.Pow(alea.Float64(), 3)})
	}
	return res
}()

// dessinerEtoiles pose les étoiles sur la voûte, autour de l'œil : de
// petits carrés d'un à trois pixels, quel que soit le grossissement, qui
// scintillent un peu.
func dessinerEtoiles(cam rl.Camera3D) {
	px := rayonVoute * float64(cam.Fovy) * math.Pi / 180 / float64(rl.GetScreenHeight())
	o := vec{X: float64(cam.Position.X), Y: float64(cam.Position.Y), Z: float64(cam.Position.Z)}
	t := rl.GetTime()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	for i, e := range etoiles {
		u := e.d.Vectoriel(vec{Y: 1})
		if u.Norme() < 1e-3 {
			u = vec{X: 1}
		}
		u = u.Mul(1 / u.Norme())
		v := u.Vectoriel(e.d)
		s := px * (0.5 + 1.0*e.eclat)
		c := o.Add(e.d.Mul(rayonVoute))
		a := 0.25 + 0.75*e.eclat*(0.85+0.15*math.Sin(t*3+float64(i)))
		// Bas sur l'horizon, l'air épais les éteint.
		a *= lisse(-0.03, 0.15, e.d.Y)
		col := rl.Fade(rl.NewColor(225, 230, 255, 255), float32(a))
		p1, p2, p3, p4 := c.Sub(u.Mul(s)).Sub(v.Mul(s)), c.Add(u.Mul(s)).Sub(v.Mul(s)), c.Add(u.Mul(s)).Add(v.Mul(s)), c.Sub(u.Mul(s)).Add(v.Mul(s))
		rl.DrawTriangle3D(v3(p1), v3(p2), v3(p3), col)
		rl.DrawTriangle3D(v3(p1), v3(p3), v3(p4), col)
	}
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}
