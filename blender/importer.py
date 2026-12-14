"""Fait d'un modèle glTF venu d'ailleurs (Sketchfab…) une source Blender du
jeu, dans blender/sources/ : sans numpy, que l'importateur glTF de Blender
demande et que certaines distributions n'ont pas.

    blender -b --factory-startup -P blender/importer.py -- modele.glb fusil-svd

Le second argument nomme le modèle du jeu ; son placement (échelle,
orientation, position) est dans PLACEMENTS. La couleur de la texture de
chaque matériau est reportée sur les coins des triangles : le jeu n'a pas
de textures, mais un grain par matière, que l'import déduit de la couleur
(bois ou métal). Les pièces sont marquées « peint » : l'export recuit par-
dessus l'éclairage du jeu (soleil, occlusion, ombres portées). Le maillage
est simplifié (modificateur Decimate) pour rester sous les 65 535 sommets
que raylib indexe. Puis « make exporter M=fusil-svd » refait le .glb.

Le modèle d'origine n'est pas dans le dépôt (il est lourd) ; ses auteur,
licence et source sont rappelés dans les propriétés de la scène et dans le
README (Crédits)."""

import io
import json
import math
import os
import struct
import sys

import bpy
import bmesh
from mathutils import Matrix, Vector

sys.path.insert(0, os.path.dirname(__file__))
import commun as c  # noqa: E402

try:
    from PIL import Image
except ImportError:
    sys.exit("PIL (Pillow) manque au Python de Blender : il lit les textures")

# Le plus de sommets que le jeu écrit pour un modèle (trois par triangle),
# avec une marge.
SOMMETS_MAX = 60000


class Gltf:
    """Un .glb lu à la main : le JSON, le binaire, les accesseurs."""

    def __init__(self, chemin):
        b = open(chemin, "rb").read()
        lj = struct.unpack("<I", b[12:16])[0]
        self.doc = json.loads(b[20:20 + lj])
        self.bin = b[20 + lj + 8:]

    def vue(self, i):
        v = self.doc["bufferViews"][i]
        o = v.get("byteOffset", 0)
        return self.bin[o:o + v["byteLength"]], v.get("byteStride")

    def accesseur(self, i):
        a = self.doc["accessors"][i]
        donnees, pas = self.vue(a["bufferView"])
        n = {"SCALAR": 1, "VEC2": 2, "VEC3": 3, "VEC4": 4}[a["type"]]
        f = {5126: "f", 5123: "H", 5125: "I", 5121: "B"}[a["componentType"]]
        taille = struct.calcsize("<" + f) * n
        pas = pas or taille
        o = a.get("byteOffset", 0)
        res = [struct.unpack_from("<" + f * n, donnees, o + k * pas) for k in range(a["count"])]
        return [x[0] for x in res] if n == 1 else res

    def image(self, i, cote=1024):
        im = self.doc["images"][i]
        donnees, _ = self.vue(im["bufferView"])
        img = Image.open(io.BytesIO(donnees)).convert("RGB")
        return img.resize((cote, cote), Image.LANCZOS) if img.size[0] > cote else img

    def noeuds(self):
        """(maillage, matrice du monde) pour chaque nœud qui porte un maillage."""
        res = []

        def parcourir(i, parent):
            n = self.doc["nodes"][i]
            if "matrix" in n:
                m = Matrix([n["matrix"][k::4] for k in range(4)])
            else:
                t = Matrix.Translation(n.get("translation", (0, 0, 0)))
                q = n.get("rotation", (0, 0, 0, 1))
                from mathutils import Quaternion
                r = Quaternion((q[3], q[0], q[1], q[2])).to_matrix().to_4x4()
                s = Matrix.Diagonal((*n.get("scale", (1, 1, 1)), 1))
                m = t @ r @ s
            m = parent @ m
            if "mesh" in n:
                res.append((n["mesh"], m))
            for e in n.get("children", []):
                parcourir(e, m)

        for i in self.doc["scenes"][self.doc.get("scene", 0)]["nodes"]:
            parcourir(i, Matrix.Identity(4))
        return res


