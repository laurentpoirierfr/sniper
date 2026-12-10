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
"""

import json
import math
import random
import struct
import sys

import bmesh
import bpy
from mathutils import Vector, noise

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


def objet(nom, bm):
    """Crée un objet à partir d'un bmesh."""
    me = bpy.data.meshes.new(nom)
    bm.to_mesh(me)
    bm.free()
    ob = bpy.data.objects.new(nom, me)
    bpy.context.scene.collection.objects.link(ob)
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


def cylindre(nom, a, b, rayon, couleur, cotes=12):
    """Un cylindre de a à b."""
    a, b = Vector(a), Vector(b)
    axe = b - a
    bm = bmesh.new()
    bmesh.ops.create_cone(bm, cap_ends=True, segments=cotes, radius1=rayon, radius2=rayon, depth=axe.length)
    rot = Vector((0, 0, 1)).rotation_difference(axe.normalized()).to_matrix().to_4x4()
    bmesh.ops.transform(bm, matrix=rot, verts=bm.verts)
    bmesh.ops.translate(bm, verts=bm.verts, vec=(a + b) / 2)
    ob = objet(nom, bm)
    ob["couleur"] = couleur
    return ob


def sac(nom, centre, longueur, largeur, hauteur, lacet, couleur, graine):
    """Un sac de sable : un coussin bombé, affaissé et un peu cabossé, avec la
    couture et le pli du bout noué. lacet : rotation autour de la verticale, en °."""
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
    ob["lisse"] = True  # éclairage adouci, sans facettes
    ob["graine"] = graine
    return ob


def _rot_z(deg):
    from mathutils import Matrix
    return Matrix.Rotation(math.radians(deg), 3, "Z")


def cuire(ob, ombre_sol=0.0):
    """Cuit dans les couleurs des sommets la couleur de l'objet, son grain
    éventuel et l'éclairage du soleil ; ombre_sol : assombrit ce qui est
    près du sol (occlusion grossière), sur cette hauteur en m."""
    me = ob.data
    base = Vector(ob.get("couleur", (0.8, 0.8, 0.8)))
    trame = ob.get("trame", 0.0)
    veine = ob.get("veine", 0.0)
    graine = ob.get("graine", 0)
    lisse = ob.get("lisse", False)
    attr = me.color_attributes.new(name="Color", type="BYTE_COLOR", domain="CORNER")
    for poly in me.polygons:
        lum = 0.45 + 0.65 * max(0.0, poly.normal.dot(SOLEIL))
        for li in poly.loop_indices:
            sommet = me.vertices[me.loops[li].vertex_index]
            co = sommet.co
            if lisse:
                lum = 0.45 + 0.65 * max(0.0, sommet.normal.dot(SOLEIL))
            c = base.copy()
            if trame:
                c *= 1 + trame * noise.noise(co * 60 + Vector((graine, 0, 0)))
            if veine:  # veines du bois, dans le sens de la longueur (x)
                c *= 1 + veine * math.sin(co.y * 90 + 4 * noise.noise(co * Vector((2, 25, 25))))
            l = lum
            if ombre_sol > 0:
                l *= 0.6 + 0.4 * min(1.0, max(0.0, co.z / ombre_sol))
            c = c * l
            attr.data[li].color = (min(1, c.x), min(1, c.y), min(1, c.z), 1.0)
    me.color_attributes.active_color = attr


def exporter(chemin, ombre_sol=0.0):
    """Cuit l'éclairage de tous les objets, les réunit et exporte en glTF
    binaire, sans matériau : les couleurs sont dans les sommets."""
    obs = [o for o in bpy.context.scene.objects if o.type == "MESH"]
    for o in obs:
        cuire(o, ombre_sol)
    bpy.ops.object.select_all(action="DESELECT")
    for o in obs:
        o.select_set(True)
    bpy.context.view_layer.objects.active = obs[0]
    if len(obs) > 1:
        bpy.ops.object.join()
    ob = bpy.context.view_layer.objects.active
    ob.name = "modele"
    ob.data.calc_loop_triangles()
    sommets = 3 * len(ob.data.loop_triangles)
    if sommets > 65535:
        sys.exit(f"{chemin} : {sommets} sommets, plus que raylib n'en indexe")
    ecrire_glb(chemin, ob.data)
    args = sys.argv[sys.argv.index("--") + 1:]
    if len(args) >= 4:
        apercu(args[1], Vector(map(float, args[2].split(","))), Vector(map(float, args[3].split(","))))
    print(f"{chemin} : {len(ob.data.polygons)} faces, {sommets} sommets")


def ecrire_glb(chemin, me):
    """Écrit le maillage en glTF binaire : positions, couleurs des sommets et
    triangles, rien d'autre. L'exportateur glTF de Blender demande numpy,
    absent de certaines distributions ; le format est assez simple pour
    l'écrire directement. Repère glTF : Blender (x, y, z) -> (x, z, -y)."""
    couleurs = me.color_attributes.active_color.data
    pos, col, idx = bytearray(), bytearray(), bytearray()
    mini, maxi = [1e9] * 3, [-1e9] * 3
    n = 0
    for tri in me.loop_triangles:
        for li in tri.loops:
            v = me.vertices[me.loops[li].vertex_index].co
            p = (v.x, v.z, -v.y)
            mini = [min(a, b) for a, b in zip(mini, p)]
            maxi = [max(a, b) for a, b in zip(maxi, p)]
            pos += struct.pack("<3f", *p)
            col += bytes(round(255 * x) for x in couleurs[li].color)
            idx += struct.pack("<H", n)
            n += 1
    if len(idx) % 4:
        idx += bytes(2)
    binaire = bytes(pos + col + idx)
    vues = [(0, len(pos), 34962), (len(pos), len(col), 34962), (len(pos) + len(col), n * 2, 34963)]
    doc = {
        "asset": {"version": "2.0", "generator": "Le Carnet de Volkov, blender/commun.py"},
        "scene": 0,
        "scenes": [{"nodes": [0]}],
        "nodes": [{"mesh": 0, "name": me.name}],
        "meshes": [{"primitives": [{"attributes": {"POSITION": 0, "COLOR_0": 1}, "indices": 2, "mode": 4}]}],
        "buffers": [{"byteLength": len(binaire)}],
        "bufferViews": [{"buffer": 0, "byteOffset": o, "byteLength": l, "target": t} for o, l, t in vues],
        "accessors": [
            {"bufferView": 0, "componentType": 5126, "count": n, "type": "VEC3", "min": mini, "max": maxi},
            {"bufferView": 1, "componentType": 5121, "normalized": True, "count": n, "type": "VEC4"},
            {"bufferView": 2, "componentType": 5123, "count": n, "type": "SCALAR"},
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
