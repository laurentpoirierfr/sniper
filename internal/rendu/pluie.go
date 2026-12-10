package rendu

import (
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/jeu"
)

// Le brouillard : chaque fragment se mélange à la couleur de l'air selon sa
// distance à l'œil, f = 1 − exp(−3 d / visibilité), soit 95 % à la
// visibilité. La profondeur est gl_Position.w, la distance le long de l'axe
// de visée, qui ne dépend pas du grossissement. Le même programme sert au
// relief (shader du matériau) et aux objets dessinés directement.
const vsBrouillard = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec4 vertexColor;
uniform mat4 mvp;
out vec2 fragTexCoord;
out vec4 fragColor;
out float profondeur;
void main() {
	fragTexCoord = vertexTexCoord;
	fragColor = vertexColor;
	gl_Position = mvp * vec4(vertexPosition, 1.0);
	profondeur = gl_Position.w;
}`

const fsBrouillard = `#version 330
in vec2 fragTexCoord;
in vec4 fragColor;
in float profondeur;
uniform sampler2D texture0;
uniform vec4 colDiffuse;
uniform vec3 couleurAir;
uniform float densite;
uniform float lumiere;
out vec4 finalColor;
void main() {
	vec4 c = texture(texture0, fragTexCoord) * colDiffuse * fragColor;
	float f = clamp(1.0 - exp(-densite * profondeur), 0.0, 1.0);
	finalColor = vec4(mix(c.rgb * lumiere, couleurAir, f), c.a);
}`

// air : le shader de brouillard et l'éclairage du temps qu'il fait.
// air : le brouillard, pour les modèles ordinaires et pour les modèles
// dessinés en nombre.
type air struct {
	programme
	instances programme
}

type programme struct {
	shader                             rl.Shader
	locCouleur, locDensite, locLumiere int32
}

// vsInstances : le même brouillard pour les modèles dessinés en nombre
// (les cèdres) : chaque exemplaire a sa propre matrice de placement.
const vsInstances = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec4 vertexColor;
in mat4 instanceTransform;
uniform mat4 mvp;
out vec2 fragTexCoord;
out vec4 fragColor;
out float profondeur;
void main() {
	fragTexCoord = vertexTexCoord;
	fragColor = vertexColor;
	gl_Position = mvp * instanceTransform * vec4(vertexPosition, 1.0);
	profondeur = gl_Position.w;
}`

func chargerAir() air {
	prog := func(vs string) programme {
		sh := rl.LoadShaderFromMemory(vs, fsBrouillard)
		rl.SetShaderValue(sh, rl.GetShaderLocation(sh, "colDiffuse"), []float32{1, 1, 1, 1}, rl.ShaderUniformVec4)
		return programme{sh, rl.GetShaderLocation(sh, "couleurAir"), rl.GetShaderLocation(sh, "densite"), rl.GetShaderLocation(sh, "lumiere")}
	}
	a := air{programme: prog(vsBrouillard), instances: prog(vsInstances)}
	a.instances.shader.UpdateLocation(rl.ShaderLocMatrixModel, rl.GetShaderLocationAttrib(a.instances.shader, "instanceTransform"))
	return a
}

func (a air) fermer() {
	rl.UnloadShader(a.shader)
	rl.UnloadShader(a.instances.shader)
}

// ciel renvoie les couleurs du ciel (haut, horizon) ; l'horizon est aussi la
// couleur de l'air lointain.
func ciel(pl jeu.Pluie) (haut, horizon rl.Color) {
	if pl <= jeu.SansPluie {
		return rl.NewColor(96, 148, 200, 255), brume
	}
	t := float64(pl) / float64(jeu.Averse)
	return melange(rl.NewColor(128, 140, 154, 255), rl.NewColor(92, 98, 106, 255), t),
		melange(rl.NewColor(172, 178, 184, 255), rl.NewColor(138, 142, 146, 255), t)
}

// lumierePluie : la lumière baisse sous les nuages.
func lumierePluie(pl jeu.Pluie) float32 {
	return []float32{1, 0.86, 0.74, 0.62}[max(0, min(int(pl), 3))]
}

// percer règle le brouillard à f fois sa densité, pour ce qui sera dessiné
// ensuite : la peinture vive des plaques perce mieux la brume que le
// décor. Les dessins déjà en attente sont envoyés d'abord, avec l'ancienne
// densité. f = 1 rétablit le brouillard.
func (a air) percer(pl jeu.Pluie, f float64) {
	rl.DrawRenderBatchActive()
	rl.SetShaderValue(a.shader, a.locDensite, []float32{float32(f * 3 / pl.VisibiliteM())}, rl.ShaderUniformFloat)
}

// regler met à jour le brouillard pour la pluie donnée.
func (a air) regler(pl jeu.Pluie) {
	_, horizon := ciel(pl)
	c := []float32{float32(horizon.R) / 255, float32(horizon.G) / 255, float32(horizon.B) / 255}
	for _, p := range []programme{a.programme, a.instances} {
		rl.SetShaderValue(p.shader, p.locCouleur, c, rl.ShaderUniformVec3)
		rl.SetShaderValue(p.shader, p.locDensite, []float32{float32(3 / pl.VisibiliteM())}, rl.ShaderUniformFloat)
		rl.SetShaderValue(p.shader, p.locLumiere, []float32{lumierePluie(pl)}, rl.ShaderUniformFloat)
	}
}

// goutte : une traînée de pluie à l'écran, en fractions de l'écran.
type goutte struct{ x, y, longueur, vitesse float32 }

// tacheLentille : une goutte posée sur l'objectif de la lunette, floue.
type tacheLentille struct {
	x, y, r float32 // par rapport au centre de la lunette, en fraction du rayon
	age     float64
	duree   float64
}

