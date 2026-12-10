package rendu

import (
	"encoding/binary"
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const frequence = 44100

// sons : les bruitages, synthétisés au démarrage. Sans carte son, ils sont muets.
type sons struct {
	actifs           bool
	tir, gong, terre rl.Sound
	aJouer           []sonDiffere
}

// sonDiffere : un son qui arrivera plus tard (le son voyage à 340 m/s).
type sonDiffere struct {
	quand  float64
	son    rl.Sound
	volume float32
}

func chargerSons() *sons {
	rl.InitAudioDevice()
	s := &sons{actifs: rl.IsAudioDeviceReady()}
	if !s.actifs {
		return s
	}
	alea := rand.New(rand.NewPCG(1, 2))
	// Tir de .22 : un claquement sec et court, sans le grondement d'un gros calibre.
	s.tir = synthese(0.25, func(t float64) float64 {
		return (alea.Float64()*2-1)*math.Exp(-t/0.018) + 0.6*math.Sin(2*math.Pi*140*t)*math.Exp(-t/0.04)
	})
	// Gong d'une plaque en acier : quelques partiels qui s'éteignent lentement.
	s.gong = synthese(1.8, func(t float64) float64 {
		return 0.5*math.Sin(2*math.Pi*930*t)*math.Exp(-t/0.9) +
			0.3*math.Sin(2*math.Pi*2390*t)*math.Exp(-t/0.45) +
			0.2*math.Sin(2*math.Pi*4170*t)*math.Exp(-t/0.2)
	})
	// Balle dans la terre : un choc sourd.
	prec := 0.0
	s.terre = synthese(0.15, func(t float64) float64 {
		prec += 0.15 * ((alea.Float64()*2 - 1) - prec) // bruit adouci
		return 3 * prec * math.Exp(-t/0.03)
	})
	return s
}

// synthese fabrique un son mono 16 bits à partir d'une fonction du temps.
func synthese(duree float64, f func(t float64) float64) rl.Sound {
	n := int(duree * frequence)
	data := make([]byte, 2*n)
	for i := range n {
		v := math.Max(-1, math.Min(1, f(float64(i)/frequence)))
		binary.LittleEndian.PutUint16(data[2*i:], uint16(int16(v*28000)))
	}
	return rl.LoadSoundFromWave(rl.NewWave(uint32(n), frequence, 16, 1, data))
}

// jouer lance un son tout de suite.
func (s *sons) jouer(son rl.Sound, volume float32) {
	if s.actifs {
		rl.SetSoundVolume(son, volume)
		rl.PlaySound(son)
	}
}

// plusTard programme un son.
func (s *sons) plusTard(quand float64, son rl.Sound, volume float32) {
	if s.actifs {
		s.aJouer = append(s.aJouer, sonDiffere{quand, son, volume})
	}
}

// avancer joue les sons arrivés.
func (s *sons) avancer(maintenant float64) {
	reste := s.aJouer[:0]
	for _, d := range s.aJouer {
		if d.quand <= maintenant {
			s.jouer(d.son, d.volume)
		} else {
			reste = append(reste, d)
		}
	}
	s.aJouer = reste
}

func (s *sons) fermer() {
	if s.actifs {
		rl.CloseAudioDevice()
	}
}
