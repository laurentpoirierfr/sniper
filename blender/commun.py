"""Outils communs aux scripts Blender qui fabriquent les modèles du jeu.

Les scripts se lancent sans interface (voir la cible « modeles » du Makefile) :

    blender -b --factory-startup -P blender/poste.py -- sortie.glb

Pour regarder un modèle sans lancer le jeu, ajouter une image et le point de
vue (position de la caméra, point regardé, en m dans le repère de Blender) :

    blender -b --factory-startup -P blender/poste.py -- sortie.glb apercu.png -2,-2,2 0.6,0,0.8

Conventions, pour retrouver le repère du jeu après l'export glTF (Y en haut) :
dans Blender, X est vers les cibles (le nord du jeu), Z en haut, et la droite
du tireur est vers -Y (l'est du jeu). L'unité est le mètre.

Le jeu n'éclaire pas les modèles : comme le terrain, chaque objet porte son
éclairage cuit dans les couleurs de ses sommets (soleil au sud-est, 40° au-
dessus de l'horizon), et le brouillard du jeu s'applique par-dessus.

Avec la variable d'environnement VOLKOV_SOURCES (un dossier), chaque modèle
exporté est aussi enregistré en .blend dans ce dossier (voir « make
sources ») : on peut l'ouvrir et le retoucher dans Blender, puis refaire le
.glb avec blender/exporter.py (« make exporter »).
"""

import json
import math
import os
import random
import struct
import sys

import bmesh
import bpy
from mathutils import Vector, noise
from mathutils.bvhtree import BVHTree

# Direction du soleil, celle du terrain du jeu (internal/rendu/terrain.go),
# dans le repère de Blender : jeu (x, y, z) -> Blender (x, -z, y).
_c = math.cos(math.radians(40))
SOLEIL = Vector((math.cos(math.radians(135)) * _c, -math.sin(math.radians(135)) * _c, math.sin(math.radians(40)))).normalized()


def sortie():
    """Le chemin du fichier à écrire, donné après « -- »."""
    args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
    if not args:
        sys.exit("usage : blender -b --factory-startup -P script.py -- sortie.glb")
    return args[0]


def teinte(couleur, f):
    """La couleur, éclaircie ou assombrie du facteur f."""
    return tuple(v * f for v in couleur)


def scene_vide(graine=1):
    """Repart d'une scène vide, avec un hasard reproductible."""
    bpy.ops.wm.read_factory_settings(use_empty=True)
    random.seed(graine)


# Au-delà de cet angle entre deux faces, l'arête reste vive ; en deçà,
# l'éclairage passe de l'une à l'autre sans facette.
ANGLE_VIF = math.radians(35)


def objet(nom, bm):
    """Crée un objet à partir d'un bmesh, lissé sauf sur les arêtes vives."""
    for f in bm.faces:
        f.smooth = True
    for e in bm.edges:
        if not e.is_manifold or e.calc_face_angle(0.0) > ANGLE_VIF:
            e.smooth = False
    me = bpy.data.meshes.new(nom)
    bm.to_mesh(me)
    bm.free()
    ob = bpy.data.objects.new(nom, me)
    bpy.context.scene.collection.objects.link(ob)
    ob["ordre"] = len(bpy.context.scene.collection.objects)
    return ob


def pave(nom, centre, taille, couleur, biseau=0.0):
    """Un pavé de dimensions taille (x, y, z) centré en centre ; biseau :
    arêtes adoucies, en m."""
    bm = bmesh.new()
    bmesh.ops.create_cube(bm, size=1.0)
    for v in bm.verts:
        v.co = Vector((v.co.x * taille[0], v.co.y * taille[1], v.co.z * taille[2]))
    if biseau > 0:
        bmesh.ops.bevel(bm, geom=list(bm.edges), offset=biseau, segments=1, affect="EDGES")
    bmesh.ops.translate(bm, verts=bm.verts, vec=Vector(centre))
    ob = objet(nom, bm)
    ob["couleur"] = couleur
    return ob


def cylindre(nom, a, b, rayon, couleur, cotes=12, rayon_b=None):
    """Un cylindre de a à b ; avec rayon_b, un tronc de cône (rayon en a,
    rayon_b en b)."""
    a, b = Vector(a), Vector(b)
    axe = b - a
    bm = bmesh.new()
    bmesh.ops.create_cone(bm, cap_ends=True, segments=cotes, radius1=rayon,
                          radius2=rayon if rayon_b is None else rayon_b, depth=axe.length)
    rot = Vector((0, 0, 1)).rotation_difference(axe.normalized()).to_matrix().to_4x4()
    bmesh.ops.transform(bm, matrix=rot, verts=bm.verts)
    bmesh.ops.translate(bm, verts=bm.verts, vec=(a + b) / 2)
    ob = objet(nom, bm)
    ob["couleur"] = couleur
    return ob