def echantillon(img, uv):
    """La couleur de l'image au point uv (glTF : v vers le bas), en 0..1.
    Les couleurs des sommets du jeu sont des couleurs d'écran, comme celles
    de la texture : pas de conversion ; le noir est un peu relevé, comme le
    plus sombre de la palette des scripts (le caoutchouc, 0,07)."""
    w, h = img.size
    x = int((uv[0] % 1.0) * w) % w
    y = int((uv[1] % 1.0) * h) % h
    return [0.06 + 0.94 * v / 255.0 for v in img.getpixel((x, y))]


def matiere_de(coul):
    """Le brun est du bois (ou du cuir), le noir du polymère, le gris du
    métal."""
    r, g, b = coul
    if r > 0.15 and r > 1.25 * g and r > 1.5 * b:
        return "bois"
    return "plastique" if 0.2126 * r + 0.7152 * g + 0.0722 * b < 0.14 else "metal"


def importer(chemin):
    """Construit les pièces du modèle, une par maillage et par matière, avec
    la couleur de la texture sur les coins ; repère glTF (y en haut) ->
    Blender (z en haut)."""
    g = Gltf(chemin)
    images = {}
    vers_blender = Matrix(((1, 0, 0, 0), (0, 0, -1, 0), (0, 1, 0, 0), (0, 0, 0, 1)))
    pieces = []
    for mi, mat in g.noeuds():
        for p in g.doc["meshes"][mi]["primitives"]:
            pos = g.accesseur(p["attributes"]["POSITION"])
            uvs = g.accesseur(p["attributes"]["TEXCOORD_0"])
            idx = g.accesseur(p["indices"])
            m = g.doc["materials"][p.get("material", 0)]
            pbr = m.get("pbrMetallicRoughness", {})
            facteur = pbr.get("baseColorFactor", (1, 1, 1, 1))[:3]
            tex = pbr.get("baseColorTexture")
            img = None
            if tex is not None:
                src = g.doc["textures"][tex["index"]]["source"]
                if src not in images:
                    images[src] = g.image(src)
                img = images[src]
            monde = vers_blender @ mat
            sommets = [monde @ Vector(v) for v in pos]
            par_matiere = {}
            for t in range(0, len(idx), 3):
                tri = idx[t:t + 3]
                cuv = [sum(uvs[k][j] for k in tri) / 3 for j in range(2)]
                coins = []
                for k in tri:
                    if img is None:
                        coul = list(facteur)
                    else:
                        # Un peu vers le centre du triangle, et la moyenne
                        # de deux points : moins de bruit aux coins.
                        a = echantillon(img, uvs[k])
                        u2 = [uvs[k][j] * 0.6 + cuv[j] * 0.4 for j in range(2)]
                        b = echantillon(img, u2)
                        coul = [(a[j] + b[j]) / 2 * facteur[j] for j in range(3)]
                    coins.append(coul)
                moy = [sum(cc[j] for cc in coins) / 3 for j in range(3)]
                par_matiere.setdefault(matiere_de(moy), []).append((tri, coins))
            for nom_mat, tris in par_matiere.items():
                bm = bmesh.new()
                vs = {}
                couleurs = []
                for tri, coins in tris:
                    for k in tri:
                        if k not in vs:
                            vs[k] = bm.verts.new(sommets[k])
                    try:
                        bm.faces.new([vs[k] for k in tri])
                    except ValueError:  # face en double
                        continue
                    couleurs.append(coins)
                bm.verts.ensure_lookup_table()
                calque = bm.loops.layers.float_color.new("Peint")  # sans conversion
                for f, coins in zip(bm.faces, couleurs):
                    for lo, coul in zip(f.loops, coins):
                        lo[calque] = (*[min(1.0, x) for x in coul], 1.0)
                bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=1e-6)
                ob = c.objet(f"m{mi}-{nom_mat}", bm)
                ob["peint"] = True
                ob["couleur"] = (0.5, 0.5, 0.5)
                ob["matiere"] = nom_mat
                if nom_mat == "metal":
                    ob["brillant"] = 0.2
                pieces.append(ob)
    return pieces


def simplifier(pieces):
    """Un modificateur Decimate sur chaque pièce, au même taux, pour tenir
    sous SOMMETS_MAX ; l'export l'applique."""
    tris = sum(sum(len(p.vertices) - 2 for p in ob.data.polygons) for ob in pieces)
    taux = min(1.0, SOMMETS_MAX / (3 * tris))
    if taux < 1.0:
        for ob in pieces:
            if len(ob.data.polygons) < 4:
                continue
            mod = ob.modifiers.new("simplifier", "DECIMATE")
            mod.ratio = taux
    return tris, taux