// averse : les gouttes qui tombent et celles posées sur la lentille.
type averse struct {
	gouttes []goutte
	taches  []tacheLentille
	alea    *rand.Rand
}

func nouvelleAverse(pl jeu.Pluie) *averse {
	a := &averse{alea: rand.New(rand.NewPCG(7, uint64(pl)))}
	n := []int{0, 140, 380, 800}[max(0, min(int(pl), 3))]
	for range n {
		a.gouttes = append(a.gouttes, a.nouvelle(a.alea.Float32()))
	}
	return a
}

func (a *averse) nouvelle(y float32) goutte {
	return goutte{
		x: a.alea.Float32()*1.4 - 0.2, y: y,
		longueur: 0.02 + 0.05*a.alea.Float32(),
		vitesse:  1.3 + 1.2*a.alea.Float32(),
	}
}

// penteVent : inclinaison des traînées, le vent de travers rapporté à la
// vitesse de chute des gouttes (environ 7 m/s).
func penteVent(p *jeu.Partie, cam rl.Camera3D) float32 {
	avant := vec{X: float64(cam.Target.X - cam.Position.X), Y: float64(cam.Target.Y - cam.Position.Y), Z: float64(cam.Target.Z - cam.Position.Z)}
	droite := avant.Vectoriel(haut)
	if n := droite.Norme(); n > 0 {
		droite = droite.Mul(1 / n)
	}
	return float32(math.Max(-1.5, math.Min(1.5, p.VentActuel().Dot(droite)/7)))
}

// dessiner fait tomber la pluie de dt secondes et la dessine sur l'écran.
// Dans la lunette, les gouttes proches sont floues : peu de traînées, mais
// des taches qui coulent sur l'objectif.
//
// Quand il neige, les flocons tombent cinq fois moins vite, flottent de
// côté et se dessinent comme de petits disques.
func (a *averse) dessiner(pl jeu.Pluie, neige bool, dt float64, pente float32, lunette bool) {
	if pl <= jeu.SansPluie {
		return
	}
	if neige {
		a.flocons(dt, pente, lunette)
		return
	}
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	d := float32(dt)
	couleur := rl.NewColor(214, 220, 228, 255)
	pas := 1
	epaisseur, opacite := float32(1.2), float32(0.32)
	if lunette {
		pas, epaisseur, opacite = 4, 3, 0.12 // gouttes hors de la mise au point
	}
	for i := range a.gouttes {
		g := &a.gouttes[i]
		g.y += g.vitesse * d
		g.x += g.vitesse * d * pente * h / w
		if g.y > 1.1 || g.x < -0.3 || g.x > 1.3 {
			*g = a.nouvelle(-0.1 * a.alea.Float32())
			g.x -= 0.3 * pente // le vent les rabat : elles naissent en amont
		}
		if i%pas != 0 {
			continue
		}
		x, y := g.x*w, g.y*h
		l := g.longueur * h
		dx := l * pente
		rl.DrawLineEx(rl.NewVector2(x, y), rl.NewVector2(x-dx, y-l), epaisseur, rl.Fade(couleur, opacite))
	}
	if !lunette {
		return
	}
	// Taches sur l'objectif : elles apparaissent, coulent et sèchent.
	frequence := []float64{0, 0.6, 2, 5}[max(0, min(int(pl), 3))]
	if a.alea.Float64() < frequence*dt {
		ang, r := a.alea.Float64()*2*math.Pi, math.Sqrt(a.alea.Float64())*0.9
		a.taches = append(a.taches, tacheLentille{
			x: float32(r * math.Cos(ang)), y: float32(r * math.Sin(ang)),
			r: 0.03 + 0.06*a.alea.Float32(), duree: 3 + 5*a.alea.Float64(),
		})
	}
	reste := a.taches[:0]
	cx, cy, rayon := w/2, h/2, h/2*0.97
	for _, t := range a.taches {
		t.age += dt
		t.y += float32(0.012 * dt)
		if t.age > t.duree {
			continue
		}
		reste = append(reste, t)
		f := float32(math.Min(1, (t.duree-t.age)/1.5))
		c := rl.NewVector2(cx+t.x*rayon, cy+t.y*rayon)
		for k := float32(4); k >= 1; k-- {
			rl.DrawCircleV(c, t.r*rayon*k/4, rl.Fade(rl.NewColor(228, 232, 236, 255), 0.06*f))
		}
		rl.DrawCircleLinesV(c, t.r*rayon, rl.Fade(rl.NewColor(60, 64, 70, 255), 0.18*f))
	}
	a.taches = reste
}

// flocons fait tomber et dessine la neige.
func (a *averse) flocons(dt float64, pente float32, lunette bool) {
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	d := float32(dt)
	t := float32(rl.GetTime())
	blanc := rl.NewColor(246, 248, 252, 255)
	taille, opacite, pas := float32(1), float32(0.85), 1
	if lunette {
		taille, opacite, pas = 3.5, 0.35, 3 // flocons proches, flous
	}
	for i := range a.gouttes {
		g := &a.gouttes[i]
		v := g.vitesse * 0.18
		g.y += v * d
		g.x += v*d*pente*1.6*h/w + 0.02*d*float32(math.Sin(float64(t*1.3+float32(i))))
		if g.y > 1.05 || g.x < -0.3 || g.x > 1.3 {
			*g = a.nouvelle(-0.05 * a.alea.Float32())
			g.x -= 0.3 * pente
		}
		if i%pas != 0 {
			continue
		}
		r := taille * (1 + 2.5*g.longueur/0.07)
		rl.DrawCircleV(rl.NewVector2(g.x*w, g.y*h), r, rl.Fade(blanc, opacite))
	}
}