def extrusion(nom, contour, y0, y1, couleur):
    """Un contour (x, z) dans le plan vertical, épaissi de y0 à y1 : la
    caisse d'un véhicule vue de côté, avec ses passages de roue."""
    bm = bmesh.new()
    a = [bm.verts.new((x, y0, z)) for x, z in contour]
    b = [bm.verts.new((x, y1, z)) for x, z in contour]
    n = len(contour)
    bm.faces.new(a)
    bm.faces.new(list(reversed(b)))
    for i in range(n):
        j = (i + 1) % n
        bm.faces.new((a[i], a[j], b[j], b[i]))
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    ob = objet(nom, bm)
    ob["couleur"] = couleur
    return ob


def poussiereux(ob, hauteur, pas=0.1, pas_x=0.25):
    """La poussière monte du sol jusqu'à hauteur (en m) : l'objet est
    tranché horizontalement tous les pas, pour avoir des sommets où la
    poser, et en long tous les pas_x, pour qu'une ombre cuite sur un coin
    ne s'étale pas sur tout un grand panneau."""
    bm = bmesh.new()
    bm.from_mesh(ob.data)

    def trancher(co, no):
        geom = list(bm.verts) + list(bm.edges) + list(bm.faces)
        bmesh.ops.bisect_plane(bm, geom=geom, plane_co=co, plane_no=no)

    z = pas
    while z < hauteur + pas:
        trancher((0, 0, z), (0, 0, 1))
        z += pas
    xs = [v.co.x for v in bm.verts]
    x = math.floor(min(xs) / pas_x + 1) * pas_x
    while x < max(xs):
        trancher((x, 0, 0), (1, 0, 0))
        x += pas_x
    bm.to_mesh(ob.data)
    bm.free()
    ob["poussiere"] = hauteur
    return ob


def tour(nom, a, b, profil, couleur, cotes=24, stries=0.06):
    """Un solide de révolution, comme tourné sur un tour, le long de l'axe
    de a vers b : profil [(d, r), …], le rayon r à d mètres de a. Une
    section (d, r, True) est moletée : ses sommets alternent entre r et
    r·(1 − stries), comme le caoutchouc strié d'une bague ou le bord d'une
    molette. Deux sections au même d font un épaulement net."""
    a, b = Vector(a), Vector(b)
    u = (b - a).normalized()
    t = u.orthogonal().normalized()
    w = u.cross(t)
    bm = bmesh.new()
    anneaux = []
    for s in profil:
        d, r = s[0], s[1]
        strie = len(s) > 2 and s[2]
        anneau = []
        for i in range(cotes):
            ang = 2 * math.pi * i / cotes
            rr = r * (1 - stries) if strie and i % 2 else r
            anneau.append(bm.verts.new(a + u * d + (t * math.cos(ang) + w * math.sin(ang)) * rr))
        anneaux.append(anneau)
    for p, q in zip(anneaux, anneaux[1:]):
        for i in range(cotes):
            j = (i + 1) % cotes
            bm.faces.new((p[i], p[j], q[j], q[i]))
    bm.faces.new(list(reversed(anneaux[0])))
    bm.faces.new(anneaux[-1])
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    ob = objet(nom, bm)
    ob["couleur"] = couleur
    return ob


def paves(nom, liste, couleur):
    """Beaucoup de petits pavés en un seul objet (crans d'un rail,
    graduations d'une tourelle) : liste de (centre, taille, repere), repere
    étant une matrice 3×3 (les axes du pavé) ou None."""
    bm = bmesh.new()
    for centre, taille, repere in liste:
        r = bmesh.ops.create_cube(bm, size=1.0)
        for v in r["verts"]:
            q = Vector((v.co.x * taille[0], v.co.y * taille[1], v.co.z * taille[2]))
            v.co = Vector(centre) + (repere @ q if repere is not None else q)
    ob = objet(nom, bm)
    ob["couleur"] = couleur
    return ob


