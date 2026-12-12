package rendu

import (
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/jeu"
)

// Les indicateurs de vent : le mirage dans la lunette, les herbes qui se
// couchent et la poussière qui file au ras du sol.

// Le mirage : l'image est décalée par un bruit étiré en bandes horizontales,
// qui défile avec le vent de travers (derive) et monte sur place sans vent.
const fsMirage = `#version 330
in vec2 fragTexCoord;
in vec4 fragColor;
uniform sampler2D texture0;
uniform float temps;
uniform float ampl;
uniform float derive;
out vec4 finalColor;
float h(vec2 p) { return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453); }
float bruit(vec2 p) {
	vec2 i = floor(p), f = fract(p);
	f = f * f * (3.0 - 2.0 * f);
	return mix(mix(h(i), h(i + vec2(1, 0)), f.x), mix(h(i + vec2(0, 1)), h(i + vec2(1, 1)), f.x), f.y);
}
void main() {
	vec2 uv = fragTexCoord;
	vec2 q = vec2(uv.x * 40.0 - derive * temps, uv.y * 160.0 + temps * 3.0);
	float d = (bruit(q) + 0.5 * bruit(q * 2.3) - 0.75) * ampl;
	uv.y += d;
	uv.x += 0.3 * d;
	finalColor = texture(texture0, uv) * fragColor;
}`

// mirage : le shader et l'image de la scène qu'il déforme.
type mirage struct {
	shader                    rl.Shader
	locTemps, locAmpl, locDer int32
	cible                     rl.RenderTexture2D
	largeur, hauteur          int32
}

func chargerMirage() *mirage {
	m := &mirage{shader: rl.LoadShaderFromMemory("", fsMirage)}
	m.locTemps = rl.GetShaderLocation(m.shader, "temps")
	m.locAmpl = rl.GetShaderLocation(m.shader, "ampl")
	m.locDer = rl.GetShaderLocation(m.shader, "derive")
	return m
}

// image renvoie la texture où dessiner la scène, à la taille de l'écran.
func (m *mirage) image() rl.RenderTexture2D {
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	if w != m.largeur || h != m.hauteur {
		if m.largeur > 0 {
			rl.UnloadRenderTexture(m.cible)
		}
		m.cible = rl.LoadRenderTexture(w, h)
		m.largeur, m.hauteur = w, h
	}
	return m.cible
}

// afficher dessine la scène déformée. ampl est en fraction de l'écran,
// derive en unités de bruit par seconde.
func (m *mirage) afficher(temps, ampl, derive float32) {
	rl.SetShaderValue(m.shader, m.locTemps, []float32{temps}, rl.ShaderUniformFloat)
	rl.SetShaderValue(m.shader, m.locAmpl, []float32{ampl}, rl.ShaderUniformFloat)
	rl.SetShaderValue(m.shader, m.locDer, []float32{derive}, rl.ShaderUniformFloat)
	rl.BeginShaderMode(m.shader)
	// Une texture de rendu est à l'envers : hauteur négative.
	src := rl.NewRectangle(0, 0, float32(m.largeur), -float32(m.hauteur))
	rl.DrawTextureRec(m.cible.Texture, src, rl.NewVector2(0, 0), rl.White)
	rl.EndShaderMode()
}

func (m *mirage) fermer() {
	if m.largeur > 0 {
		rl.UnloadRenderTexture(m.cible)
	}
	rl.UnloadShader(m.shader)
}

// amplitudeMirage : le mirage ne se voit qu'à fort grossissement ; celui
// du sol chaud, ou celui que fait au-dessus du canon chaud l'air qui monte.
func (e *etat) amplitudeMirage() float32 {
	f := math.Max(e.p.Conditions.Mirage(), e.p.MirageCanon())
	if !e.lunette || f < 0.02 {
		return 0
	}
	return float32(f * 0.0035 * math.Min(1, e.grossissement/12))
}

// touffe : une touffe d'herbe sèche le long du pas de tir.
type touffe struct {
	pied   vec
	brins  int
	taille float64
	phase  float64
}

