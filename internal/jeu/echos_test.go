package jeu

import (
	"math"
	"testing"
)

// Chaque stand renvoie des échos, des parois ou des immeubles, assez
// faibles pour ne pas couvrir le coup ; la forêt réverbère.
func TestEchos(t *testing.T) {
	for _, s := range Stands {
		p := ouvrir(t, s.ID, OptionsStand{})
		l := p.Echos()
		if len(l.Reflets) < 2 || len(l.Reflets) > 8 {
			t.Errorf("%s : %d reflets", s.ID, len(l.Reflets))
			continue
		}
		for _, r := range l.Reflets {
			if r.Retard <= 0 || r.Retard > 2*1500/300 || r.Gain <= 0 || r.Gain > 0.15 || r.Sourd < 0 || r.Sourd > 1 {
				t.Errorf("%s : %+v", s.ID, r)
			}
		}
		if (p.Paysage == Foret) != (l.Diffus > 0) {
			t.Errorf("%s : réverbération %.1f", s.ID, l.Diffus)
		}
		t.Logf("%s : %d reflets, de %.3f à %.2f s", s.ID, len(l.Reflets), l.Reflets[0].Retard, l.Reflets[len(l.Reflets)-1].Retard)
	}
	// La VSS est silencieuse, la Dragounov non.
	p := ouvrir(t, "vallee", OptionsStand{Calibre: "9x39"})
	if !p.TirSonore().Silencieux {
		t.Error("9×39 sans silencieux")
	}
	if p = ouvrir(t, "vallee", OptionsStand{Calibre: "762x54r"}); p.TirSonore().Silencieux || math.Abs(p.TirSonore().VitesseSon-p.Atmo.VitesseSon()) > 1e-9 {
		t.Error("7,62×54R")
	}
}