def boule(nom, centre, rayon, couleur):
    """Une sphère, en méridiens et parallèles. Elle est construite à la main :
    la sphère de Blender sort ses faces dans un ordre qui varie d'une fois
    à l'autre, et le fichier avec."""
    bm = bmesh.new()
    centre = Vector(centre)
    u, v = 12, 8
    pole_s = bm.verts.new(centre + Vector((0, 0, -rayon)))
    pole_n = bm.verts.new(centre + Vector((0, 0, rayon)))
    rangs = []
    for j in range(1, v):
        t = math.pi * j / v - math.pi / 2
        rangs.append([bm.verts.new(centre + rayon * Vector((math.cos(t) * math.cos(2 * math.pi * i / u),
                                                              math.cos(t) * math.sin(2 * math.pi * i / u),
                                                              math.sin(t)))) for i in range(u)])
    for i in range(u):
        k = (i + 1) % u
        bm.faces.new((pole_s, rangs[0][k], rangs[0][i]))
        for a, b in zip(rangs, rangs[1:]):
            bm.faces.new((a[i], a[k], b[k], b[i]))
        bm.faces.new((pole_n, rangs[-1][i], rangs[-1][k]))
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    ob = objet(nom, bm)
    ob["couleur"] = couleur
    return ob


def profile(nom, sections, couleur, chanfrein=0.35):
    """Un profilé le long de x (fût, crosse, garde-main) : chaque section
    (x, z_bas, z_haut, demi_largeur, [y]) est un rectangle aux coins
    chanfreinés, et les sections sont reliées entre elles."""
    bm = bmesh.new()
    anneaux = []
    for s in sections:
        x, zb, zh, l = s[:4]
        y = s[4] if len(s) > 4 else 0.0
        c = chanfrein * min(l, (zh - zb) / 2)
        pts = [(l, zb + c), (l, zh - c), (l - c, zh), (-l + c, zh), (-l, zh - c), (-l, zb + c), (-l + c, zb), (l - c, zb)]
        anneaux.append([bm.verts.new((x, y + py, pz)) for py, pz in pts])
    for a, b in zip(anneaux, anneaux[1:]):
        for i in range(8):
            j = (i + 1) % 8
            bm.faces.new((a[i], a[j], b[j], b[i]))
    bm.faces.new(anneaux[0])
    bm.faces.new(list(reversed(anneaux[-1])))
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    ob = objet(nom, bm)
    ob["couleur"] = couleur
    return ob


def sac(nom, centre, longueur, largeur, hauteur, lacet, couleur, graine, noeud=True):
    """Un sac de sable : un coussin bombé, affaissé et un peu cabossé, avec la
    couture et le pli du bout noué. lacet : rotation autour de la verticale, en °.
    noeud : le bout fermé par une ficelle, qui dépasse du sac."""
    bm = bmesh.new()
    bmesh.ops.create_cube(bm, size=1.0)
    bmesh.ops.subdivide_edges(bm, edges=list(bm.edges), cuts=5, use_grid_fill=True)
    for v in bm.verts:
        x, y, z = v.co.x * 2, v.co.y * 2, v.co.z * 2  # dans [-1, 1]
        # Coussin : on arrondit le cube vers une forme de pastille.
        p = Vector((x, y, z))
        r = max(abs(x), abs(y), abs(z))
        s = p.normalized() * r if p.length > 0 else p
        q = p.lerp(s, 0.55)
        # Le sable s'étale : le bas s'élargit, le dessus s'aplatit.
        bas = (1 - q.z) / 2
        q.x *= 1 + 0.08 * bas
        q.y *= 1 + 0.14 * bas
        q.z = q.z * (0.85 if q.z > 0 else 1.0)
        # Bosses du sable.
        n = noise.noise(Vector((x * 1.7 + graine, y * 1.7, z * 1.7)))
        q *= 1 + 0.05 * n
        v.co = Vector((q.x * longueur / 2, q.y * largeur / 2, (q.z + 1) * hauteur / 2))
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    bmesh.ops.rotate(bm, verts=bm.verts, cent=Vector((0, 0, 0)), matrix=_rot_z(lacet))
    bmesh.ops.translate(bm, verts=bm.verts, vec=Vector(centre))
    ob = objet(nom, bm)
    ob["couleur"] = couleur
    ob["trame"] = 0.07  # le grain de la toile de jute
    ob["graine"] = graine
    if noeud:
        # La toile froncée, serrée par la ficelle, puis le toupet qui
        # s'évase, un peu tombant.
        rot = _rot_z(lacet)
        p0 = Vector(centre) + rot @ Vector((longueur * 0.47, 0, hauteur * 0.45))
        axe = rot @ Vector((1, 0, -0.35)).normalized()
        h = hauteur
        n = tour(nom + "-noeud", p0, p0 + axe, [(0, 0.30 * h), (0.25 * h, 0.13 * h), (0.32 * h, 0.12 * h),
                                                 (0.5 * h, 0.2 * h), (0.55 * h, 0.06 * h)], couleur, 10)
        n["trame"] = 0.07
        n["graine"] = graine
        tour(nom + "-ficelle", p0 + axe * 0.22 * h, p0 + axe, [(0, 0.15 * h), (0.09 * h, 0.15 * h)],
             teinte(couleur, 0.55), 10)
    return ob


