"""Les fusils, vus par le tireur : un par lunette du catalogue, l'arme sur
laquelle cette lunette se monte dans le jeu.

    blender -b --factory-startup -P blender/fusils.py -- dossier [dossier_apercus]

L'origine est l'œil du tireur, qui regarde le long de x : l'axe de la
lunette passe 7,5 cm sous l'œil, l'oculaire est à une dizaine de
centimètres devant lui. Ainsi, à l'épaule, on voit l'oculaire et le haut
du fusil en bas de l'écran, et le canon qui file vers la cible. La droite
du tireur est vers -y. Les formes sont simplifiées : ce sont les
silhouettes et les couleurs de ces armes, pas des plans."""

import os
import sys

from mathutils import Vector

sys.path.insert(0, os.path.dirname(__file__))
import commun as c  # noqa: E402

ZL = -0.075  # axe de la lunette

BRONZE = (0.16, 0.16, 0.17)  # acier bruni
PHOSPHATE = (0.25, 0.25, 0.23)
NOIR = (0.17, 0.17, 0.18)
CAOUTCHOUC = (0.07, 0.07, 0.07)
VERRE = (0.05, 0.08, 0.12)
NOYER = (0.40, 0.22, 0.11)
STRATIFIE = (0.42, 0.19, 0.09)  # bois lamellé-collé rouge du Dragounov
BOULEAU = (0.62, 0.44, 0.25)
TERRE = (0.33, 0.29, 0.22)  # châssis « terre sombre »
OLIVE = (0.21, 0.23, 0.16)


def metal(ob, brillant=0.25):
    ob["brillant"] = brillant
    return ob


def bois(ob, veine=0.08):
    ob["veine"] = veine
    return ob


def lunette(x_oc, tube_r, tube_l, oc_r, oc_l, obj_r, obj_l, couleur=NOIR,
            oeilleton=0.0, pare_soleil=0.0, tourelle_r=None, tourelle_h=0.03,
            parallaxe=False, tourelle_gauche=False):
    """La lunette, de l'oculaire (en x_oc) vers l'objectif."""
    x = x_oc
    if oeilleton:  # œilleton en caoutchouc, vers l'œil
        c.cylindre("oeilleton", (x - oeilleton, 0, ZL), (x, 0, ZL), oc_r * 1.15, CAOUTCHOUC, 20, rayon_b=oc_r * 1.05)
    metal(c.cylindre("lentille", (x, 0, ZL), (x + 0.002, 0, ZL), oc_r * 0.82, VERRE, 20), 0.6)
    metal(c.cylindre("oculaire", (x + 0.001, 0, ZL), (x + oc_l, 0, ZL), oc_r, couleur, 20, rayon_b=oc_r * 0.95))
    metal(c.cylindre("bague", (x + oc_l, 0, ZL), (x + oc_l + 0.02, 0, ZL), oc_r * 0.95, couleur, 20, rayon_b=tube_r))
    x += oc_l + 0.02
    metal(c.cylindre("tube", (x, 0, ZL), (x + tube_l, 0, ZL), tube_r, couleur, 20))
    # Tourelles : hausse dessus, dérive à droite (ou à gauche sur les
    # lunettes russes), parallaxe à gauche.
    xt = x + tube_l * 0.45
    rt = tourelle_r or tube_r * 0.9
    metal(c.cylindre("hausse", (xt, 0, ZL + tube_r * 0.8), (xt, 0, ZL + tube_r + tourelle_h), rt, couleur, 18))
    cote = 1 if tourelle_gauche else -1
    metal(c.cylindre("derive", (xt, cote * tube_r * 0.8, ZL), (xt, cote * (tube_r + tourelle_h), ZL), rt, couleur, 18))
    if parallaxe:
        metal(c.cylindre("parallaxe", (xt, tube_r * 0.8, ZL), (xt, tube_r + tourelle_h * 0.8, ZL), rt * 0.9, couleur, 18))
    x += tube_l
    if obj_r > tube_r * 1.1:  # cloche de l'objectif
        metal(c.cylindre("cloche", (x, 0, ZL), (x + obj_l * 0.4, 0, ZL), tube_r, couleur, 20, rayon_b=obj_r))
        metal(c.cylindre("objectif", (x + obj_l * 0.4, 0, ZL), (x + obj_l, 0, ZL), obj_r, couleur, 20))
    else:
        metal(c.cylindre("objectif", (x, 0, ZL), (x + obj_l, 0, ZL), obj_r, couleur, 20))
    x += obj_l
    if pare_soleil:
        metal(c.cylindre("pare-soleil", (x, 0, ZL), (x + pare_soleil, 0, ZL), obj_r * 1.02, couleur, 20))
        x += pare_soleil
    metal(c.cylindre("verre", (x - 0.004, 0, ZL), (x - 0.003, 0, ZL), obj_r * 0.85, VERRE, 20), 0.6)
    return x


