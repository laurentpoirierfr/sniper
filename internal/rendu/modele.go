package rendu

import (
	"fmt"
	"math"
	"os"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
	"github.com/laurentpoirierfr/sniper/internal/monde"
	"github.com/laurentpoirierfr/sniper/internal/rendu/modeles"
)

// chargerModele charge un modèle embarqué (voir le paquet modeles). raylib
// ne lit les modèles que depuis un fichier : il passe par un fichier
// temporaire. Il renvoie nil si le modèle manque ou ne se lit pas, et le
// jeu dessine alors une forme simple à la place.
func chargerModele(nom string, shader rl.Shader) *rl.Model {
	b, err := modeles.Fichiers.ReadFile(nom)
	if err != nil {
		return nil
	}
	dir, err := os.MkdirTemp("", "volkov")
	if err != nil {
		return nil
	}
	defer func() { _ = os.RemoveAll(dir) }()
	f := filepath.Join(dir, nom)
	if err := os.WriteFile(f, b, 0o600); err != nil {
		return nil
	}
	m := rl.LoadModel(f)
	if m.MeshCount == 0 {
		return nil
	}
	mats := m.GetMaterials()
	for i := range mats {
		mats[i].Shader = shader
	}
	return &m
}

// lesModeles : les modèles chargés pour la session.
type lesModeles struct {
	poste  *rl.Model            // le poste de tir, à l'aplomb de l'œil
	fusils map[string]*rl.Model // par lunette, chargés à la demande
	lots   map[string]*rl.Model // cèdres et rochers, par variante, secs ou enneigés
	air    air
	vue    cone        // ce que voit la caméra, pour ne dessiner que ce qui y entre
	tampon []rl.Matrix // les placements retenus, réutilisé d'un lot à l'autre
}

// cone : le champ de la caméra, un cône autour de son axe qui contient
// l'écran entier (sa diagonale).
type cone struct {
	pos, axe rl.Vector3
	cos      float32
}

// regarder règle le cône sur la caméra de l'image à dessiner.
func (m *lesModeles) regarder(cam rl.Camera3D) {
	axe := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
	aspect := float64(rl.GetScreenWidth()) / math.Max(1, float64(rl.GetScreenHeight()))
	demi := math.Atan(math.Tan(float64(cam.Fovy)/2*math.Pi/180) * math.Hypot(1, aspect))
	m.vue = cone{pos: cam.Position, axe: axe, cos: float32(math.Cos(math.Min(demi, math.Pi/2)))}
}

// visibles garde les placements dont la sphère de rayon r autour du pied
// entre dans le cône : un peu plus que l'écran, jamais moins.
func (m *lesModeles) visibles(places []rl.Matrix, r float32) []rl.Matrix {
	m.tampon = m.tampon[:0]
	for _, t := range places {
		v := rl.Vector3{X: t.M12 - m.vue.pos.X, Y: t.M13 - m.vue.pos.Y, Z: t.M14 - m.vue.pos.Z}
		d := rl.Vector3Length(v)
		if d < r || rl.Vector3DotProduct(v, m.vue.axe) >= d*m.vue.cos-r {
			m.tampon = append(m.tampon, t)
		}
	}
	return m.tampon
}

// rayonLot : le rayon de la sphère qui contient un exemplaire, autour de
// son pied, selon le préfixe de ses modèles (à la plus grande échelle).
func rayonLot(prefixe string) float32 {
	switch prefixe {
	case "cedre":
		return 32
	case "immeuble", "tour":
		return 70
	case "rocher":
		return 6
	case "camion", "pickup":
		return 5
	default:
		return 4
	}
}

func nouveauxModeles(a air) *lesModeles {
	return &lesModeles{poste: chargerModele("poste.glb", a.shader), fusils: map[string]*rl.Model{},
		lots: map[string]*rl.Model{}, air: a}
}

// Les cèdres : trois variantes d'un arbre de référence (hauteur et rayon
// de couronne en m), que chaque arbre met à son échelle.
const (
	variantesCedre = 3
	hauteurCedre   = 20.0
	couronneCedre  = 3.5
)

