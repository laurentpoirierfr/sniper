package rendu

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Vitrine montre un modèle seul, de près, avec le shader du jeu : pour
// juger son grain et ses couleurs. La souris le fait tourner (bouton
// gauche), la molette approche, G montre ou cache le grain. capture : une
// image PNG enregistrée, puis la fenêtre se ferme ; azimut, site en degrés
// et distance en m (0 : de quoi voir tout le modèle) placent la caméra,
// regard : la fraction de la hauteur du modèle regardée ; sansGrain : le
// modèle tel qu'il était avant le grain, pour comparer.
func Vitrine(nom, capture string, azimut, site, distance, regard float64, sansGrain bool) error {
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagMsaa4xHint)
	rl.InitWindow(1280, 720, "Vitrine : "+nom)
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)
	a := chargerAir()
	defer a.fermer()
	gris := rl.NewColor(150, 156, 162, 255)
	rl.SetShaderValue(a.shader, a.locCouleur, []float32{0.59, 0.61, 0.64}, rl.ShaderUniformVec3)
	rl.SetShaderValue(a.shader, a.locDensite, []float32{0}, rl.ShaderUniformFloat)
	rl.SetShaderValue(a.shader, a.locLumiere, []float32{1}, rl.ShaderUniformFloat)
	locSansGrain := rl.GetShaderLocation(a.shader, "sansGrain")
	m := chargerModele(nom+".glb", a.shader)
	if m == nil {
		return fmt.Errorf("modèle %q introuvable", nom)
	}
	defer rl.UnloadModel(*m)
	b := rl.GetModelBoundingBox(*m)
	taille := rl.Vector3Subtract(b.Max, b.Min)
	centre := rl.Vector3Add(b.Min, rl.Vector3Scale(taille, 0.5))
	centre.Y = b.Min.Y + taille.Y*float32(regard)
	if distance <= 0 {
		distance = 1.3 * float64(rl.Vector3Length(taille))
	}
	for image := 0; !rl.WindowShouldClose(); image++ {
		if rl.IsMouseButtonDown(rl.MouseLeftButton) {
			d := rl.GetMouseDelta()
			azimut -= float64(d.X) * 0.4
			site = math.Max(-80, math.Min(80, site+float64(d.Y)*0.4))
		}
		distance *= math.Pow(0.9, float64(rl.GetMouseWheelMove()))
		if rl.IsKeyPressed(rl.KeyG) {
			sansGrain = !sansGrain
		}
		v := float32(0)
		if sansGrain {
			v = 1
		}
		rl.SetShaderValue(a.shader, locSansGrain, []float32{v}, rl.ShaderUniformFloat)
		az, si := azimut*math.Pi/180, site*math.Pi/180
		cam := rl.Camera3D{
			Position: rl.Vector3Add(centre, rl.Vector3{
				X: float32(distance * math.Cos(si) * math.Cos(az)), Y: float32(distance * math.Sin(si)), Z: float32(distance * math.Cos(si) * math.Sin(az))}),
			Target: centre, Up: rl.Vector3{Y: 1}, Fovy: 40, Projection: rl.CameraPerspective,
		}
		rl.BeginDrawing()
		rl.ClearBackground(gris)
		rl.BeginMode3D(cam)
		ivp := rl.MatrixInvert(rl.MatrixMultiply(rl.GetCameraMatrix(cam), rl.MatrixPerspective(float32(cam.Fovy*math.Pi/180), float32(rl.GetScreenWidth())/float32(rl.GetScreenHeight()), 0.01, 1000)))
		rl.SetShaderValueMatrix(a.shader, a.locInverse, ivp)
		rl.DrawModel(*m, rl.Vector3{}, 1, rl.White)
		rl.EndMode3D()
		etat := "grain"
		if sansGrain {
			etat = "sans grain"
		}
		rl.DrawText(fmt.Sprintf("%s · %s · %.1f m · souris : tourner · molette : approcher · G : grain", nom, etat, distance), 12, 12, 20, rl.Black)
		rl.EndDrawing()
		if capture != "" && image == 5 {
			rl.TakeScreenshot(capture)
			return nil
		}
	}
	return nil
}