def boite(pieces):
    pts = [ob.matrix_world @ v.co for ob in pieces for v in ob.data.vertices]
    return Vector([min(p[i] for p in pts) for i in range(3)]), Vector([max(p[i] for p in pts) for i in range(3)])


def placer_svd(pieces):
    """Le Dragounov, comme les fusils de blender/fusils.py : l'œil à
    l'origine, la bouche vers +x, l'axe de la lunette à ZL sous l'œil, son
    oculaire à 9 cm devant lui ; la droite du tireur vers -y. Long de
    1,225 m de la plaque de couche au cache-flamme. Dans le modèle
    d'origine, le fusil est le long de y, la bouche vers +y, le haut vers
    +z ; la lunette (le second maillage, m1) est la pièce la plus haute."""
    mn, mx = boite(pieces)
    echelle = 1.225 / (mx.y - mn.y)
    lunette = [ob for ob in pieces if ob.name.startswith("m1")]
    lmn, lmx = boite(lunette)
    pts = [ob.matrix_world @ v.co for ob in lunette for v in ob.data.vertices]

    def centre(tranche):
        sel = [p for p in pts if tranche(p.y)]
        a = Vector([min(p[i] for p in sel) for i in range(3)])
        b = Vector([max(p[i] for p in sel) for i in range(3)])
        return (a + b) / 2

    # L'axe : le centre de l'oculaire, à l'arrière, et celui de l'objectif.
    arriere = centre(lambda y: y < lmn.y + 0.01)
    avant = centre(lambda y: y > lmx.y - 0.01)
    print(f"axe de la lunette : {arriere} -> {avant}")
    # Redresser l'axe : la lunette, parfois un peu inclinée, devient
    # parallèle à x.
    axe = (avant - arriere).normalized()
    redresse = axe.rotation_difference(Vector((0, 1, 0))).to_matrix().to_4x4()
    m = (Matrix.Translation((0.09, 0, -0.075)) @ Matrix.Scale(echelle, 4) @ Matrix.Rotation(-math.pi / 2, 4, "Z")
         @ redresse @ Matrix.Translation(-Vector((arriere.x, lmn.y, arriere.z))))
    for ob in pieces:
        ob.data.transform(m)
    mn, mx = boite(pieces)
    print(f"placé : {tuple(round(x, 3) for x in mn)} -> {tuple(round(x, 3) for x in mx)}, échelle {echelle:.3f}")


def separer(ob, garder, nom):
    """Sépare de ob les faces dont le centre (dans le monde) satisfait
    garder, en un nouvel objet nommé nom, qui reçoit les mêmes propriétés ;
    renvoie le nouvel objet, ou None s'il n'y a pas de telle face."""
    mw = ob.matrix_world
    choisies = {f.index for f in ob.data.polygons if garder(mw @ f.center)}
    if not choisies:
        return None
    neuf = ob.copy()
    neuf.data = ob.data.copy()
    neuf.name = nom
    bpy.context.scene.collection.objects.link(neuf)
    for o, enlever in ((ob, choisies), (neuf, None)):
        bm = bmesh.new()
        bm.from_mesh(o.data)
        bm.faces.ensure_lookup_table()
        faces = [f for f in bm.faces if (f.index in choisies) == (enlever is not None)]
        bmesh.ops.delete(bm, geom=faces, context="FACES")
        bm.to_mesh(o.data)
        bm.free()
    return neuf


# Le bois lamellé-collé rouge du Dragounov (comme blender/fusils.py).
STRATIFIE = (0.42, 0.19, 0.09)


