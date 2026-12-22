# Rapport d'avancement : interface graphique

## 1. Écran de configuration plus pratique

- **Graine :** un champ à taper directement, sans le sélectionner d'abord. Laissé vide, il choisit une graine au hasard, puis l'affiche dans l'en-tête et dans le terminal pour pouvoir rejouer la partie.
- **Valeurs :** on peut garder une flèche appuyée pour faire défiler une valeur plus vite.
- **Résumé des armées :** un aperçu montre la composition de chaque armée avant de lancer la partie.
- **Icônes :** symétrie, nombre d'armées, tours maximum et graine ont chacun une icône en pixel art.
- **Limite d'armées :** le nombre d'armées est limité par la symétrie (2 en verticale ou horizontale, 4 en double ou sans symétrie), comme en ligne de commande.
- **Erreurs en français :** si le moteur refuse une configuration (trop d'unités pour la carte, par exemple), le message s'affiche en français au lieu de faire planter le GUI.

## 2. Zoom et déplacement sur la carte

Le zoom et le glissement sont surtout utiles pour les grandes cartes.

- **La caméra reste sur la carte :** on ne peut pas la perdre en dézoomant ou en se déplaçant trop loin.
- **Le clic sur une unité marche à tous les niveaux de zoom.** Un glissement ne compte pas comme un clic.
- **Affichage plus rapide :** le terrain est dessiné une seule fois par partie, et non plus à chaque image.

## 3. Cible commune des armées S2 et S3

- **Viseur :** chaque armée qui a une cible commune affiche un viseur à sa couleur, sur l'ennemi qu'elle chasse.
- **Cible perdue :** quand plus aucun soldat ne voit la cible, le viseur passe en pointillés et devient plus transparent. Il reste à la dernière position connue, donc on voit ce que l'armée *croit*, et pas seulement ce qui est vrai.
- **Plusieurs armées sur la même cible :** chaque armée a son propre rayon de viseur, donc les cercles s'emboîtent sans se cacher.
- **S0 et S1 n'ont pas de viseur.** Le GUI ne regarde pas le nom de la stratégie : il affiche `Army.Target` du moteur.

## 4. Fiche d'une unité cliquée

- **Trait vers la cible :** l'unité est reliée au viseur de son armée.
- **Ligne Cible :** `Cible : Infanterie en (2, 7)`, `Cible perdue : Infanterie vers (4, 13)`, `Cible : aucune (exploration)` pour S2 et S3 sans cible, ou `Cible : pas de cible commune` pour S0 et S1.
- **Légende plus claire :** `Sombre : cachee | normal : vue | rouge : a portee`. Les cases normales sont celles que l'unité voit sans pouvoir tirer dessus.
- **Touche K, carte connue :** assombrit les cases que l'unité n'a jamais vues. En S1, S2 et S3, c'est la carte partagée de l'armée ; en S0, celle de l'unité seule. La fiche précise laquelle : `Carte connue (armee 2)` ou `Carte connue (unite seule)`. Le mode reste actif d'une unité à l'autre : on peut comparer directement une unité S0 et une unité S1.

## 5. Formation de S3

- **Losange de cohésion :** quand on clique sur une unité S3, le contour s'affiche autour du général, à la couleur de l'armée.
- **Ligne Formation dans la fiche :** `Formation : rayon 3, 1 soldat dehors`.
- **Rayon :** le GUI ne peut pas appeler `agents.cohesionRadius`, qui n'est pas exportée, et en garde donc une copie. Un test fait jouer le vrai moteur pour vérifier que les deux restent identiques : l'armée ne se regroupe qu'au-delà de *rayon + 4*. (plus tard : rendre la fonction publique pour que le GUI l'utilise directement)

## 6. Tests et vérifications

- **31 tests pour le GUI**, dans `cmd/gui/*_test.go`. Ils couvrent la configuration, la caméra, les clics, l'orientation des unités, les sprites, le viseur, la carte connue et la formation. Pour les lancer : `go test ./cmd/gui`.
