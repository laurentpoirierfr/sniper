package rendu

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/jeu"
	"github.com/laurentpoirierfr/sniper/internal/monde"
)

// dessinerDecor : les cèdres en cônes et les immeubles en boîtes, si leurs
// modèles manquent.
func dessinerDecor(p *jeu.Partie, cedres, immeubles bool) {
	neige := p.Conditions.Neige
	for i, a := range p.Arbres {
		if cedres {
			dessinerCedre(a, i, neige)
		}
	}
	for i, b := range p.Blocs {
		if !immeubles {
			continue
		}
		dessinerImmeuble(b, i, i == p.Tour, neige)
	}
}

// dessinerCedre : un tronc et trois étages de branches, de plus en plus étroits.
func dessinerCedre(a monde.Arbre, i int, neige bool) {
	tronc := rl.NewColor(92, 66, 46, 255)
	vert := []rl.Color{rl.NewColor(46, 72, 50, 255), rl.NewColor(38, 62, 44, 255), rl.NewColor(54, 80, 54, 255)}[i%3]
	h := a.Hauteur
	rl.DrawCylinderEx(v3(a.Pied), v3(a.Pied.Add(haut.Mul(h*0.5))), float32(a.Rayon), float32(a.Rayon*0.6), 6, tronc)
	for k, f := range []float64{0.18, 0.45, 0.7} {
		base := a.Pied.Add(haut.Mul(h * f))
		sommet := a.Pied.Add(haut.Mul(h * (f + 0.42)))
		r := a.Couronne * (1 - 0.28*float64(k))
		c := vert
		if neige {
			c = melange(vert, rl.NewColor(232, 236, 240, 255), 0.45)
		}
		rl.DrawCylinderEx(v3(base), v3(sommet), float32(r), 0, 9, c)
	}
}

// dessinerImmeuble : une boîte de béton, avec les dalles des étages ; la tour
// du tireur a un toit clair et un muret.
func dessinerImmeuble(b monde.Bloc, i int, tour, neige bool) {
	murs := []rl.Color{
		rl.NewColor(188, 176, 156, 255), rl.NewColor(160, 154, 146, 255),
		rl.NewColor(204, 190, 166, 255), rl.NewColor(142, 132, 120, 255),
	}[i%4]
	if tour {
		murs = rl.NewColor(170, 168, 162, 255)
	}
	centre := b.Min.Add(b.Max).Mul(0.5)
	taille := b.Max.Sub(b.Min)
	rl.DrawCube(v3(centre), float32(taille.X), float32(taille.Y), float32(taille.Z), murs)
	// Les dalles, tous les 3 m : de fines bandes plus sombres.
	dalle := melange(murs, rl.NewColor(60, 58, 54, 255), 0.35)
	for y := b.Min.Y + 5; y < b.Max.Y-0.5; y += 3 {
		c := centre
		c.Y = y
		rl.DrawCube(v3(c), float32(taille.X+0.1), 0.25, float32(taille.Z+0.1), dalle)
	}
	toit := centre
	toit.Y = b.Max.Y + 0.02
	couleurToit := melange(murs, rl.NewColor(90, 86, 80, 255), 0.3)
	if neige {
		couleurToit = rl.NewColor(236, 240, 244, 255)
	}
	rl.DrawCube(v3(toit), float32(taille.X), 0.04, float32(taille.Z), couleurToit)
	if tour {
		// Muret sur trois côtés ; le côté nord, où tire le tireur, reste libre.
		m := float32(0.6)
		y := float32(b.Max.Y) + m/2
		rl.DrawCube(rl.NewVector3(float32(b.Min.X)+0.15, y, float32(centre.Z)), 0.3, m, float32(taille.Z), murs)
		rl.DrawCube(rl.NewVector3(float32(centre.X), y, float32(b.Min.Z)+0.15), float32(taille.X), m, 0.3, murs)
		rl.DrawCube(rl.NewVector3(float32(centre.X), y, float32(b.Max.Z)-0.15), float32(taille.X), m, 0.3, murs)
	}
}