// placerCedres renvoie, pour chaque variante, la matrice de placement de
// chacun des arbres : à l'échelle de sa hauteur et de sa couronne, tourné
// au hasard autour de son tronc.
func placerCedres(arbres []monde.Arbre) [][]rl.Matrix {
	res := make([][]rl.Matrix, variantesCedre)
	for i, a := range arbres {
		k := float32(a.Couronne / couronneCedre)
		t := rl.MatrixScale(k, float32(a.Hauteur/hauteurCedre), k)
		t = rl.MatrixMultiply(t, rl.MatrixRotateY(float32(i)*2.39996)) // angle d'or : pas deux pareils côte à côte
		t = rl.MatrixMultiply(t, rl.MatrixTranslate(float32(a.Pied.X), float32(a.Pied.Y), float32(a.Pied.Z)))
		res[i%variantesCedre] = append(res[i%variantesCedre], t)
	}
	return res
}

// variantesRocher : les rochers de référence ont un rayon de 1 m.
const variantesRocher = 4

// placerRochers renvoie, pour chaque variante, la matrice de placement de
// chacun des rochers : à l'échelle de son rayon et de son aplatissement.
func placerRochers(rochers []monde.Rocher) [][]rl.Matrix {
	res := make([][]rl.Matrix, variantesRocher)
	for i, r := range rochers {
		t := rl.MatrixScale(float32(r.Rayon), float32(r.Rayon*r.Aplat), float32(r.Rayon))
		t = rl.MatrixMultiply(t, rl.MatrixRotateY(float32(i)*2.39996))
		t = rl.MatrixMultiply(t, rl.MatrixTranslate(float32(r.Centre.X), float32(r.Centre.Y), float32(r.Centre.Z)))
		res[i%variantesRocher] = append(res[i%variantesRocher], t)
	}
	return res
}

// lotPlantes : les plantes d'une espèce, par variante de leur modèle.
type lotPlantes struct {
	prefixe string
	places  [][]rl.Matrix
}

// placerPlantes range les plantes du stand par modèle : herbe et buissons
// verts en forêt (sauf sous la neige), secs ailleurs ; chacune à sa
// taille, tournée au hasard.
func placerPlantes(p *jeu.Partie) []lotPlantes {
	vert := p.Paysage == jeu.Foret && !p.Conditions.Neige
	modeles := [...]struct {
		prefixe   string
		variantes int
	}{
		jeu.Touffe:    {map[bool]string{true: "touffe-verte", false: "touffe-seche"}[vert], 3},
		jeu.Buisson:   {map[bool]string{true: "buisson-vert", false: "buisson-sec"}[p.Paysage == jeu.Foret], 3},
		jeu.Genevrier: {"genevrier", 2},
		jeu.Cailloux:  {"cailloux", 3},
	}
	lots := make([]lotPlantes, len(modeles))
	for e, m := range modeles {
		lots[e] = lotPlantes{prefixe: m.prefixe, places: make([][]rl.Matrix, m.variantes)}
	}
	for i, pl := range p.Plantes {
		k := float32(pl.Taille)
		t := rl.MatrixScale(k, k, k)
		t = rl.MatrixMultiply(t, rl.MatrixRotateY(float32(i)*2.39996))
		t = rl.MatrixMultiply(t, rl.MatrixTranslate(float32(pl.Pied.X), float32(pl.Pied.Y), float32(pl.Pied.Z)))
		l := &lots[pl.Espece]
		v := i % len(l.places)
		l.places[v] = append(l.places[v], t)
	}
	return lots
}

// teintesImmeuble : chaque type de bâtiment existe en deux teintes.
const teintesImmeuble = 2

// placerImmeubles renvoie la matrice de placement de chaque bâtiment, par
// modèle (type et teinte), et celle de la tour du tireur : au pied du
// bâtiment, au centre, tourné de son nombre de quarts de tour.
func placerImmeubles(blocs []monde.Bloc, tour int) (immeubles, laTour [][]rl.Matrix) {
	immeubles = make([][]rl.Matrix, teintesImmeuble*len(jeu.TypesImmeubles))
	laTour = make([][]rl.Matrix, 1)
	for i, b := range blocs {
		t := rl.MatrixRotateY(float32(b.Quart) * math.Pi / 2)
		t = rl.MatrixMultiply(t, rl.MatrixTranslate(float32(b.Min.X+b.Max.X)/2, float32(b.Min.Y+2), float32(b.Min.Z+b.Max.Z)/2))
		if i == tour {
			laTour[0] = append(laTour[0], t)
			continue
		}
		k := teintesImmeuble*b.Type + i%teintesImmeuble
		immeubles[k] = append(immeubles[k], t)
	}
	return immeubles, laTour
}