def colliers(xs, tube_r, zb, couleur=NOIR):
    """Les colliers qui tiennent la lunette sur le rail ou la boîte."""
    for x in xs:
        metal(c.cylindre("collier", (x - 0.008, 0, ZL), (x + 0.008, 0, ZL), tube_r * 1.25, couleur, 20))
        c.pave("pied", (x, 0, (ZL - tube_r + zb) / 2), (0.018, tube_r * 1.6, ZL - tube_r - zb + 0.004), couleur)


def levier(x, zb, longueur, couleur=BRONZE, coude=True, boule_r=0.010):
    """Le levier de culasse, à droite."""
    a = Vector((x, -0.014, zb + 0.008))
    b = Vector((x - 0.012, -0.014 - longueur, zb - (0.03 if coude else 0.012)))
    metal(c.cylindre("levier", a, b, 0.0045, couleur, 8))
    metal(c.boule("pommeau", b, boule_r, couleur))


def tactique():
    """La .308 de Lina : châssis en aluminium « terre sombre », canon lourd
    et frein de bouche, lunette 5-25×56 sur rail, bipied replié."""
    zb = ZL - 0.068  # axe du canon
    lunette(0.09, 0.017, 0.2, 0.022, 0.07, 0.033, 0.11, oeilleton=0.0, tourelle_r=0.019,
            tourelle_h=0.035, parallaxe=True)
    colliers((0.22, 0.34), 0.017, zb + 0.034)
    c.pave("rail", (0.16, 0, zb + 0.03), (0.34, 0.022, 0.012), NOIR)
    metal(c.profile("boite", [(-0.06, zb - 0.022, zb + 0.024, 0.017), (0.25, zb - 0.022, zb + 0.024, 0.017)], BRONZE, 0.5))
    levier(0.03, zb, 0.06, NOIR, coude=False, boule_r=0.012)
    c.profile("garde-main", [(0.25, zb - 0.034, zb + 0.026, 0.026), (0.70, zb - 0.032, zb + 0.024, 0.025)], TERRE, 0.42)
    for x in (0.32, 0.40, 0.48, 0.56, 0.64):  # lumières du garde-main
        for s in (-1, 1):
            c.pave("lumiere", (x, s * 0.0262, zb - 0.004), (0.04, 0.002, 0.012), NOIR)
    metal(c.cylindre("canon", (0.25, 0, zb), (1.0, 0, zb), 0.0125, BRONZE, 16, rayon_b=0.0105))
    metal(c.cylindre("frein", (1.0, 0, zb), (1.075, 0, zb), 0.0145, NOIR, 16))
    for x in (1.02, 1.04, 1.06):
        c.pave("event", (x, 0, zb), (0.008, 0.031, 0.012), CAOUTCHOUC)
    for s in (-1, 1):  # bipied replié sous le garde-main
        metal(c.cylindre("bipied", (0.66, s * 0.016, zb - 0.04), (0.42, s * 0.02, zb - 0.045), 0.006, NOIR, 8))
    c.profile("chargeur", [(0.11, zb - 0.11, zb - 0.02, 0.018), (0.19, zb - 0.11, zb - 0.02, 0.018)], NOIR, 0.2)
    c.profile("pontet", [(-0.02, zb - 0.06, zb - 0.02, 0.015), (0.1, zb - 0.05, zb - 0.02, 0.015)], TERRE, 0.3)
    c.profile("poignee", [(-0.03, zb - 0.03, zb - 0.02, 0.016), (-0.09, zb - 0.14, zb - 0.08, 0.016)], TERRE, 0.4)
    c.profile("crosse", [(-0.06, zb - 0.06, zb + 0.01, 0.018), (-0.20, zb - 0.07, zb + 0.035, 0.019),
                         (-0.42, zb - 0.16, zb + 0.035, 0.02)], TERRE, 0.3)
    c.pave("plaque", (-0.43, 0, zb - 0.065), (0.02, 0.042, 0.2), CAOUTCHOUC, biseau=0.004)