def _rot_z(deg):
    from mathutils import Matrix
    return Matrix.Rotation(math.radians(deg), 3, "Z")


NEIGE = Vector((0.90, 0.92, 0.95))
POUSSIERE = Vector((0.50, 0.40, 0.28))  # la terre sèche des pistes
ROUILLE = Vector((0.36, 0.17, 0.08))


def _hemisphere(n):
    """n directions autour de +z, réparties en spirale et plus serrées vers
    le haut (le ciel compte d'autant plus qu'il est en face) : toujours les
    mêmes, pour que les modèles ne changent pas d'un export à l'autre."""
    or_ = math.pi * (3 - math.sqrt(5))
    res = []
    for i in range(n):
        u = (i + 0.5) / n
        r = math.sqrt(u)
        res.append(Vector((r * math.cos(i * or_), r * math.sin(i * or_), math.sqrt(1 - u))))
    return res


CIEL = _hemisphere(48)
# Le disque du soleil, un peu élargi pour adoucir le bord des ombres.
_t = SOLEIL.orthogonal().normalized()
_b = SOLEIL.cross(_t)
RAYONS_SOLEIL = [SOLEIL] + [(SOLEIL + 0.03 * (math.cos(a) * _t + math.sin(a) * _b)).normalized()
                            for a in (0, math.pi / 2, math.pi, 3 * math.pi / 2)]


class Ombres:
    """Ce qui cache le ciel et le soleil en un point du modèle : toutes ses
    pièces réunies, et le sol (le plan z = 0) s'il est posé dessus.

    L'occlusion ambiante est la part du ciel qu'on voit d'un point, dans
    l'hémisphère de sa normale, à moins de « portée » mètres : les creux,
    les dessous, les coins rentrants et le pied des objets s'assombrissent.
    L'ombre portée est la part du disque du soleil qu'on voit : la cabine
    du pick-up fait de l'ombre sur la benne."""

    def __init__(self, obs, sol):
        sommets, faces = [], []
        for o in obs:
            mw, base = o.matrix_world, len(sommets)
            sommets += [mw @ v.co for v in o.data.vertices]
            faces += [[base + i for i in p.vertices] for p in o.data.polygons]
        self.arbre = BVHTree.FromPolygons(sommets, faces, epsilon=0.0) if faces else None
        lo = Vector((min(v.x for v in sommets), min(v.y for v in sommets), min(v.z for v in sommets))) if sommets else Vector()
        hi = Vector((max(v.x for v in sommets), max(v.y for v in sommets), max(v.z for v in sommets))) if sommets else Vector()
        # Assez loin pour les creux du modèle, pas au point que tout soit gris.
        self.portee = min(3.0, max(0.25, 0.3 * (hi - lo).length))
        self.sol = sol
        self._memo = {}

    def _cache(self, p, d, loin):
        """Le rayon de p vers d est-il arrêté avant loin ?"""
        if self.sol and d.z < 0 and p.z > -1e-4 and -p.z / d.z < loin:
            return True
        return self.arbre is not None and self.arbre.ray_cast(p, d, loin)[0] is not None

    def lumieres(self, p, n):
        """(ciel, soleil) vus de p, de normale n : de 0 à 1 chacun."""
        cle = (round(p.x, 4), round(p.y, 4), round(p.z, 4), round(n.x, 3), round(n.y, 3), round(n.z, 3))
        if cle in self._memo:
            return self._memo[cle]
        o = p + n * 0.003
        t = n.orthogonal().normalized()
        b = n.cross(t)
        libres = sum(not self._cache(o, d.x * t + d.y * b + d.z * n, self.portee) for d in CIEL)
        soleil = 0.0
        if n.dot(SOLEIL) > 0:
            soleil = sum(not self._cache(o, r, 80.0) for r in RAYONS_SOLEIL) / len(RAYONS_SOLEIL)
        res = (libres / len(CIEL), soleil)
        self._memo[cle] = res
        return res


