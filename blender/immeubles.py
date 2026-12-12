"""Les bâtiments de la ville : maisons basses en pisé, petits immeubles,
barres et tours de béton de l'époque soviétique, et la tour du tireur.

    blender -b --factory-startup -P blender/immeubles.py -- dossier [dossier_apercus]

Les dimensions sont celles de jeu.TypesImmeubles (internal/jeu/immeubles.go),
qu'un test compare aux modèles : la balle bute sur la boîte qu'on voit.
Chaque type a deux teintes (immeuble-1.glb à immeuble-12.glb, et leurs
versions « -neige ») ; la tour du tireur est tour-1.glb. L'origine est au
sol, au centre ; les fondations descendent à 2 m sous terre.

Les fenêtres sont de vraies ouvertures, la vitre en retrait : au loin, la
profondeur ne départagerait pas une vitre peinte à quelques centimètres
d'un mur plein, qui scintillerait."""

import math
import os
import random
import sys

import bmesh
from mathutils import Vector

sys.path.insert(0, os.path.dirname(__file__))
import commun as c  # noqa: E402

# (nom, longueur en x, largeur en y, étages, style) : comme jeu.TypesImmeubles.
TYPES = [
    ("maison basse", 12, 10, 1, "pise"),
    ("maison à étage", 14, 12, 2, "pise"),
    ("petit immeuble", 20, 12, 3, "enduit"),
    ("barre", 36, 12, 5, "panneaux"),
    ("immeuble", 18, 18, 6, "panneaux"),
    ("tour", 16, 16, 10, "enduit"),
]
TOUR = ("tour du tireur", 20, 20, 20, "tour")
ETAGE = 3.0

TEINTES = {
    "pise": [(0.56, 0.45, 0.33), (0.62, 0.52, 0.38)],
    "enduit": [(0.66, 0.60, 0.48), (0.64, 0.54, 0.48)],
    "panneaux": [(0.58, 0.57, 0.54), (0.63, 0.60, 0.50)],
    "tour": [(0.60, 0.59, 0.56)],
}
VITRES = [(0.10, 0.13, 0.16), (0.14, 0.17, 0.20), (0.08, 0.10, 0.12)]
VOLETS = [(0.20, 0.34, 0.45), (0.30, 0.42, 0.34), (0.40, 0.30, 0.20)]
PORTE = (0.30, 0.20, 0.12)
SOUBASSEMENT = (0.36, 0.34, 0.31)
METAL = (0.45, 0.46, 0.47)
HAUT = Vector((0, 0, 1))


class Chantier:
    """Accumule des faces, une couleur par objet, chacune orientée vers
    l'extérieur voulu."""

    def __init__(self):
        self.parts = {}

    def bm(self, couleur):
        if couleur not in self.parts:
            self.parts[couleur] = bmesh.new()
        return self.parts[couleur]

    def quad(self, couleur, pts, normale):
        b = self.bm(couleur)
        vs = [b.verts.new(p) for p in pts]
        n = (pts[1] - pts[0]).cross(pts[2] - pts[0])
        if n.dot(normale) < 0:
            vs.reverse()
        b.faces.new(vs)

    def boite(self, couleur, mini, maxi):
        x0, y0, z0 = mini
        x1, y1, z1 = maxi
        P = Vector
        self.quad(couleur, [P((x1, y0, z0)), P((x1, y1, z0)), P((x1, y1, z1)), P((x1, y0, z1))], Vector((1, 0, 0)))
        self.quad(couleur, [P((x0, y0, z0)), P((x0, y1, z0)), P((x0, y1, z1)), P((x0, y0, z1))], Vector((-1, 0, 0)))
        self.quad(couleur, [P((x0, y1, z0)), P((x1, y1, z0)), P((x1, y1, z1)), P((x0, y1, z1))], Vector((0, 1, 0)))
        self.quad(couleur, [P((x0, y0, z0)), P((x1, y0, z0)), P((x1, y0, z1)), P((x0, y0, z1))], Vector((0, -1, 0)))
        self.quad(couleur, [P((x0, y0, z1)), P((x1, y0, z1)), P((x1, y1, z1)), P((x0, y1, z1))], HAUT)
        self.quad(couleur, [P((x0, y0, z0)), P((x1, y0, z0)), P((x1, y1, z0)), P((x0, y1, z0))], -HAUT)

    def finir(self):
        for i, (couleur, b) in enumerate(sorted(self.parts.items())):
            ob = c.objet(f"part{i}", b)
            ob["couleur"] = couleur
            ob["trame"] = 0.05
            ob["enneigeable"] = True
            ob["coulures"] = 2.0  # sous les appuis, les balcons, les corniches