def m24():
    """Remington 700 / M24 : crosse synthétique vert olive, canon lourd,
    lunette 10×42 à tube d'un pouce."""
    zb = ZL - 0.048
    lunette(0.09, 0.0127, 0.15, 0.019, 0.07, 0.024, 0.09, tourelle_r=0.013, tourelle_h=0.025)
    colliers((0.19, 0.29), 0.0127, zb + 0.016)
    metal(c.cylindre("boite", (-0.05, 0, zb), (0.24, 0, zb), 0.017, BRONZE, 16))
    levier(0.02, zb, 0.055, BRONZE, coude=False, boule_r=0.011)
    c.profile("fut", [(-0.05, zb - 0.05, zb + 0.005, 0.022), (0.30, zb - 0.045, zb + 0.004, 0.022),
                      (0.66, zb - 0.032, zb + 0.004, 0.019)], OLIVE, 0.45)
    metal(c.cylindre("canon", (0.24, 0, zb), (1.0, 0, zb), 0.0125, BRONZE, 16, rayon_b=0.0095))
    c.profile("crosse", [(-0.05, zb - 0.06, zb + 0.004, 0.02), (-0.16, zb - 0.09, zb - 0.01, 0.017),
                         (-0.24, zb - 0.12, zb + 0.01, 0.02), (-0.44, zb - 0.17, zb + 0.015, 0.021)], OLIVE, 0.45)
    c.pave("plaque", (-0.45, 0, zb - 0.075), (0.02, 0.044, 0.2), CAOUTCHOUC, biseau=0.004)


def svd(court=False):
    """Dragounov : bois lamellé rouge, crosse squelette, garde-main ajouré,
    lunette PSO-1 sur montage latéral. court : la VSS, canon intégré dans
    un gros silencieux."""
    zb = ZL - 0.075
    lunette(0.09, 0.015, 0.2, 0.018, 0.04, 0.018, 0.05, oeilleton=0.045, pare_soleil=0.04,
            tourelle_r=0.017, tourelle_h=0.022, tourelle_gauche=True)
    # Montage latéral, à gauche de la boîte de culasse.
    c.pave("montage", (0.2, 0.024, (ZL + zb) / 2), (0.13, 0.008, ZL - zb), NOIR)
    c.pave("semelle", (0.2, 0.012, ZL - 0.017), (0.11, 0.03, 0.008), NOIR)
    metal(c.profile("boite", [(-0.04, zb - 0.025, zb + 0.022, 0.018), (0.24, zb - 0.025, zb + 0.026, 0.018)], PHOSPHATE, 0.55))
    metal(c.pave("levier", (0.17, -0.024, zb + 0.004), (0.012, 0.016, 0.008), PHOSPHATE))
    metal(c.cylindre("chargeur", (0.165, 0, zb - 0.025), (0.19, 0, zb - 0.125), 0.03, NOIR, 4), 0.1)
    if court:
        metal(c.cylindre("silencieux", (0.24, 0, zb + 0.003), (0.66, 0, zb + 0.003), 0.021, NOIR, 20), 0.15)
        bois(c.profile("garde-main", [(0.24, zb - 0.04, zb - 0.005, 0.022), (0.44, zb - 0.036, zb - 0.008, 0.02)], STRATIFIE))
        fin_crosse = -0.34
    else:
        bois(c.profile("garde-main", [(0.24, zb - 0.026, zb + 0.026, 0.024), (0.5, zb - 0.024, zb + 0.024, 0.022)], STRATIFIE))
        for x in (0.30, 0.36, 0.42):  # lumières de refroidissement
            for s in (-1, 1):
                c.pave("lumiere", (x, s * 0.0222, zb), (0.035, 0.002, 0.01), CAOUTCHOUC)
        metal(c.cylindre("emprunt", (0.24, 0, zb + 0.02), (0.56, 0, zb + 0.02), 0.009, PHOSPHATE, 12))
        metal(c.cylindre("canon", (0.24, 0, zb), (1.02, 0, zb), 0.0105, BRONZE, 16, rayon_b=0.009))
        c.pave("guidon", (0.98, 0, zb + 0.018), (0.02, 0.012, 0.026), BRONZE)
        metal(c.cylindre("cache-flamme", (1.02, 0, zb), (1.09, 0, zb), 0.0115, BRONZE, 16))
        for s in (-1, 1):  # fentes du cache-flamme
            c.pave("fente", (1.065, s * 0.0105, zb), (0.04, 0.003, 0.004), CAOUTCHOUC)
            c.pave("fente", (1.065, 0, zb + s * 0.0105), (0.04, 0.004, 0.003), CAOUTCHOUC)
        fin_crosse = -0.42
    # Crosse squelette : poignée, barre haute (busc), barre basse, talon.
    w = 0.012
    bois(c.profile("poignee", [(-0.03, zb - 0.03, zb - 0.012, w), (-0.1, zb - 0.135, zb - 0.105, w)], STRATIFIE, 0.4))
    bois(c.profile("busc", [(-0.04, zb - 0.025, zb + 0.015, w), (fin_crosse, zb - 0.01, zb + 0.035, w)], STRATIFIE, 0.45))
    bois(c.profile("bas", [(-0.1, zb - 0.135, zb - 0.105, w), (fin_crosse, zb - 0.165, zb - 0.14, w)], STRATIFIE, 0.45))
    c.pave("talon", (fin_crosse - 0.01, 0, zb - 0.065), (0.02, 0.03, 0.21), CAOUTCHOUC, biseau=0.003)