def cuire(ob, ombre_sol=0.0, neige=False, ombres=None):
    """Cuit dans les couleurs des sommets la couleur de l'objet, son grain
    éventuel et l'éclairage du soleil ; neige : la neige couvre ce qui
    regarde vers le ciel (objets marqués « enneigeable »). ombres (Ombres) :
    l'occlusion ambiante et les ombres portées de tout le modèle ; sans
    elles, ombre_sol assombrit grossièrement ce qui est près du sol, sur
    cette hauteur en m."""
    me = ob.data
    if "couleur" not in ob and me.color_attributes.active_color is not None:
        return  # un objet ajouté dans Blender, peint à la main : on le garde
    if "Color" in me.color_attributes:
        me.color_attributes.remove(me.color_attributes["Color"])
    neige = neige and ob.get("enneigeable", False)
    base = Vector(ob.get("couleur", (0.8, 0.8, 0.8)))
    trame = ob.get("trame", 0.0)
    veine = ob.get("veine", 0.0)
    graine = ob.get("graine", 0)
    brillant = ob.get("brillant", 0.0)
    strates = ob.get("strates", 0.0)
    poussiere = ob.get("poussiere", 0.0)
    rouille = ob.get("rouille", 0.0)
    coulures = ob.get("coulures", 0.0)
    attr = me.color_attributes.new(name="Color", type="BYTE_COLOR", domain="CORNER")
    # Un objet importé (blender/importer.py) : ses couleurs, venues de sa
    # texture, remplacent sa couleur, et l'éclairage se cuit par-dessus. (Lues
    # après la création du calque, qui déplace les autres en mémoire.)
    peint = me.color_attributes["Peint"].data if ob.get("peint") and "Peint" in me.color_attributes else None
    normales = me.corner_normals  # lissées, sauf sur les arêtes vives
    mw = ob.matrix_world
    rot = mw.to_3x3()
    for poly in me.polygons:
        centre = poly.center
        for li in poly.loop_indices:
            co = me.vertices[me.loops[li].vertex_index].co
            n = normales[li].vector
            if ombres is not None:
                nm = (rot @ n).normalized()
                # La lumière se mesure un peu à l'intérieur de la face : une
                # grande face n'a de sommets qu'à ses coins, souvent dans un
                # angle rentrant (le toit contre son parapet), et leur ombre
                # se répandrait sur toute la face.
                vers = centre - co
                pas = min(0.3, 2.5 / vers.length) if vers.length > 1e-6 else 0.0
                ciel, soleil = ombres.lumieres(mw @ (co + vers * pas), nm)
                # Le ciel éclaire ce qu'il voit, le soleil ce qu'il touche ;
                # en plein air, comme avant.
                lum = 0.45 * (0.25 + 0.75 * ciel) + 0.65 * max(0.0, nm.dot(SOLEIL)) * soleil
            else:
                ciel = 1.0
                lum = 0.45 + 0.65 * max(0.0, n.dot(SOLEIL))
            if brillant:  # reflet du ciel sur l'acier et le verre
                lum += brillant * ciel * max(0.0, n.z) ** 4
            c = Vector(peint[li].color[:3]) if peint is not None else base.copy()
            if trame:
                c *= 1 + trame * noise.noise(co * 60 + Vector((graine, 0, 0)))
            if veine:  # veines du bois, dans le sens de la longueur (x)
                c *= 1 + veine * math.sin(co.y * 90 + 4 * noise.noise(co * Vector((2, 25, 25))))
            if strates:  # couches de la roche, presque horizontales
                c *= 1 + strates * math.sin(co.z * 11 + co.x * 2 + 3 * noise.noise(co * 1.5))
            if rouille:  # par plaques, plus fréquentes vers le bas
                zr = (mw @ co).z
                # Un bruit large : les sommets sont trop espacés pour un
                # grain fin, qui ferait des rayures.
                t = noise.noise(co * 2.5 + Vector((graine, 2, 9))) - 0.2 + 0.35 * max(0.0, 1 - zr / 0.5)
                c = c.lerp(ROUILLE, rouille * min(1.0, max(0.0, t * 3)))
            if coulures and ombres is not None and ombres.arbre is not None and abs(nm.z) < 0.4:
                # Sous un rebord (appui, balcon, corniche), la pluie laisse
                # une traînée sombre qui s'éclaircit en descendant.
                pw = mw @ co + nm * 0.01
                touche = ombres.arbre.ray_cast(pw, Vector((0, 0, 1)), coulures)
                if touche[0] is not None:
                    f = (1 - touche[3] / coulures) * min(1.0, max(0.0, 0.7 + 0.8 * noise.noise(pw * Vector((3, 3, 0.4)))))
                    c *= 1 - 0.26 * f
            if poussiere:  # la poussière de la piste, qui monte du sol
                z = (mw @ co).z
                f = min(1.0, max(0.0, 2 * (1 - z / poussiere)))
                f *= min(1.0, max(0.0, 0.65 + 0.6 * noise.noise(co * 3 + Vector((graine, 5, 0)))))
                c = c.lerp(POUSSIERE, 0.75 * f)
            if neige:
                # Par plaques : le dessus des branches, pas tout.
                plaque = min(1.0, max(0.0, 0.5 + 1.5 * noise.noise(co * 0.9 + Vector((7, 3, 1)))))
                if n.z > 0.95:  # toits plats et dessus horizontaux : tout blanc
                    plaque = 1.0
                f = min(1.0, max(0.0, (n.z - 0.4) / 0.4)) * 0.85 * plaque
                c = c.lerp(NEIGE, f)
            l = lum
            if ombre_sol > 0 and ombres is None:
                l *= 0.6 + 0.4 * min(1.0, max(0.0, co.z / ombre_sol))
            c = c * l
            attr.data[li].color = (min(1, c.x), min(1, c.y), min(1, c.z), 1.0)
    me.color_attributes.active_color = attr


