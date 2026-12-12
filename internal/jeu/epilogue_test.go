package jeu

import (
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

// L'épilogue, pour chacune des fins du chapitre 6 : l'autre épaule montre
// Youssef ou son fusil ; les trois choses à regarder se voient du poste ;
// les regarder dans la lunette réussit la mission, et tirer la fait
// échouer.
func TestEpilogue(t *testing.T) {
	for _, fin := range []string{FinTir, FinBaisse} {
		o := OptionsStand{Mission: "epilogue", SansTremblement: true, Fins: map[string]string{"chapitre6": fin}}
		p := ouvrir(t, "col-hiver", o)
		m := p.Mission
		if !p.Conditions.NeigeQuiTombe() || len(p.Cibles) != 0 || len(m.Objectifs) != 3 {
			t.Fatalf("%s : neige %v, %d cibles, %d objectifs", fin, p.Conditions.NeigeQuiTombe(), len(p.Cibles), len(m.Objectifs))
		}
		modeles := map[string]int{}
		for _, ob := range p.Objets {
			modeles[ob.Modele]++
		}
		if modeles["camion"] != 3 || (modeles["homme"] == 1) != (fin == FinBaisse) || (modeles["arme"] == 1) != (fin == FinTir) {
			t.Fatalf("%s : %v", fin, modeles)
		}
		for k, ob := range m.Objectifs {
			q := ob.Observe.Point
			for s := 1; s < 100; s++ {
				r := p.Oeil.Add(q.Sub(p.Oeil).Mul(float64(s) / 100))
				if r.Y < p.Relief.Hauteur(r.X, r.Z)+0.1 {
					t.Fatalf("%s : « %s » caché par le relief", fin, ob.Texte)
				}
			}
			pt := balistique.PointageVers(p.Oeil, q)
			p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
			p.Observer(2.1, true)
			if !m.Objectifs[k].Fait {
				t.Fatalf("%s : « %s » pas vu", fin, ob.Texte)
			}
		}
		if m.Etat != Reussie {
			t.Fatalf("%s : état %v", fin, m.Etat)
		}
		var dites []string
		for r, ok := m.Repliquer(); ok; r, ok = m.Repliquer() {
			dites = append(dites, r.Texte)
		}
		t.Logf("%s : %d répliques, la deuxième vue : %q", fin, len(dites), dites[2])

		p = ouvrir(t, "col-hiver", o)
		if !p.Tirer() || p.Mission.Etat != Echouee {
			t.Fatalf("%s : tirer ne fait pas échouer (%v)", fin, p.Mission.Etat)
		}
	}
}
