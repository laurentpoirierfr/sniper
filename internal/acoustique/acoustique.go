// Package acoustique calcule le son d'un coup de feu tel que l'entend le
// tireur : la détonation, propre à chaque cartouche, puis ses échos sur ce
// qui l'entoure. Il ne dépend que de la bibliothèque standard : le rendu
// joue les échantillons qu'il produit.
//
// La détonation est l'onde de choc des gaz qui sortent du canon. Sa forme
// est l'onde de Friedlander, une surpression brève suivie d'une dépression ;
// sa durée suit la racine cubique de l'énergie (loi de similitude de
// Sachs), si bien qu'un gros calibre gronde plus grave et plus longtemps
// qu'un petit, qui claque. Viennent ensuite le souffle des gaz, un bruit qui
// s'éteint, et le grondement grave qui roule. Une balle plus rapide que le
// son y ajoute son claquement, une onde en N très brève ; une balle lente
// tirée avec un silencieux ne laisse qu'un souffle étouffé et le bruit de
// la culasse.
package acoustique

import (
	"math"
	"math/rand/v2"
	"sort"
)

// Tir : ce qui fait le son d'un coup.
type Tir struct {
	MasseG     float64 // masse de la balle
	VitesseMS  float64 // vitesse à la bouche
	Silencieux bool
	VitesseSon float64 // m/s, selon la température
}

// Energie renvoie l'énergie de la balle à la bouche, en joules.
func (t Tir) Energie() float64 { return 0.5 * t.MasseG / 1000 * t.VitesseMS * t.VitesseMS }

// Supersonique : la balle claque si elle va plus vite que le son.
func (t Tir) Supersonique() bool { return t.VitesseMS > 1.02*t.VitesseSon }

// Volume renvoie le volume du coup entre 0 et 1, selon l'échelle des
// décibels : de 0,4 pour une .22 LR à 1 pour une 12,7 mm ; un silencieux
// en retire les deux tiers.
func (t Tir) Volume() float64 {
	v := 0.4 + 0.6*math.Log(t.Energie()/140)/math.Log(18000.0/140)
	v = math.Max(0.25, math.Min(1, v))
	if t.Silencieux {
		v *= 0.35
	}
	return v
}

// Reflet : un écho, renvoyé par une paroi ou un immeuble.
type Reflet struct {
	Retard float64 // s, aller et retour
	Gain   float64 // par rapport au son direct
	Sourd  float64 // 0 : intact, 1 : les aigus absorbés par la distance
}

// Lieu : ce qui renvoie le son autour du tireur.
type Lieu struct {
	Reflets []Reflet
	// Diffus : la réverbération d'une forêt, où chaque tronc renvoie un
	// peu de son (0 : aucune, 1 : forte).
	Diffus float64
}

// Detonation renvoie les échantillons du coup, entre −1 et 1, à la
// fréquence donnée, échos compris. Le même tir dans le même lieu donne
// toujours le même son.
func Detonation(t Tir, l Lieu, frequence int) []float64 {
	alea := rand.New(rand.NewPCG(uint64(t.MasseG*1000), uint64(t.VitesseMS)))
	direct := coup(t, frequence, alea)

	// Le son dure au plus 4 s ; un écho qui n'aurait pas le temps de
	// s'éteindre est laissé de côté plutôt que coupé net.
	const maxi = 3.5
	queue := float64(len(direct)) / float64(frequence)
	duree := queue
	var reflets []Reflet
	for _, r := range l.Reflets {
		if r.Retard+math.Min(queue, 0.5) <= maxi {
			reflets = append(reflets, r)
			duree = math.Max(duree, r.Retard+queue)
		}
	}
	if l.Diffus > 0 {
		duree = math.Max(duree, 1.6)
	}
	sortie := make([]float64, int(math.Min(maxi, duree)*float64(frequence)))
	copy(sortie, direct)

	// Les échos. Une pente d'éboulis ou une façade ne renvoie pas une copie
	// exacte du coup, comme un miroir : elle le diffuse. Chaque écho est
	// donc un bruit qui lui est propre, qui suit l'enveloppe du coup, étalée
	// et adoucie d'autant plus qu'il a voyagé loin (l'air absorbe les
	// aigus). Des copies exactes, superposées, sonneraient métallique.
	enveloppe := enveloppe(direct)
	for _, r := range reflets {
		d := int(r.Retard * float64(frequence))
		etale := math.Exp(-1 / ((0.03 + 0.15*r.Sourd) * float64(frequence)))
		a := 0.25*(1-r.Sourd) + 0.03 // le filtre : plus sourd de loin
		norme := math.Sqrt((2 - a) / a)
		env, bruit := 0.0, 0.0
		for i := 0; d+i < len(sortie); i++ {
			cible := 0.0
			if i < len(enveloppe) {
				cible = enveloppe[i]
			}
			env = math.Max(cible, env*etale)
			if env < 1e-5 && i >= len(enveloppe) {
				break
			}
			bruit += a * ((alea.Float64()*2 - 1) - bruit)
			sortie[d+i] += r.Gain * 0.2 * env * bruit * norme
		}
	}
	// La forêt : une traîne de bruit sourd qui s'éteint en une seconde.
	if l.Diffus > 0 {
		e := 0.0
		for i := range sortie {
			ts := float64(i) / float64(frequence)
			e += 0.05 * ((alea.Float64()*2 - 1) - e)
			sortie[i] += l.Diffus * 0.15 * e * lisse(0, 0.03, ts) * math.Exp(-ts/0.3)
		}
	}
	// Un fondu sur les 50 dernières millisecondes : rien ne s'arrête net.
	for i := range sortie {
		if r := float64(len(sortie)-i) / float64(frequence); r < 0.05 {
			sortie[i] *= r / 0.05
		}
	}
	normaliser(sortie)
	return sortie
}

