"""La végétation au sol et les cailloux : touffes d'herbe, buissons de la
steppe, genévriers, et plaques de cailloux.

    blender -b --factory-startup -P blender/vegetation.py -- dossier [dossier_apercus]

Chaque espèce a plusieurs variantes, sèche et enneigée (« -neige ») :
touffe-seche-N et touffe-verte-N (0,5 m de haut), buisson-sec-N et
buisson-vert-N (1 m de large), genevrier-N (2 m de haut), cailloux-N (une
plaque de 2 m). L'origine est au pied ; le jeu met chaque plante à sa
taille. Ils sont dessinés par centaines : peu de faces chacun."""

import math
import os
import random
import sys

import bmesh
from mathutils import Vector, noise

sys.path.insert(0, os.path.dirname(__file__))
import commun as c  # noqa: E402

HERBE_SECHE = (0.60, 0.52, 0.31)
HERBE_VERTE = (0.27, 0.36, 0.14)
BUISSON_SEC = (0.34, 0.35, 0.23)
BUISSON_VERT = (0.16, 0.26, 0.11)
GENEVRIER = (0.12, 0.19, 0.15)
BOIS = (0.26, 0.20, 0.15)
PIERRE = (0.42, 0.38, 0.33)


def touffe(graine, couleur):
    """Une touffe d'herbe : des brins effilés qui s'écartent du centre en
    se courbant. Chaque brin a deux faces, dos à dos : le jeu ne dessine
    que le côté qui le regarde."""
    random.seed(graine)
    for k in range(11):
        a = k * 2.39996 + random.uniform(-0.3, 0.3)
        d = Vector((math.cos(a), math.sin(a), 0))
        cote = Vector((-d.y, d.x, 0))
        h = random.uniform(0.3, 0.5)
        ecart = random.uniform(0.15, 0.45)
        larg = random.uniform(0.014, 0.024)
        pied = d * random.uniform(0.0, 0.06)
        pts = []
        for s in range(3):
            t = s / 2
            # Le brin monte puis se courbe vers l'extérieur.
            p = pied + d * (ecart * h * t * t) + Vector((0, 0, h * math.sin(t * math.pi / 2.2)))
            pts.append((p, larg * (1 - t)))
        bm = bmesh.new()
        for sens in (1, -1):
            g = [bm.verts.new(p - cote * w) for p, w in pts]
            dr = [bm.verts.new(p + cote * w) for p, w in pts]
            for s in range(2):
                f = [g[s], dr[s], dr[s + 1], g[s + 1]]
                if s == 1:
                    f = [g[s], dr[s], g[s + 1]]
                bm.faces.new(f if sens > 0 else list(reversed(f)))
        ob = c.objet(f"brin{k}", bm)
        ob["couleur"] = c.teinte(couleur, random.uniform(0.8, 1.15))


def motte(nom, centre, rayons, couleur, graine, u=8, v=5, bosse=0.3):
    """Une boule bosselée, de peu de faces : feuillage ou caillou."""
    bm = bmesh.new()
    centre, rayons = Vector(centre), Vector(rayons)
    decal = Vector((graine * 1.7, graine * 2.3, graine * 0.9))

    def point(dx, dy, dz):
        q = Vector((dx, dy, dz))
        f = 1 + bosse * noise.noise(q * 1.8 + decal)
        return centre + Vector((q.x * rayons.x, q.y * rayons.y, q.z * rayons.z)) * f

    bas = bm.verts.new(point(0, 0, -1))
    haut = bm.verts.new(point(0, 0, 1))
    rangs = []
    for j in range(1, v):
        t = math.pi * j / v - math.pi / 2
        rangs.append([bm.verts.new(point(math.cos(t) * math.cos(2 * math.pi * (i + 0.5 * (j % 2)) / u),
                                         math.cos(t) * math.sin(2 * math.pi * (i + 0.5 * (j % 2)) / u),
                                         math.sin(t))) for i in range(u)])
    for i in range(u):
        k = (i + 1) % u
        bm.faces.new((bas, rangs[0][k], rangs[0][i]))
        for a, b in zip(rangs, rangs[1:]):
            bm.faces.new((a[i], a[k], b[k], b[i]))
        bm.faces.new((haut, rangs[-1][i], rangs[-1][k]))
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    ob = c.objet(nom, bm)
    ob["couleur"] = couleur
    return ob