def facade(ch, centre, n, longueur, etages, style, mur, porte, balcons):
    """Une façade : n est la normale vers l'extérieur, centre le pied de la
    façade au milieu. Bandeaux, trumeaux, et des ouvertures dont la vitre
    (ou le volet) est en retrait de 18 cm."""
    u = HAUT.cross(n)

    def P(s, h, d=0.0):
        return centre + u * s + HAUT * h - n * d

    def rect(couleur, s0, s1, h0, h1):
        if s1 - s0 > 1e-6 and h1 - h0 > 1e-6:
            ch.quad(couleur, [P(s0, h0), P(s1, h0), P(s1, h1), P(s0, h1)], n)

    L = longueur
    rect(SOUBASSEMENT, -L / 2, L / 2, -2, 0.4)
    petites = style == "pise"
    modules = max(1, int(L / (3.6 if petites else 3.2)))
    w = L / modules
    larg = min(1.0 if petites else 1.4, w * 0.5)
    prof = 0.18
    for f in range(etages):
        z0 = f * ETAGE
        bas, haut = (0.4 if f == 0 else z0), z0 + ETAGE
        for i in range(modules):
            m0, m1 = -L / 2 + w * i, -L / 2 + w * (i + 1)
            sc = (m0 + m1) / 2
            s0, s1 = sc - larg / 2, sc + larg / 2
            h0, h1 = z0 + (1.0 if petites else 0.9), z0 + (2.1 if petites else 2.3)
            fond = random.choice(VITRES) if random.random() > 0.2 else random.choice(VOLETS)
            if f == 0 and porte == i:
                s0, s1, h0, fond = sc - 0.6, sc + 0.6, bas, PORTE
            # Le mur du module, en quatre morceaux autour de l'ouverture.
            rect(mur, m0, s0, bas, haut)
            rect(mur, s1, m1, bas, haut)
            rect(mur, s0, s1, bas, h0)
            rect(mur, s0, s1, h1, haut)
            # L'ouverture : les tableaux, l'appui, le linteau, et le fond.
            ch.quad(mur, [P(s0, h0), P(s0, h0, prof), P(s0, h1, prof), P(s0, h1)], u)
            ch.quad(mur, [P(s1, h0), P(s1, h0, prof), P(s1, h1, prof), P(s1, h1)], -u)
            ch.quad(mur, [P(s0, h0), P(s1, h0), P(s1, h0, prof), P(s0, h0, prof)], HAUT)
            ch.quad(mur, [P(s0, h1), P(s1, h1), P(s1, h1, prof), P(s0, h1, prof)], -HAUT)
            ch.quad(fond, [P(s0, h0, prof), P(s1, h0, prof), P(s1, h1, prof), P(s0, h1, prof)], n)
            # L'appui en tôle, qui déborde du mur : la pluie y coule.
            if fond != PORTE:
                a, b = P(s0 - 0.05, h0 - 0.04, -0.07), P(s1 + 0.05, h0 + 0.01, 0.02)
                ch.boite(METAL, [min(a[k], b[k]) for k in range(3)], [max(a[k], b[k]) for k in range(3)])
            # Balcon de béton, un module sur deux, à partir du premier étage.
            if balcons and f > 0 and i % 2 == 0:
                a, b = P(sc - 1.0, z0 - 0.15, -1.1), P(sc + 1.0, z0, 0)
                ch.boite(mur, [min(a[k], b[k]) for k in range(3)], [max(a[k], b[k]) for k in range(3)])
                a, b = P(sc - 1.0, z0, -1.1), P(sc + 1.0, z0 + 1.0, -1.02)
                ch.boite(c.teinte(mur, 0.9), [min(a[k], b[k]) for k in range(3)], [max(a[k], b[k]) for k in range(3)])


