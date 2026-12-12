"""Refait les modèles du jeu (.glb) à partir de leurs sources Blender (.blend),
retouchées à la main dans Blender.

    blender -b -P blender/exporter.py -- blender/sources internal/rendu/modeles [modele…]

Sans nom de modèle, tous les .blend du dossier sont exportés ; sinon,
seulement ceux qu'on nomme (rocher-1, pickup-1…). Chaque source garde ce
qu'il faut pour l'export (voir commun.enregistrer_source) : le nom du
modèle, l'ombre au sol, et s'il a une version enneigée, qui est refaite
aussi (rocher-1-neige.glb).

Dans Blender, on peut déplacer, déformer, ajouter des modificateurs ou des
objets : l'export applique tout. Les objets venus des scripts gardent leurs
propriétés (couleur, trame, veine, matiere…) et sont recuits au soleil du jeu ; un
objet ajouté sans propriété « couleur » garde les couleurs de sommets qu'on
lui a peintes, ou prend un gris neutre s'il n'en a pas. Pour changer la
couleur d'un objet des scripts, changer sa propriété « couleur » (panneau
Objet, Propriétés personnalisées).

Attention : « make modeles » et « make sources » refont les modèles et les
sources à partir des scripts, et écrasent les retouches.
"""

import glob
import os
import sys

import bpy

sys.path.insert(0, os.path.dirname(__file__))
import commun as c  # noqa: E402

args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
if len(args) < 2:
    sys.exit("usage : blender -b -P blender/exporter.py -- dossier_sources dossier_glb [modele…]")
sources, sortie, choisis = args[0], args[1], set(args[2:])
# L'export ne réenregistre pas les sources.
os.environ.pop("VOLKOV_SOURCES", None)

fichiers = sorted(glob.glob(os.path.join(sources, "*.blend")))
if not fichiers:
    sys.exit(f"aucun .blend dans {sources} : « make sources » les fabrique")
faits = 0
for f in fichiers:
    nom = os.path.splitext(os.path.basename(f))[0]
    if choisis and nom not in choisis:
        continue
    bpy.ops.wm.open_mainfile(filepath=f)
    sc = bpy.context.scene
    nom = sc.get("volkov_modele", nom)
    ombre = sc.get("volkov_ombre_sol", 0.0)
    c.exporter(os.path.join(sortie, nom + ".glb"), ombre_sol=ombre)
    if sc.get("volkov_neige"):
        c.exporter(os.path.join(sortie, nom + "-neige.glb"), ombre_sol=ombre, neige=True)
    faits += 1
manquants = choisis - {os.path.splitext(os.path.basename(f))[0] for f in fichiers}
if manquants:
    sys.exit(f"pas de source pour : {', '.join(sorted(manquants))}")
print(f"{faits} source(s) exportée(s) vers {sortie}")