def bois_svd(pieces):
    """La crosse squelette, la poignée et le garde-main du Dragounov, en
    polymère noir dans le modèle d'origine, redeviennent du bois lamellé
    rouge, comme sur les fusils d'époque ; le chargeur et la boîte de
    culasse, noirs aussi, restent du métal sombre ; l'œilleton de la
    lunette, du caoutchouc."""
    for ob in list(pieces):
        if ob.name == "m0-plastique":
            # Derrière la boîte de culasse (x < 0,2), et le garde-main
            # (0,42 < x < 0,72), au plus 4 cm au-dessus de l'axe du canon.
            bois = separer(ob, lambda p: p.x < 0.2 or (0.42 < p.x < 0.72), "m0-bois-lamelle")
            if bois is not None:
                bois["peint"] = False
                bois["couleur"] = STRATIFIE
                bois["veine"] = 0.08
                bois["matiere"] = "bois"
                pieces.append(bois)
            ob.name = "m0-metal-sombre"
            ob["matiere"] = "metal"
            ob["brillant"] = 0.1
        elif ob.name == "m1-plastique":
            ob["matiere"] = "caoutchouc"
    # L'acier phosphaté de l'arme et le corps de la lunette sont sombres ;
    # la texture d'origine les fait gris clair.
    for ob in pieces:
        if ob.name in ("m0-metal", "m1-metal"):
            for d in ob.data.color_attributes["Peint"].data:
                r, g, b, a = d.color
                d.color = (r * 0.5, g * 0.5, b * 0.5, a)


def svd(pieces):
    placer_svd(pieces)
    bois_svd(pieces)


def poser(pieces, hauteur=None, tourner=0.0):
    """Un modèle posé au sol : centré sur l'origine, la base à z = 0,
    tourné de tourner (radians, autour de z) pour que l'avant regarde +x,
    et mis à la hauteur donnée (en m) s'il n'est pas à l'échelle."""
    mn, mx = boite(pieces)
    echelle = hauteur / (mx.z - mn.z) if hauteur else 1.0
    centre = Vector(((mn.x + mx.x) / 2, (mn.y + mx.y) / 2, mn.z))
    m = Matrix.Rotation(tourner, 4, "Z") @ Matrix.Scale(echelle, 4) @ Matrix.Translation(-centre)
    for ob in pieces:
        ob.data.transform(m)
    mn, mx = boite(pieces)
    print(f"gabarit : {mx.x - mn.x:.2f} de long, {mx.y - mn.y:.2f} de large, {mx.z - mn.z:.2f} de haut")


def matieres(pieces, regles):
    """Donne à chaque pièce la matière que regles associe à celle déduite
    de sa couleur (bois, metal, plastique)."""
    for ob in pieces:
        m = regles.get(ob["matiere"], ob["matiere"])
        ob["matiere"] = m
        ob["brillant"] = 0.2 if m == "metal" else 0.0


def soldat(pieces):
    """Le soldat en camouflage urbain : 1,78 m ; tout de toile, sauf le
    métal de son arme, que sa couleur ne distingue pas : toile aussi."""
    poser(pieces, hauteur=1.78, tourner=TOURNER.get("soldat", 0.0))
    matieres(pieces, {"metal": "toile", "bois": "toile", "plastique": "toile"})


def humvee(pieces):
    """Le Humvee M998 pick-up, à sa taille : la carrosserie de métal, les
    pneus et ce qui est noir, de caoutchouc."""
    poser(pieces, tourner=TOURNER.get("humvee", 0.0))
    matieres(pieces, {"bois": "metal", "plastique": "caoutchouc"})


# L'orientation de chaque modèle, pour que son avant regarde +x.
TOURNER = {"soldat": math.pi / 2, "humvee": 0.0}

PLACEMENTS = {"fusil-svd": svd, "homme-1": soldat, "homme-2": soldat, "pickup-1": humvee}


def main():
    args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
    if len(args) < 2:
        sys.exit("usage : blender -b --factory-startup -P blender/importer.py -- modele.glb nom [sources]")
    chemin, nom = args[0], args[1]
    dossier = args[2] if len(args) > 2 else os.path.join(os.path.dirname(__file__), "sources")
    c.scene_vide()
    pieces = importer(chemin)
    if nom in PLACEMENTS:
        PLACEMENTS[nom](pieces)
    tris, taux = simplifier(pieces)
    sc = bpy.context.scene
    g = Gltf(chemin)
    infos = g.doc.get("asset", {}).get("extras", {})
    for k in ("title", "author", "license", "source"):
        if k in infos:
            sc["origine_" + k] = infos[k]
    os.environ["VOLKOV_SOURCES"] = dossier
    sortie = os.path.join(dossier, nom + ".glb")  # pour le nom seulement
    c.enregistrer_source(sortie, 0.0, False)
    print(f"{nom} : {tris} triangles, simplifiés à {taux:.0%}, source dans {dossier}")


if __name__ == "__main__":
    main()
