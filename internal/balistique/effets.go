package balistique

import "math"

// omegaTerre : la vitesse de rotation de la Terre, en rad/s (jour sidéral).
const omegaTerre = 7.2921159e-5

// Effets : ce qui dévie encore la balle, en plus de la pesanteur, de l'air
// et du vent. La valeur nulle n'en met aucun.
type Effets struct {
	// Gyro : la dérive gyroscopique. La balle, qui tourne sur elle-même,
	// garde son axe un peu au-dessus de sa trajectoire qui s'incurve : l'air
	// la pousse du côté où elle tourne. Elle s'écarte de Gyro·t^1,83 m
	// (t, en s, depuis le départ), à droite pour un canon rayé à droite
	// (Gyro < 0 : à gauche).
	Gyro float64
	// Terre : le vecteur rotation de la Terre, en rad/s, dans le repère de
	// la balle. Dans ce repère qui tourne, la balle subit l'accélération de
	// Coriolis, −2 Terre × v.
	Terre Vec3
}

// RotationTerre renvoie le vecteur rotation de la Terre, à la latitude
// donnée (en degrés, + au nord), dans le repère du monde (X nord, Y haut,
// Z est).
func RotationTerre(latitudeDeg float64) Vec3 {
	phi := latitudeDeg * math.Pi / 180
	return Vec3{omegaTerre * math.Cos(phi), omegaTerre * math.Sin(phi), 0}
}

// VersTireur convertit un vecteur du repère du monde dans celui d'un tireur
// qui regarde vers azimutDeg : l'inverse de VersMonde.
func VersTireur(monde Vec3, azimutDeg float64) Vec3 {
	devant := Direction(azimutDeg)
	droite := Vec3{-devant.Z, 0, devant.X}
	return Vec3{monde.Dot(devant), monde.Y, monde.Dot(droite)}
}

// LongueurBalle estime la longueur d'une balle, en m, d'après sa masse et
// son diamètre : du plomb chemisé (10,4 g/cm³) qui remplit 68 % du
// cylindre de même diamètre, ogive et culot compris. Une balle de 175 gr
// en 7,62 mm mesure ainsi 33 mm (31 en vrai), une de 300 gr en .338, 47 mm
// (43 en vrai).
func LongueurBalle(p Projectile) float64 {
	aire := math.Pi * p.DiametreM * p.DiametreM / 4
	return p.MasseKg / (10400 * 0.68 * aire)
}

// Stabilite renvoie le facteur de stabilité gyroscopique de la balle
// (formule de Miller), de longueur longueurM, pour un canon au pas de
// rayure donné (en m par tour), corrigé de la vitesse et de la densité de
// l'air : au-dessous de 1, la balle bascule ; au-dessus de 1,4, elle est
// stable.
func Stabilite(p Projectile, longueurM, pasRayureM float64, atmo Atmosphere) float64 {
	const pouce, grain = 0.0254, 0.06479891e-3
	d := p.DiametreM / pouce
	m := p.MasseKg / grain
	l := longueurM / p.DiametreM
	t := pasRayureM / p.DiametreM
	sg := 30 * m / (t * t * d * d * d * l * (1 + l*l))
	sg *= math.Cbrt(p.VitesseMS / 0.3048 / 2800)
	return sg * Standard().Densite() / atmo.Densite()
}

// CoeffGyro renvoie le coefficient Gyro des Effets pour un facteur de
// stabilité sg (formule de Litz : 1,25 (SG + 1,2) t^1,83 pouces). La
// formule ne vaut que pour une balle stable : sg est borné entre 1 et 5.
func CoeffGyro(sg float64) float64 {
	sg = math.Max(1, math.Min(5, sg))
	return 1.25 * (sg + 1.2) * 0.0254
}

// AvecEffets ajoute à la balle la dérive gyroscopique et la rotation de la
// Terre (dans le repère de la balle).
func (b *Balle) AvecEffets(e Effets) { b.effets = e }