def batiment(lx, ly, etages, style, mur, graine, ouvert_nord=False):
    random.seed(graine)
    ch = Chantier()
    H = etages * ETAGE
    barre = style == "panneaux"
    for n, longueur, demi in ((Vector((1, 0, 0)), ly, lx / 2), (Vector((-1, 0, 0)), ly, lx / 2),
                              (Vector((0, 1, 0)), lx, ly / 2), (Vector((0, -1, 0)), lx, ly / 2)):
        porte = random.randrange(max(1, int(longueur / 3.2))) if n.x < 0 or n.y < 0 else -1
        balcons = barre and abs(n.y) > 0.5
        facade(ch, n * demi, n, longueur, etages, style, mur, porte, balcons)
    # Le toit et son acrotère ; la tour du tireur reste ouverte au nord.
    toit = c.teinte(mur, 0.8)
    ch.quad(toit, [Vector((-lx / 2, -ly / 2, H)), Vector((lx / 2, -ly / 2, H)), Vector((lx / 2, ly / 2, H)),
                   Vector((-lx / 2, ly / 2, H))], HAUT)
    e, h = 0.25, (0.6 if style == "tour" else 0.45)
    if not ouvert_nord:
        ch.boite(mur, (lx / 2 - e, -ly / 2, H), (lx / 2, ly / 2, H + h))
    ch.boite(mur, (-lx / 2, -ly / 2, H), (-lx / 2 + e, ly / 2, H + h))
    ch.boite(mur, (-lx / 2 + e, -ly / 2, H), (lx / 2 - (0 if ouvert_nord else e), -ly / 2 + e, H + h))
    ch.boite(mur, (-lx / 2 + e, ly / 2 - e, H), (lx / 2 - (0 if ouvert_nord else e), ly / 2, H + h))
    ch.finir()
    # Sur le toit : cage d'escalier, réservoirs d'eau, parabole.
    if etages >= 3:
        cx, cy = -lx / 2 + 3.5, ly / 2 - 3.2
        c.pave("cage", (cx, cy, H + 1.3), (3.2, 2.6, 2.6), c.teinte(mur, 0.95))["enneigeable"] = True
    if etages >= 2:
        for k in range(1 + etages // 4):
            x = -lx / 2 + 2 + k * 2.2
            y = -ly / 2 + 2
            t = c.cylindre(f"reservoir{k}", (x, y, H), (x, y, H + 1.4), 0.7, METAL, 12)
            t["enneigeable"] = True
            t["brillant"] = 0.3
    if style != "pise" and random.random() < 0.8:
        x, y = lx / 2 - 2.5, -ly / 2 + 2
        c.cylindre("mat", (x, y, H), (x, y, H + 1.0), 0.03, METAL, 6)
        c.cylindre("parabole", (x - 0.1, y, H + 1.0), (x + 0.15, y, H + 1.35), 0.02, (0.85, 0.85, 0.82), 14,
                   rayon_b=0.45)["enneigeable"] = True


args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
if not args:
    sys.exit("usage : blender -b --factory-startup -P blender/immeubles.py -- dossier [dossier_apercus]")


def faire(nom, lx, ly, etages, style, mur, graine, neige, ouvert_nord=False):
    c.scene_vide()
    batiment(lx, ly, etages, style, mur, graine, ouvert_nord)
    vue = None
    if len(args) > 1 and not neige:
        d = max(lx, ly, etages * ETAGE)
        vue = (os.path.join(args[1], nom + ".png"), Vector((d * 1.1, -d * 1.3, d * 0.7)),
               Vector((0, 0, etages * ETAGE / 2)))
    c.exporter(os.path.join(args[0], nom + ".glb"), vue=vue, neige=neige)


k = 1
for i, (_, lx, ly, etages, style) in enumerate(TYPES):
    for v, mur in enumerate(TEINTES[style]):
        for neige in (False, True):
            faire(f"immeuble-{k}" + ("-neige" if neige else ""), lx, ly, etages, style, mur, 100 + 10 * i + v, neige)
        k += 1
_, lx, ly, etages, style = TOUR
for neige in (False, True):
    faire("tour-1" + ("-neige" if neige else ""), lx, ly, etages, style, TEINTES["tour"][0], 999, neige, ouvert_nord=True)