# Les matières : le jeu ajoute à la couleur des sommets le grain de chacune,
# calculé dans son shader (internal/rendu/grain.go), visible de près, à la
# lunette. Le .glb porte la matière de chaque sommet dans sa coordonnée de
# texture : u = DECALAGE_MATIERE + numéro (0 : lisse, sans grain).
MATIERES = {"lisse": 0, "toile": 1, "bois": 2, "metal": 3, "pierre": 4, "crepi": 5,
            "vegetal": 6, "caoutchouc": 7, "plastique": 8, "cuir": 9, "ecorce": 10}
DECALAGE_MATIERE = 10.0

# Les pièces, par le début de leur nom ; la première règle qui convient
# l'emporte.
_LISSES = ("vitre", "verre", "lentille", "pare-brise", "phare", "feu", "clignotant", "oeil", "cellules",
           "ecran", "cadran", "voyant", "barbe", "moustache", "graduations", "pages", "plaque", "embleme",
           "bande", "rubans", "pochoir")
_TOILES = ("sac", "appui", "muret", "arriere", "tente", "bache", "pans", "couverture", "kameez", "plastron",
           "bras", "avant-bras", "jambe", "pakol", "gilet", "hauban", "cordelette", "ficelle", "bretelle",
           "rouleau", "porte", "couche", "tenue", "capuche", "toile")
_CAOUTCHOUC = ("pneu", "bavette", "essuie", "joint", "elastique", "semelle", "poignee-0", "poignee0")
_PEAU = ("tete", "cou", "main", "oreille", "nez", "visage")


def matiere(modele, ob):
    """Le numéro de la matière d'une pièce du modèle : celle que dit sa
    propriété « matiere », sinon celle que disent son nom et le modèle."""
    if "matiere" in ob:
        return MATIERES[ob["matiere"]]
    nom = ob.name.split(".")[0]
    debut = lambda *noms: any(nom.startswith(n) for n in noms)  # noqa: E731
    if debut(*_LISSES) or debut(*_PEAU):
        return 0
    if ob.get("veine"):
        return MATIERES["bois"]
    if ob.get("strates") or modele.startswith(("rocher", "cailloux")):
        return MATIERES["pierre"]
    if modele.startswith(("cedre", "genevrier", "buisson", "touffe")):
        return MATIERES["ecorce"] if debut("fut", "tige", "tronc") else MATIERES["vegetal"]
    if modele.startswith(("immeuble", "tour")):
        return MATIERES["crepi"] if debut("part", "cage", "dalle", "toit", "corniche") else MATIERES["metal"]
    if debut("roue") and tuple(round(x, 2) for x in ob.get("couleur", ())) == (0.07, 0.07, 0.07):
        return MATIERES["caoutchouc"]
    if debut(*_CAOUTCHOUC):
        return MATIERES["caoutchouc"]
    if debut(*_TOILES):
        return MATIERES["toile"]
    if debut("planche", "perche", "piquet", "tasseau", "pied", "longeron", "traverse", "ceinture", "ak-crosse",
             "ak-garde-main", "ak-poignee", "arme-crosse") and modele in ("poste", "abri-1", "radio-1", "homme-1", "homme-2"):
        return MATIERES["bois"]
    if debut("carnet", "dos", "cuir"):
        return MATIERES["cuir"]
    if modele.startswith("fusil") and debut("crosse", "fut", "garde-main", "poignee", "pontet", "busc", "bas"):
        return MATIERES["plastique"]
    return MATIERES["metal"]


