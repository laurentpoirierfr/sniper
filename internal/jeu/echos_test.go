package jeu

import (
	"math"
	"testing"
)

// Chaque stand renvoie des échos : celui du sol presque aussitôt, et ceux
// des parois ou des immeubles ensuite. Du haut de la tour, le toit est
// sous les pieds ; la forêt réverbère.
func TestEchos(t *testing.T) {
	for _, s := range Stands {
		p := ouvrir(t, s.ID, OptionsStand{})
		l := p.Echos()
		if len(l.Reflets) < 2 {
			t.Errorf("%s : %d reflets", s.ID, len(l.Reflets))
			continue
		}
		if l.Reflets[0].Retard > 0.05 {
			t.Errorf("%s : premier écho à %.3f s", s.ID, l.Reflets[0].Retard)
		}
		for _, r := range l.Reflets {
			if r.Retard <= 0 || r.Retard > 2*1500/300 || r.Gain <= 0 || r.Gain > 0.8 || r.Sourd < 0 || r.Sourd > 1 {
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
