package rendu

import (
	"bytes"
	"image"
	"image/draw"
	_ "image/jpeg" // les panoramas du ciel
	_ "image/png"  // l'image de garde
	"math"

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
func (v voute) dessiner(cam rl.Camera3D, pl jeu.Pluie) bool {
	if !v.ok {
		return false
	}
	_, horizon := ciel(pl)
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