def vue_demandee():
    """Le point de vue d'un aperçu demandé après « -- sortie.glb » :
    (image, position de la caméra, point regardé), ou None."""
    args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
    if len(args) < 4:
        return None
    return args[1], Vector(map(float, args[2].split(","))), Vector(map(float, args[3].split(",")))


def exporter(chemin, ombre_sol=0.0, vue=None, neige=False):
    """Cuit l'éclairage de tous les objets, les réunit et exporte en glTF
    binaire, sans matériau : les couleurs sont dans les sommets. vue :
    (image, caméra, point regardé) pour rendre aussi un aperçu."""
    # Les objets sont écrits dans leur ordre de création : l'ordre où
    # Blender les réunirait varie d'une fois à l'autre, et le fichier avec.
    # Ceux qu'on a ajoutés dans Blender viennent après, par nom.
    obs = sorted((o for o in bpy.context.scene.objects if o.type == "MESH"), key=lambda o: (o.get("ordre", 1 << 30), o.name))
    # Les modèles posés au sol (ombre_sol > 0) prennent aussi l'ombre du sol.
    ombres = Ombres(obs, sol=ombre_sol > 0)
    for o in obs:
        cuire(o, ombre_sol, neige, ombres)
    # Les modificateurs et les déplacements faits dans Blender s'appliquent.
    dg = bpy.context.evaluated_depsgraph_get()
    evalues = [o.evaluated_get(dg) for o in obs]
    modele = os.path.splitext(os.path.basename(chemin))[0].removesuffix("-neige")
    maillages = [(e.to_mesh(), o.matrix_world.copy(), matiere(modele, o)) for o, e in zip(obs, evalues)]
    for me, _, _ in maillages:
        me.calc_loop_triangles()
    sommets = sum(3 * len(me.loop_triangles) for me, _, _ in maillages)
    if sommets > 65535:
        sys.exit(f"{chemin} : {sommets} sommets, plus que raylib n'en indexe")
    ecrire_glb(chemin, maillages)
    faces = sum(len(me.polygons) for me, _, _ in maillages)
    for e in evalues:
        e.to_mesh_clear()
    if os.environ.get("VOLKOV_SOURCES"):
        enregistrer_source(chemin, ombre_sol, neige, ombres)
    if vue:
        apercu(*vue)
    print(f"{chemin} : {faces} faces, {sommets} sommets")


def enregistrer_source(chemin, ombre_sol, neige, ombres=None):
    """Enregistre la scène en .blend dans le dossier VOLKOV_SOURCES, avec ce
    qu'il faut pour refaire le .glb (blender/exporter.py) : le nom du
    modèle, l'ombre au sol, et s'il a une version enneigée. Une seule
    source par modèle : la version enneigée marque celle du modèle sec, qui
    garde les couleurs sèches."""
    nom = os.path.splitext(os.path.basename(chemin))[0]
    sc = bpy.context.scene
    if neige and nom.endswith("-neige"):
        nom = nom[: -len("-neige")]
        sc["volkov_neige"] = True
        for o in sc.objects:
            if o.type == "MESH":
                cuire(o, ombre_sol, False, ombres)
    sc["volkov_modele"] = nom
    sc["volkov_ombre_sol"] = float(ombre_sol)
    # À l'ouverture, la vue 3D montre les couleurs cuites, comme le jeu.
    sc.display.shading.light = "FLAT"
    sc.display.shading.color_type = "VERTEX"
    for ecran in bpy.data.screens:
        for zone in ecran.areas:
            for es in zone.spaces:
                if es.type == "VIEW_3D":
                    es.shading.type = "SOLID"
                    es.shading.light = "FLAT"
                    es.shading.color_type = "VERTEX"
    dossier = os.environ["VOLKOV_SOURCES"]
    os.makedirs(dossier, exist_ok=True)
    bpy.context.preferences.filepaths.save_version = 0  # pas de .blend1
    bpy.ops.wm.save_as_mainfile(filepath=os.path.join(dossier, nom + ".blend"), copy=True, compress=True)


