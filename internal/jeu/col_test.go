package jeu

import (
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

// Le col : deux cibles matérielles près de Youssef, visibles, dans le
// .338 ; trois zones de vent, le couloir plus fort que le poste.
func TestCol(t *testing.T) {
	p := ouvrir(t, "col", OptionsStand{SansTremblement: true})
	if len(p.Cibles) != 2 || len(p.Zones) != 3 || p.Calibre.ID != "338lm" || !p.Conditions.Neige || len(p.Reflets) != 1 {
		t.Fatalf("%d cibles, %d zones, %s, neige %v, %d reflets", len(p.Cibles), len(p.Zones), p.Calibre.ID, p.Conditions.Neige, len(p.Reflets))
	}
	if p.Zones[1].Vent.VitesseMS <= 2*p.Zones[0].Vent.VitesseMS {
		t.Fatalf("le couloir (%.1f m/s) ne souffle pas plus que le poste (%.1f m/s)", p.Zones[1].Vent.VitesseMS, p.Zones[0].Vent.VitesseMS)
	}
	for i, c := range p.Cibles {
		t.Logf("%s : %.0f m", c.Nom, c.Distance)
		if !c.Materiel() || c.Distance < 700 || c.Distance > 900 {
			t.Fatalf("%s : %.0f m", c.Nom, c.Distance)
		}
		if q := cachee(p, i); q != "" {
			t.Fatalf("%s cachée par %s", c.Nom, q)
		}
	}
}

// Le dernier tir est juste : une balle qui manque le fusil de côté, de 15
// à 40 cm, passe au-dessus de Youssef ; aucune ne le touche.
func TestColYoussefHorsDeLigne(t *testing.T) {
	p := ouvrir(t, "col", OptionsStand{SansTremblement: true, SansVent: true})
	var y Objet
	for _, o := range p.Objets {
		if o.Modele == "couche" {
			y = o
		}
	}
	f := p.Cibles[1].Plaque.Centre
	droite := vec{X: -f.Sub(p.Oeil).Z, Z: f.Sub(p.Oeil).X}
	droite = droite.Mul(1 / droite.Norme())
	for _, d := range []float64{-0.4, -0.25, -0.15, 0.15, 0.25, 0.4} {
		for _, h := range []float64{0, 0.15} {
			q := f.Add(droite.Mul(d)).Add(vec{Y: h})
			loin := p.Oeil.Add(q.Sub(p.Oeil).Mul(1.05))
			if _, ok := y.Boite.Traverse(p.Oeil, loin); ok {
				t.Fatalf("à %+.2f m de côté, %+.2f m en hauteur, la ligne touche Youssef", d, h)
			}
		}
	}
}

// Les deux fins : en tirant le fusil, ou en baissant le sien ; et la riposte.
func TestLEcho(t *testing.T) {
	for _, baisser := range []bool{false, true} {
		p := ouvrir(t, "col", OptionsStand{Mission: "chapitre6", SansTremblement: true, SansVent: true})
		m := p.Mission
		if len(m.Objectifs) != 3 || len(m.ObjetsInterdits) != 1 || !m.Choix {
			t.Fatalf("%d objectifs, %d objets interdits", len(m.Objectifs), len(m.ObjetsInterdits))
		}
		// Repérer : dans la lunette, deux secondes sur lui.
		ob := m.Objectifs[0].Observe
		pt := balistique.PointageVers(p.Oeil, ob.Point)
		p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
		p.Observer(1, false)
		p.Observer(1.5, true)
		if m.Objectifs[0].Fait {
			t.Fatal("repéré trop tôt, ou à l'œil nu")
		}
		p.Observer(0.6, true)
		if !m.Objectifs[0].Fait {
			t.Fatal("pas repéré")
		}
		if m.Baisser() {
			t.Fatal("baissé avant le choix")
		}
		// La radio : le choix s'ouvre ; la riposte arrive.
		if err := p.Viser(0); err != nil {
			t.Fatal(err)
		}
		cs, _ := p.Conseiller()
		p.Appliquer(cs.Reglage)
		if imp, _ := tirerSur(t, p, 0); imp.Cible != 0 {
			t.Fatalf("radio manquée : %+v", p.Carnet[len(p.Carnet)-1])
		}
		riposte := false
		for range 300 {
			p.Avancer(1.0/60, 1)
			if imp, ok := p.Riposte(); ok {
				riposte = true
				if d := imp.Pos.Sub(p.Oeil).Norme(); d > 2 {
					t.Fatalf("riposte à %.1f m du poste", d)
				}
			}
		}
		if !riposte || !m.ChoixOuvert() || m.Etat != EnCours {
			t.Fatalf("riposte %v, choix %v, état %v", riposte, m.ChoixOuvert(), m.Etat)
		}
		if baisser {
			if !m.Baisser() || m.Etat != Reussie || m.Fin != FinBaisse {
				t.Fatalf("baisser : état %v, fin %q", m.Etat, m.Fin)
			}
			continue
		}
		if err := p.Viser(1); err != nil {
			t.Fatal(err)
		}
		cs, _ = p.Conseiller()
		p.Appliquer(cs.Reglage)
		if imp, _ := tirerSur(t, p, 1); imp.Cible != 1 {
			t.Fatalf("fusil manqué : %+v", p.Carnet[len(p.Carnet)-1])
		}
		if m.Etat != Reussie || m.Fin != FinTir {
			t.Fatalf("tir : état %v, fin %q, %s", m.Etat, m.Fin, m.Raison)
		}
	}
}

// Plus de cartouches quand le choix est ouvert : c'est baisser le fusil.
func TestLEchoSansCartouches(t *testing.T) {
	p := ouvrir(t, "col", OptionsStand{Mission: "chapitre6", SansTremblement: true, SansVent: true})
	m := p.Mission
	m.Objectifs[0].Fait = true
	m.Objectifs[1].Fait = true
	m.suite(1)
	if !m.ChoixOuvert() {
		t.Fatal("choix fermé")
	}
	p.AzimutDeg, p.SiteDeg = 90, 10 // dans le vide, loin de lui
	for m.Etat == EnCours && m.Restantes() > 0 {
		if !p.Tirer() {
			t.Fatal("tir refusé")
		}
		for range 600 {
			if _, ok := p.Avancer(1.0/60, 1); ok {
				break
			}
		}
	}
	if m.Etat != Reussie || m.Fin != FinBaisse {
		t.Fatalf("état %v, fin %q", m.Etat, m.Fin)
	}
}