def buisson(graine, couleur):
    """Un buisson de la steppe : des mottes de feuillage serrées, plus
    hautes au centre, sur quelques tiges ligneuses."""
    random.seed(graine)
    n = random.randint(11, 14)
    for k in range(n):
        a = k * 2.39996 + random.uniform(-0.4, 0.4)
        r = 0.4 * math.sqrt(k / n)
        x, y = r * math.cos(a), r * math.sin(a)
        z = 0.48 - r * 0.7 + random.uniform(-0.06, 0.08)
        rr = random.uniform(0.12, 0.19)
        ob = motte(f"motte{k}", (x, y, z), (rr, rr, rr * 0.85), c.teinte(couleur, random.uniform(0.75, 1.2)),
                   graine * 10 + k, u=6, v=4, bosse=0.5)
        ob["trame"] = 0.2
        ob["enneigeable"] = True
    for k in range(3):
        a = k * 2.1 + random.uniform(0, 1)
        c.cylindre(f"tige{k}", (0, 0, 0), (0.18 * math.cos(a), 0.18 * math.sin(a), 0.3), 0.025, BOIS, 4)


def genevrier(graine):
    """Un genévrier de montagne : un tronc tors, et un houppier de mottes
    sombres en cône irrégulier, plus large en bas."""
    random.seed(graine)
    pench = Vector((random.uniform(-0.15, 0.15), random.uniform(-0.15, 0.15), 0))
    c.cylindre("tronc", (0, 0, 0), Vector((0, 0, 0.8)) + pench * 0.5, 0.08, BOIS, 6, rayon_b=0.05)
    k = 0
    for etage in range(5):
        t = etage / 4
        z = 0.45 + t * 1.3
        r = 0.7 * (1 - t * 0.75)
        for i in range(max(1, 5 - etage)):
            a = i * 2.39996 + etage + random.uniform(-0.3, 0.3)
            d = r * random.uniform(0.3, 0.8)
            x, y = d * math.cos(a), d * math.sin(a)
            rr = random.uniform(0.25, 0.38) * (1 - t * 0.4)
            ob = motte(f"houppier{k}", Vector((x, y, z)) + pench * t, (rr, rr, rr * 1.1),
                       c.teinte(GENEVRIER, random.uniform(0.85, 1.15)), graine * 20 + k, bosse=0.35)
            ob["trame"] = 0.22
            ob["enneigeable"] = True
            k += 1


def cailloux(graine):
    """Une plaque de cailloux : des pierres plates, à demi enterrées."""
    random.seed(graine)
    for k in range(random.randint(9, 14)):
        a, r = random.uniform(0, 2 * math.pi), 0.9 * math.sqrt(random.random())
        t = random.uniform(0.05, 0.18)
        ob = motte(f"caillou{k}", (r * math.cos(a), r * math.sin(a), t * 0.15),
                   (t * random.uniform(1, 1.6), t, t * random.uniform(0.45, 0.7)),
                   c.teinte(PIERRE, random.uniform(0.75, 1.2)), graine * 30 + k, u=5, v=3, bosse=0.35)
        ob["trame"] = 0.12
        ob["enneigeable"] = True


args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
if not args:
    sys.exit("usage : blender -b --factory-startup -P blender/vegetation.py -- dossier [dossier_apercus]")

ESPECES = [
    ("touffe-seche", 3, lambda g: touffe(g, HERBE_SECHE), 0.25, 0.5),
    ("touffe-verte", 3, lambda g: touffe(g, HERBE_VERTE), 0.25, 0.5),
    ("buisson-sec", 3, lambda g: buisson(g, BUISSON_SEC), 0.5, 0.8),
    ("buisson-vert", 3, lambda g: buisson(g, BUISSON_VERT), 0.5, 0.8),
    ("genevrier", 2, genevrier, 1.0, 2.0),
    ("cailloux", 3, cailloux, 0.15, 1.5),
]
for nom, variantes, faire, ombre, vue_d in ESPECES:
    for v in range(1, variantes + 1):
        for neige in (False, True):
            c.scene_vide(v)
            faire(v)
            vue = None
            if len(args) > 1 and not neige:
                vue = (os.path.join(args[1], f"{nom}-{v}.png"), Vector((vue_d * 1.6, -vue_d * 2.0, vue_d * 1.1)),
                       Vector((0, 0, vue_d * 0.3)))
            c.exporter(os.path.join(args[0], f"{nom}-{v}" + ("-neige" if neige else "") + ".glb"),
                       ombre_sol=ombre, vue=vue, neige=neige)