def ecrire_glb(chemin, maillages):
    """Écrit les maillages (maillage, matrice de l'objet, matière), réunis,
    en glTF binaire : positions, couleurs des sommets, matières (dans la
    coordonnée de texture) et triangles, rien d'autre.
    Les scripts construisent tout en place ; un objet déplacé dans Blender
    est écrit où il est. L'exportateur glTF de Blender demande numpy,
    absent de certaines distributions ; le format est assez simple pour
    l'écrire directement. Repère glTF : Blender (x, y, z) -> (x, z, -y)."""
    pos, col, uv, idx = bytearray(), bytearray(), bytearray(), bytearray()
    mini, maxi = [1e9] * 3, [-1e9] * 3
    n = 0
    for me, matrice, mat in maillages:
        couleurs = me.color_attributes.active_color.data
        u = struct.pack("<2f", DECALAGE_MATIERE + mat, 0.0)
        for tri in me.loop_triangles:
            for li in tri.loops:
                v = matrice @ me.vertices[me.loops[li].vertex_index].co
                p = (v.x, v.z, -v.y)
                mini = [min(a, b) for a, b in zip(mini, p)]
                maxi = [max(a, b) for a, b in zip(maxi, p)]
                pos += struct.pack("<3f", *p)
                col += bytes(round(255 * x) for x in couleurs[li].color)
                uv += u
                idx += struct.pack("<H", n)
                n += 1
    if len(idx) % 4:
        idx += bytes(2)
    binaire = bytes(pos + col + uv + idx)
    vues = [(0, len(pos), 34962), (len(pos), len(col), 34962), (len(pos) + len(col), len(uv), 34962),
            (len(pos) + len(col) + len(uv), n * 2, 34963)]
    doc = {
        "asset": {"version": "2.0", "generator": "Le Carnet de Volkov, blender/commun.py"},
        "scene": 0,
        "scenes": [{"nodes": [0]}],
        "nodes": [{"mesh": 0, "name": "modele"}],
        "meshes": [{"primitives": [{"attributes": {"POSITION": 0, "COLOR_0": 1, "TEXCOORD_0": 2}, "indices": 3, "mode": 4}]}],
        "buffers": [{"byteLength": len(binaire)}],
        "bufferViews": [{"buffer": 0, "byteOffset": o, "byteLength": l, "target": t} for o, l, t in vues],
        "accessors": [
            {"bufferView": 0, "componentType": 5126, "count": n, "type": "VEC3", "min": mini, "max": maxi},
            {"bufferView": 1, "componentType": 5121, "normalized": True, "count": n, "type": "VEC4"},
            {"bufferView": 2, "componentType": 5126, "count": n, "type": "VEC2"},
            {"bufferView": 3, "componentType": 5123, "count": n, "type": "SCALAR"},
        ],
    }
    j = json.dumps(doc, separators=(",", ":")).encode()
    j += b" " * (-len(j) % 4)
    with open(chemin, "wb") as f:
        f.write(struct.pack("<3I", 0x46546C67, 2, 12 + 8 + len(j) + 8 + len(binaire)))
        f.write(struct.pack("<2I", len(j), 0x4E4F534A) + j)
        f.write(struct.pack("<2I", len(binaire), 0x004E4942) + binaire)


def apercu(image, oeil, cible):
    """Rend une image du modèle avec les couleurs cuites, sans éclairage, comme
    le jeu le dessine (moteur Workbench)."""
    sc = bpy.context.scene
    sc.render.engine = "BLENDER_WORKBENCH"
    sc.display.shading.light = "FLAT"
    sc.display.shading.color_type = "VERTEX"
    sc.view_settings.view_transform = "Standard"
    sc.render.resolution_x, sc.render.resolution_y = 960, 600
    sc.world = bpy.data.worlds.new("ciel")
    cam = bpy.data.objects.new("camera", bpy.data.cameras.new("camera"))
    sc.collection.objects.link(cam)
    sc.camera = cam
    cam.location = oeil
    cam.rotation_euler = (cible - oeil).to_track_quat("-Z", "Y").to_euler()
    cam.data.lens = 28
    sc.render.filepath = image
    bpy.ops.render.render(write_still=True)