// semerHerbes pose des touffes le long des lignes de tir, plus serrées
// près du tireur et au pied des plaques, là où on les regarde.
func semerHerbes(p *jeu.Partie) []touffe {
	alea := rand.New(rand.NewPCG(3, uint64(len(p.Lieu))))
	var t []touffe
	poser := func(x, z float64) {
		for _, b := range p.Blocs {
			if x > b.Min.X-1 && x < b.Max.X+1 && z > b.Min.Z-1 && z < b.Max.Z+1 {
				return
			}
		}
		t = append(t, touffe{
			pied:   vec{X: x, Y: p.Relief.Hauteur(x, z), Z: z},
			brins:  4 + alea.IntN(4),
			taille: 0.3 + 0.4*alea.Float64(),
			phase:  alea.Float64() * 2 * math.Pi,
		})
	}
	for _, c := range p.Cibles {
		for range 14 {
			poser(c.Pied.X+(alea.Float64()*2-1)*6, c.Pied.Z+(alea.Float64()*2-1)*6)
		}
		// Quelques-unes en chemin, de part et d'autre de la ligne de visée.
		for range 10 {
			f := alea.Float64()
			x := p.Oeil.X + (c.Pied.X-p.Oeil.X)*f
			z := p.Oeil.Z + (c.Pied.Z-p.Oeil.Z)*f + (alea.Float64()*2-1)*8
			poser(x, z)
		}
	}
	for range 40 {
		poser(p.Oeil.X+2+alea.Float64()*25, p.Oeil.Z+(alea.Float64()*2-1)*12)
	}
	return t
}

// dessinerHerbes : chaque brin se couche dans le sens du vent, d'autant plus
// qu'il est fort, et bat avec les rafales.
func dessinerHerbes(p *jeu.Partie, herbes []touffe) {
	vent := p.VentActuel()
	v := vent.Norme()
	sens := vec{}
	if v > 0.01 {
		sens = vent.Mul(1 / v)
	}
	couleur := rl.NewColor(178, 160, 104, 255)
	if p.Paysage == jeu.Foret {
		couleur = rl.NewColor(112, 122, 70, 255)
	}
	if p.Conditions.Neige {
		couleur = rl.NewColor(150, 136, 100, 255) // tiges sèches qui dépassent de la neige
	}
	cote := vec{X: -sens.Z, Z: sens.X}
	for _, t := range herbes {
		for k := range t.brins {
			a := float64(k)*2.4 + t.phase
			base := t.pied.Add(vec{X: 0.08 * math.Cos(a), Z: 0.08 * math.Sin(a)})
			// Inclinaison : jusqu'à 70° par vent fort, et un battement.
			bat := 0.25 * math.Sin(p.Temps*(3+v)+t.phase+float64(k))
			incl := math.Min(1.2, v/9) * (1 + bat)
			h := t.taille * (0.8 + 0.1*float64(k%3))
			pointe := base.Add(haut.Mul(h * math.Cos(incl))).Add(sens.Mul(h * math.Sin(incl)))
			l := cote.Mul(0.015)
			if v < 0.01 {
				l = vec{X: 0.015}
			}
			rl.DrawTriangle3D(v3(base.Sub(l)), v3(base.Add(l)), v3(pointe), couleur)
			rl.DrawTriangle3D(v3(base.Add(l)), v3(base.Sub(l)), v3(pointe), couleur)
		}
	}
}

// bouffee : un peu de poussière soulevée par le vent, qui file et s'efface.
type bouffee struct {
	pos   vec
	debut float64
}

// souffler fait naître et avancer les bouffées de poussière, sur sol sec et
// par vent d'au moins 3 m/s.
func souffler(p *jeu.Partie, b []bouffee, alea *rand.Rand, dt float64) []bouffee {
	vent := p.VentActuel()
	v := vent.Norme()
	sec := p.Conditions.Pluie == jeu.SansPluie && !p.Conditions.Neige && p.Paysage != jeu.Foret
	if sec && v > 3 && len(p.Cibles) > 0 && alea.Float64() < (v-3)*0.6*dt {
		loin := p.Cibles[len(p.Cibles)-1].Pied
		f := alea.Float64()
		x := p.Oeil.X + (loin.X-p.Oeil.X)*f
		z := (alea.Float64()*2 - 1) * 60
		b = append(b, bouffee{pos: vec{X: x, Y: p.Relief.Hauteur(x, z) + 0.3, Z: z}, debut: p.Temps})
	}
	reste := b[:0]
	for _, d := range b {
		if p.Temps-d.debut < 4 {
			d.pos = d.pos.Add(vent.Mul(dt))
			d.pos.Y = math.Max(d.pos.Y, p.Relief.Hauteur(d.pos.X, d.pos.Z)+0.3)
			reste = append(reste, d)
		}
	}
	return reste
}

func dessinerBouffees(p *jeu.Partie, b []bouffee) {
	for _, d := range b {
		age := p.Temps - d.debut
		a := float32(0.35 * math.Sin(math.Pi*age/4))
		for k := range 4 {
			off := vec{X: float64(k%2) * 0.8, Y: 0.3 * float64(k/2), Z: float64(k/2) * 0.7}
			rl.DrawSphere(v3(d.pos.Add(off)), float32(0.6+0.5*age), rl.Fade(rl.NewColor(200, 176, 134, 255), a))
		}
	}
}
