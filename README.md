# Coordination et concentration des forces : simulation multi-agent d'un combat tactique

## Descriptif

Deux équipes de X unités s'affrontent sur une carte 2D en grille comportant des obstacles qui bloquent les déplacements et les tirs. Chaque équipe compte X soldats (rapides, portée moyenne), Y tanks (lent, résistant, dégâts élevés) et Z camions (sans arme, ravitaille en munitions les alliés proches).

Chaque unité est un agent autonome exécuté dans sa propre **goroutine** : à chaque tick, elle reçoit sa perception locale (ennemis et alliés visibles, obstacles, messages), choisit une action (se déplacer, tirer, ravitailler, attendre) et l'envoie par **channel** à un contrôleur central. Celui-ci attend toutes les actions, résout les conflits dans un ordre déterministe et met à jour le monde, ce qui garantit des simulations reproductibles.

Les équipes suivent des stratégies de coordination croissante : **S0** individualiste (chacun vise l'ennemi le plus proche), **S1** partage des positions ennemies, **S2** concentration des tirs sur une cible commune, **S3** cohésion du groupe autour du tank.

Le backend est écrit en Go. Un client léger web ou lourd (ebiten) affiche la carte et le combat en temps réel (démarrer, pause, réinitialiser) ; un mode sans affichage enchaîne les simulations pour les expériences.

**Cadre théorique** : les lois de Lanchester (1916). Pour des combats en duels, la force d'une armée est proportionnelle à son effectif (loi linéaire) ; si les tirs se concentrent, elle l'est au carré de son effectif (loi carrée). La simulation permet de voir quelles règles individuelles font émerger l'une ou l'autre.

## Question

**À effectifs égaux, dans quelle mesure la coordination entre agents autonomes améliore-t-elle l'issue d'un combat, et jusqu'à quel désavantage numérique peut-elle compenser l'infériorité ?**

## Indicateurs clés

|Indicateur|Ce qu'il mesure|
|---|---|
|**Taux de victoire** (± intervalle de confiance, ≥ 200 runs par configuration)|Efficacité globale de chaque stratégie, en confrontation S0 à S3|
|**Survivants et PV restants** du vainqueur|Ampleur de la victoire, comparée aux prédictions de Lanchester|
|**Seuil de compensation** : effectif minimal (7 contre 6, 7 contre 5…) auquel l'équipe coordonnée gagne encore ≥ 50 %|Réponse directe à la seconde partie de la question|
|**Exposant de concentration p**, ajusté sur les courbes d'effectifs : dA/dt = −β·Bᵖ|0 ≈ duels (loi linéaire), 1 ≈ tirs concentrés (loi carrée)|
|**Tirs gaspillés** (sur une cible déjà condamnée) et **munitions consommées**|Coût de la coordination et rôle du ravitaillement|
|**Durée du combat**|Rapidité de la décision selon la stratégie|

## Lancer une partie

```
go run ./cmd/main --seed 42 --size 10 --obstacles 30 --symmetry vertical --strategies S0,S3
```

- `--seed` : graine de la partie (0 ou absent = aléatoire). Elle est toujours affichée : la relancer rejoue exactement la même partie.
- `--size` : la carte fait size × size cases, 8 minimum (défaut 10).
- `--obstacles` : pourcentage de cases obstacles, de 0 à 80 (défaut 30). Au-delà de ~40 %, la carte devient un réseau de couloirs étroits.
- `--symmetry` : `vertical` ou `horizontal` → 2 armées ; `double` → carte en 4 quarts identiques, de 2 à 4 armées (défaut `vertical`).
- `--strategies` : une stratégie par armée, parmi S0, S1, S2, S3 (défaut `S2,S2`). Ex. avec 4 armées : `--symmetry double --strategies S0,S1,S2,S3`.
- `--headless` : joue sans affichage et n'affiche que le résultat.
- `--games` : nombre de parties avec `--headless` (défaut 1), jouées en parallèle avec les graines seed, seed+1… Affiche un résumé (victoires par armée, matchs nuls, tours en moyenne). Ex. : `--headless --games 200 --strategies S0,S3`.

Tous les flags sont optionnels (`go run ./cmd/main --help` pour la liste).

### Exporter les résultats en CSV

Avec `--headless`, l'option `--csv fichier.csv` écrit une ligne par partie dans ce fichier. Si le fichier existe déjà, il est écrasé.

```
go run ./cmd/main --headless --games 200 --seed 1 --strategies S0,S2 --csv resultats_S0_S2.csv
go run ./cmd/main --headless --games 1000 --seed 1 --strategies S0,S3 --size 20 --obstacles 10 --csv resultats_S0_S3.csv
```

Le premier exemple est un essai rapide ; le second compare S0 et S3 sur 1000 parties, sur une carte plus grande et moins encombrée.

|Colonne|Sens|
|---|---|
|`seed`|graine de la partie (la relancer avec `--seed` rejoue la même partie)|
|`strategy1`, `strategy2`…|stratégie de chaque armée|
|`winner`|armée gagnante (1, 2…), 0 = nul|
|`turns`|nombre de tours joués|
|`reason`|raison de la fin de partie|
|`alive1`, `alive2`…|unités restantes de l'armée 1, de l'armée 2… (0 si elle est éliminée)|
|`hp1`, `hp2`…|PV restants au total de l'armée 1, de l'armée 2…|
|`size`, `obstacles`|taille de la carte et pourcentage d'obstacles réglés|

Avec 3 ou 4 armées, les colonnes `strategy3`, `alive3`, `hp3`… s'ajoutent.

Pour l'ouvrir dans Excel : Données > À partir d'un fichier texte/CSV, puis choisir l'encodage UTF-8 et le délimiteur virgule (sinon les accents de `reason` s'affichent mal).

### Paramètres de partie

Tous les paramètres d'une partie (carte, stratégies, composition des armées, nombre maximal de tours) sont dans `cmd/config`, avec leurs valeurs par défaut (`config.Default()`). Les flags ne font que modifier cette config.
