package rendu

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/illustrations"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
)

// Nombre de pans autour de l'axe, et pans par rayure du canon.
const (
	pansBalle = 64
	rayures   = 4
)

// modeleBalle construit la balle d'un calibre en vraie grandeur : un solide
// de révolution sur le profil de l'écran de choix, pointe vers +X, culot à
// l'origine. L'éclairage du soleil est cuit dans les couleurs des sommets,
// avec les empreintes des rayures sur la partie cylindrique.
func modeleBalle(c *munitions.Calibre) (rl.Model, bool) {
	_, profil, err := illustrations.ProfilCartouche(c)
	if err != nil || len(profil) < 2 {
		return rl.Model{}, false
	}
	// Le profil ne montre que la partie de la balle qui dépasse de l'étui :
	// la balle entière mesure environ 3,6 calibres. Les balles de fusil ont
	// un culot en dépouille (boat tail) ; la .22 LR a un culot plat.
	rb := c.DiametreMM / 2
	longueur := math.Max(profil[len(profil)-1].X-profil[0].X, 3.6*c.DiametreMM)
	x0 := profil[len(profil)-1].X - longueur
	var mm []illustrations.Point
	if c.ID == "22lr" {
		mm = append(mm, illustrations.Point{X: x0, R: 0}, illustrations.Point{X: x0, R: rb})
	} else {
		dep := 0.6 * c.DiametreMM
		mm = append(mm, illustrations.Point{X: x0, R: 0}, illustrations.Point{X: x0, R: 0.8 * rb},
			illustrations.Point{X: x0 + dep, R: rb})
	}
	mm = append(mm, profil[1:]...)
	cylindre := (profil[1].X - x0) / 1000 // fin de la partie cylindrique, depuis le culot
	var pts []illustrations.Point
	for _, q := range mm {
		pts = append(pts, illustrations.Point{X: (q.X - x0) / 1000, R: q.R / 1000})
	}
	pts = append(pts, illustrations.Point{X: pts[len(pts)-1].X, R: 0})
	debutCylindre := pts[len(pts)-len(profil)-1].X

	cuivre := rl.NewColor(196, 120, 62, 255)
	if c.ID == "22lr" {
		cuivre = rl.NewColor(128, 128, 136, 255) // balle de plomb nu
	}
	empreinte := rl.NewColor(150, 86, 44, 255)
	plomb := rl.NewColor(110, 110, 118, 255) // le culot laisse voir le plomb
	var sommets, normales []float32
	var couleurs []uint8
	var indices []uint16
	n := len(pts)
	for k := range pansBalle + 1 {
		a := 2 * math.Pi * float64(k) / pansBalle
		ca, sa := math.Cos(a), math.Sin(a)
		for i, q := range pts {
			sommets = append(sommets, float32(q.X), float32(q.R*ca), float32(q.R*sa))
			// Normale du profil : perpendiculaire au segment voisin.
			j0, j1 := max(i-1, 0), min(i+1, n-1)
			dx, dr := pts[j1].X-pts[j0].X, pts[j1].R-pts[j0].R
			nx, nr := -dr, dx
			switch i {
			case 0: // centre du culot
				nx, nr = -1, 0
			case n - 1: // pointe
				nx, nr = 1, 0
			}
			l := math.Hypot(nx, nr)
			nx, nr = nx/l, nr/l
			norm := vec{X: nx, Y: nr * ca, Z: nr * sa}
			normales = append(normales, float32(norm.X), float32(norm.Y), float32(norm.Z))
			c := cuivre
			switch {
			case i == 0 || (i == 1 && q.R == 0):
				c = plomb
			case q.X > debutCylindre+0.0005 && q.X < cylindre-0.0005 && k%(pansBalle/rayures) < 2:
				c = empreinte
			}
			lum := 0.45 + 0.75*math.Max(0, norm.Dot(soleil))
			// Reflet du métal, vu à peu près de derrière.
			lum += 0.35 * math.Pow(math.Max(0, norm.Dot(soleil.Add(vec{X: -1}).Mul(0.5))), 12)
			couleurs = append(couleurs,
				uint8(math.Min(255, float64(c.R)*lum)), uint8(math.Min(255, float64(c.G)*lum)),
				uint8(math.Min(255, float64(c.B)*lum)), 255)
		}
	}
	for k := range pansBalle {
		for i := range n - 1 {
			a, b := uint16(k*n+i), uint16((k+1)*n+i)
			// Sens direct vu de l'extérieur : les faces arrière sont éliminées.
			indices = append(indices, a, b, a+1, b, b+1, a+1)
		}
	}
	epingles.Pin(&sommets[0])
	epingles.Pin(&normales[0])
	epingles.Pin(&couleurs[0])
	epingles.Pin(&indices[0])
	mesh := rl.Mesh{
		VertexCount: int32(len(sommets) / 3), TriangleCount: int32(len(indices) / 3),
		Vertices: &sommets[0], Normals: &normales[0], Colors: &couleurs[0], Indices: &indices[0],
	}
	epingles.Pin(&mesh)
	rl.UploadMesh(&mesh, false)
	return rl.LoadModelFromMesh(mesh), true
}

// orienter renvoie l'axe et l'angle (en degrés) qui amènent +X sur la direction v.
func orienter(v vec) (rl.Vector3, float32) {
	x := vec{X: 1}
	axe := x.Vectoriel(v)
	s := axe.Norme()
	if s < 1e-9 {
		if v.X >= 0 {
			return rl.NewVector3(0, 1, 0), 0
		}
		return rl.NewVector3(0, 1, 0), 180
	}
	return v3(axe.Mul(1 / s)), float32(math.Atan2(s, x.Dot(v)) * 180 / math.Pi)
}