// dessinerLot dessine des modèles en nombre (cedre-1.glb, cedre-2.glb…),
// chaque variante d'un seul appel. Elle renvoie faux si un modèle manque.
func (m *lesModeles) dessinerLot(prefixe string, places [][]rl.Matrix, neige bool) bool {
	for v, pl := range places {
		if len(pl) == 0 {
			continue
		}
		nom := fmt.Sprintf("%s-%d", prefixe, v+1)
		if neige {
			nom += "-neige"
		}
		c, ok := m.lots[nom]
		if !ok {
			c = chargerModele(nom+".glb", m.air.instances.shader)
			m.lots[nom] = c
		}
		if c == nil {
			return false
		}
		if pl = m.visibles(pl, rayonLot(prefixe)); len(pl) > 0 {
			rl.DrawMeshInstanced(c.GetMeshes()[0], c.GetMaterials()[0], pl, len(pl))
		}
	}
	return true
}

// fusilDeLunette : le fusil sur lequel se monte chaque lunette du catalogue.
var fusilDeLunette = map[string]string{
	"pu":           "fusil-mosin.glb",
	"pso1":         "fusil-svd.glb",
	"pso1-1":       "fusil-vss.glb",
	"toz-grigori":  "fusil-toz.glb",
	"tactique-525": "fusil-tactique.glb",
	"m3a":          "fusil-m24.glb",
}

// fusil renvoie le modèle du fusil qui porte la lunette, ou nil.
func (m *lesModeles) fusil(lunette string) *rl.Model {
	if f, ok := m.fusils[lunette]; ok {
		return f
	}
	var f *rl.Model
	if nom, ok := fusilDeLunette[lunette]; ok {
		f = chargerModele(nom, m.air.shader)
	}
	m.fusils[lunette] = f
	return f
}

func (m *lesModeles) fermer() {
	tous := []*rl.Model{m.poste}
	for _, f := range m.fusils {
		tous = append(tous, f)
	}
	for _, c := range m.lots {
		tous = append(tous, c)
	}
	for _, x := range tous {
		if x != nil {
			rl.UnloadModel(*x)
		}
	}
}

// Position du fusil à l'œil nu, dans le repère du tireur (m, rad).
const (
	avantFusil  = 0.25
	basFusil    = -0.06
	droiteFusil = 0.13
	lacetFusil  = 0.06
)

// dessinerFusil dessine le fusil à l'épaule, l'axe de sa lunette dans la
// direction du pointage (tremblement compris). L'origine du modèle est
// l'œil collé à la lunette ; à l'œil nu, le tireur a relevé la tête : le
// fusil est un peu plus bas et à droite, et se voit de trois quarts au lieu
// de n'en montrer que l'oculaire. recul : de 1 au départ du coup à 0 ; le
// fusil part en arrière et se cabre.
func dessinerFusil(f *rl.Model, pt balistique.Pointage, recul float64) {
	if f == nil {
		return
	}
	az := pt.AzimutDeg * math.Pi / 180
	site := (pt.SiteDeg + 4*recul) * math.Pi / 180
	// Le fusil tourné de quelques degrés vers le centre de l'image : le
	// canon file vers la cible et on le voit de côté.
	t := rl.MatrixRotateY(float32(lacetFusil))
	t = rl.MatrixMultiply(t, rl.MatrixTranslate(float32(avantFusil-0.05*recul), basFusil, droiteFusil))
	t = rl.MatrixMultiply(t, rl.MatrixRotateZ(float32(site)))
	t = rl.MatrixMultiply(t, rl.MatrixRotateY(float32(-az)))
	t = rl.MatrixMultiply(t, rl.MatrixTranslate(float32(pt.Oeil.X), float32(pt.Oeil.Y), float32(pt.Oeil.Z)))
	m := *f
	m.Transform = t
	rl.DrawModel(m, rl.NewVector3(0, 0, 0), 1, rl.White)
}