def mosin():
    """Mosin-Nagant 91/30 de tireur d'élite : long fût en bouleau verni,
    deux grenadières, levier coudé, petite lunette PU sur montage latéral."""
    zb = ZL - 0.06
    lunette(0.1, 0.0115, 0.11, 0.0135, 0.03, 0.0125, 0.03, couleur=BRONZE, tourelle_r=0.011,
            tourelle_h=0.016, tourelle_gauche=True)
    c.pave("montage", (0.17, 0.018, (ZL + zb) / 2), (0.1, 0.008, ZL - zb), BRONZE)
    metal(c.cylindre("boite", (-0.03, 0, zb), (0.20, 0, zb), 0.016, BRONZE, 16))
    levier(0.02, zb, 0.05, BRONZE, coude=True)
    c.pave("magasin", (0.12, 0, zb - 0.035), (0.09, 0.026, 0.035), BRONZE)
    bois(c.profile("fut", [(0.0, zb - 0.06, zb + 0.004, 0.021), (0.2, zb - 0.05, zb + 0.005, 0.02),
                           (0.6, zb - 0.026, zb + 0.008, 0.016), (0.93, zb - 0.016, zb + 0.009, 0.013)], NOYER))
    bois(c.profile("garde-main", [(0.2, zb + 0.005, zb + 0.016, 0.012), (0.55, zb + 0.007, zb + 0.016, 0.011)], NOYER, 0.5))
    for x in (0.55, 0.88):
        metal(c.cylindre("grenadiere", (x, 0, zb - 0.004), (x + 0.012, 0, zb - 0.004), 0.019, BRONZE, 16))
    metal(c.cylindre("canon", (0.2, 0, zb), (1.0, 0, zb), 0.0095, BRONZE, 16, rayon_b=0.0075))
    metal(c.cylindre("guidon", (0.975, 0, zb + 0.012), (0.995, 0, zb + 0.012), 0.009, BRONZE, 12))
    bois(c.profile("crosse", [(0.0, zb - 0.06, zb + 0.004, 0.021), (-0.08, zb - 0.05, zb - 0.01, 0.016),
                              (-0.18, zb - 0.085, zb - 0.005, 0.02), (-0.42, zb - 0.16, zb + 0.005, 0.021)], NOYER))
    metal(c.pave("plaque", (-0.425, 0, zb - 0.078), (0.01, 0.044, 0.17), BRONZE))


def toz():
    """TOZ-8M, la carabine .22 du vieil homme : petite, crosse en bouleau
    clair, canon fin, petite lunette."""
    zb = ZL - 0.045
    lunette(0.1, 0.011, 0.11, 0.016, 0.05, 0.016, 0.06, couleur=BRONZE, tourelle_r=0.01, tourelle_h=0.016)
    colliers((0.17, 0.25), 0.011, zb + 0.012, BRONZE)
    metal(c.cylindre("boite", (-0.02, 0, zb), (0.17, 0, zb), 0.012, BRONZE, 16))
    levier(0.02, zb, 0.04, BRONZE, coude=False, boule_r=0.008)
    bois(c.profile("fut", [(-0.01, zb - 0.045, zb + 0.004, 0.018), (0.2, zb - 0.035, zb + 0.004, 0.017),
                           (0.46, zb - 0.022, zb + 0.003, 0.014)], BOULEAU))
    metal(c.cylindre("canon", (0.17, 0, zb), (0.68, 0, zb), 0.0085, BRONZE, 16, rayon_b=0.0075))
    metal(c.cylindre("guidon", (0.66, 0, zb + 0.01), (0.675, 0, zb + 0.01), 0.006, BRONZE, 10))
    bois(c.profile("crosse", [(-0.01, zb - 0.045, zb + 0.004, 0.018), (-0.08, zb - 0.045, zb - 0.008, 0.015),
                              (-0.16, zb - 0.07, zb - 0.002, 0.018), (-0.37, zb - 0.13, zb + 0.004, 0.019)], BOULEAU))


FUSILS = {
    "fusil-tactique": tactique,
    "fusil-m24": m24,
    "fusil-svd": svd,
    "fusil-vss": lambda: svd(court=True),
    "fusil-mosin": mosin,
    "fusil-toz": toz,
}

args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
if not args:
    sys.exit("usage : blender -b --factory-startup -P blender/fusils.py -- dossier [dossier_apercus]")
for nom, faire in FUSILS.items():
    c.scene_vide()
    faire()
    vue = None
    if len(args) > 1:  # aperçu de profil, côté droit
        vue = (os.path.join(args[1], nom + ".png"), Vector((0.3, -1.6, -0.05)), Vector((0.3, 0, -0.12)))
    c.exporter(os.path.join(args[0], nom + ".glb"), vue=vue)