// coup : le son direct, avant tout écho.
func coup(t Tir, frequence int, alea *rand.Rand) []float64 {
	k := math.Cbrt(t.Energie() / 1000) // échelle de Sachs
	tau := 0.00045 * k                 // durée de la surpression
	tauGaz := 0.012 * k                // souffle des gaz
	tauGrond := 0.08 * k               // grondement
	amp, gaz, grond, clair := 1.0, 0.55, 0.7, 0.5
	if t.Silencieux {
		// Le silencieux retient les gaz : plus de choc, un souffle étouffé.
		amp, gaz, grond, clair, tau, tauGaz = 0.25, 0.8, 0.25, 0.08, tau*3, tauGaz*1.5
	}
	n := int((6*tauGrond + 0.08) * float64(frequence))
	s := make([]float64, n)
	bruit, grave := 0.0, 0.0
	for i := range s {
		ts := float64(i) / float64(frequence)
		// L'onde de Friedlander : surpression, puis dépression.
		v := amp * (1 - ts/tau) * math.Exp(-ts/tau)
		// Le souffle : un bruit, plus ou moins clair, qui s'éteint.
		bruit += clair * ((alea.Float64()*2 - 1) - bruit)
		v += gaz * bruit * math.Exp(-ts/tauGaz)
		// Le grondement : un bruit très grave, qui roule plus longtemps.
		grave += 0.004 / math.Max(0.5, k) * ((alea.Float64()*2 - 1) - grave)
		v += grond * 12 * grave * lisse(0, 0.004, ts) * math.Exp(-ts/tauGrond)
		s[i] = v
	}
	if t.Supersonique() {
		// L'onde en N de la balle : une montée brusque, une descente
		// linéaire, une remontée brusque, en un quart de milliseconde.
		T := 0.00025
		for i := range s {
			ts := float64(i) / float64(frequence)
			if ts > T {
				break
			}
			s[i] += 0.6 * (1 - 2*ts/T)
		}
	}
	if t.Silencieux {
		// La culasse qui recule et revient : deux chocs métalliques.
		for _, c := range []struct{ debut, amp float64 }{{0.010, 0.5}, {0.045, 0.35}} {
			for i := range s {
				ts := float64(i)/float64(frequence) - c.debut
				if ts < 0 {
					continue
				}
				e := math.Exp(-ts / 0.006)
				if e < 1e-4 {
					break
				}
				s[i] += c.amp * e * (0.6*math.Sin(2*math.Pi*2100*ts) + 0.4*math.Sin(2*math.Pi*3430*ts) + 0.5*(alea.Float64()*2-1)*math.Exp(-ts/0.001))
			}
		}
	}
	return s
}

// enveloppe suit l'amplitude du son : elle monte avec lui et retombe en
// quelques millisecondes.
func enveloppe(s []float64) []float64 {
	r := make([]float64, len(s))
	v := 0.0
	for i, x := range s {
		v = math.Max(math.Abs(x), v*0.9985)
		r[i] = v
	}
	return r
}

// normaliser ramène la crête à 1.
func normaliser(s []float64) {
	m := 0.0
	for _, v := range s {
		m = math.Max(m, math.Abs(v))
	}
	if m > 0 {
		for i := range s {
			s[i] /= m
		}
	}
}

func lisse(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

// Garder renvoie les n reflets les plus forts, du plus proche au plus
// lointain, en fondant ceux qui arrivent ensemble (à 20 ms près).
func Garder(reflets []Reflet, n int) []Reflet {
	sort.Slice(reflets, func(i, j int) bool { return reflets[i].Retard < reflets[j].Retard })
	var fondus []Reflet
	for _, r := range reflets {
		if k := len(fondus) - 1; k >= 0 && r.Retard-fondus[k].Retard < 0.02 {
			f := &fondus[k]
			g := f.Gain + r.Gain
			f.Sourd = (f.Sourd*f.Gain + r.Sourd*r.Gain) / g
			f.Gain = math.Min(0.15, g)
			continue
		}
		fondus = append(fondus, r)
	}
	sort.SliceStable(fondus, func(i, j int) bool { return fondus[i].Gain > fondus[j].Gain })
	if len(fondus) > n {
		fondus = fondus[:n]
	}
	sort.Slice(fondus, func(i, j int) bool { return fondus[i].Retard < fondus[j].Retard })
	return fondus
}
