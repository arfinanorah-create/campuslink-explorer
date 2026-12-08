# CampusLink Explorer
 
Projet de l'équipe Norah et Valérie, Ynov Nanterre, module Développement Web & Consommation d'API.
 
## 1. L'univers et les fonctions réalisées
 
**Univers** : le cinéma. Le site fait découvrir les films les mieux notés aux étudiants, à partir des données de l'API TMDB.
 
**Public visé** : les étudiants du campus qui cherchent un film à regarder.
 
### Socle
- S1 Pages : accueil (avec quelques chiffres), catalogue, fiche d'un film, à propos, page d'erreur. En-tête avec menu et pied de page communs.
- S2 Données : 4 routes TMDB décodées dans des structs Go.
- S3 Recherche : par titre et par titre original, sans tenir compte des majuscules.
- S4 Filtres : par genre et par note minimale. Ils se combinent et le formulaire garde les valeurs choisies.
- S5 Tri et pagination : 5 ordres de tri, 10, 20 ou 30 films par page. Les liens « Précédent » et « Suivant » gardent recherche, filtres et tri.
- S6 Robustesse : délai maximal de 5 secondes par appel, 400 (paramètre invalide), 404 (film ou adresse inconnus), 502 (API en panne), panique rattrapée.
- S7 Visualisation : graphique en barres SVG (films par genre) calculé par le serveur à partir des films filtrés.
- S8 Sécurité : `html/template` uniquement, entrées validées, jeton TMDB lu dans une variable d'environnement, aucune donnée personnelle collectée.
 
### Niveau +
- Cache : la collection de films est gardée 10 minutes en mémoire, et la liste des genres 1 heure.
 
### Bonus
- B1 : thème clair et sombre. Le site suit le réglage de l'appareil, en CSS seulement (`prefers-color-scheme`).
 
## 2. Prérequis et lancement
 
**Prérequis**
- Go 1.22 ou plus récent
- Un jeton d'accès TMDB (gratuit, compte sur themoviedb.org, section API, « jeton d'accès en lecture »)
 
**Lancer le site depuis un clone propre**
 
```
git clone https://github.com/arfinanorah-create/campuslink-explorer.git
cd campuslink-explorer
```
 
Définir le jeton (il n'est jamais écrit dans le dépôt) :
 
PowerShell (Windows) :
```
$env:TMDB_TOKEN="$env:TMDB_TOKEN = "eyJhbGciOiJIUzI1NiJ9.eyJhdWQiOiI1YjlhMTY0NDI1MzkwZmZmNjU1YWRiZDk2ZDVjZWI0NCIsIm5iZiI6MTc5NTcwMTE4OC4yMDQsInN1YiI6IjZiMDgzOWM0MTZhNzNlN2Q0ODdlMjNiZiIsInNjb3BlcyI6WyJhcGlfcmVhZCJdLCJ2ZXJzaW9uIjoxfQ.VcWbuGJWH-N0vm54UPkT7ipeZG1Cmd3Wh1CZumPipAA""
```
 
Bash (Linux, macOS) :
```
export TMDB_TOKEN="votre jeton"
```
 
Puis :
```
go run .
```
 
Le site est disponible sur http://localhost:8080. Pour changer de port, définir la variable `PORT`.
 
Sans `TMDB_TOKEN`, le site démarre mais les pages qui ont besoin de l'API affichent une erreur 502 ou des chiffres indisponibles.
 
## 3. Les routes du site
 
| Route | Paramètres | Rôle |
|---|---|---|
| `/` | aucun | Accueil et chiffres clés |
| `/catalogue` | `q` (texte, 100 caractères max), `genre` (numéro), `note_min` (0 à 10), `tri`, `par_page` (10, 20 ou 30), `page` (1 ou plus) | Catalogue avec recherche, filtres, tri et pagination |
| `/film` | `id` (nombre positif) | Fiche d'un film et films similaires |
| `/apropos` | aucun | Équipe et journal de bord |
| `/static/` | aucun | Fichiers CSS |
 
Valeurs possibles pour `tri` : `note_desc`, `note_asc`, `date_desc`, `date_asc`, `titre` (vide = ordre par défaut).
 
Toute autre adresse renvoie une page 404.
 
## 4. L'API utilisée
 
API : [The Movie Database (TMDB)](https://developer.themoviedb.org/docs), authentification par jeton Bearer gratuit.
 
Routes TMDB exploitées :
 
| Route TMDB | Usage |
|---|---|
| `/movie/top_rated` (5 pages de 20 films) | La collection de 100 films du catalogue |
| `/movie/{id}` | Le détail d'un film (fiche) |
| `/genre/movie/list` | La liste des genres (filtre et graphique) |
| `/movie/{id}/similar` | Les films similaires (6 au maximum) sur la fiche |
 
La recherche, les filtres, le tri et la pagination sont programmés en Go, sans utiliser les paramètres de l'API.
 
**Source des données** : TMDB. Ce site utilise l'API TMDB mais n'est ni approuvé ni certifié par TMDB. La mention figure dans le pied de page.
 
## 5. Scénario de test
 
La colonne « Résultat obtenu » est à remplir après avoir lancé chaque test.
 
| N° | Requête | Situation | Résultat attendu | Résultat obtenu |
|---|---|---|---|---|
| 1 | `/` | Cas normal | Accueil avec nombre de films, note moyenne et film le plus récent | OK : 100 films, note moyenne 8,4, film le plus récent « Wildwood : La prophétie de la forêt » (2026-10-22) |
| 2 | `/catalogue` | Cas normal | 20 films, page 1 sur 5, graphique affiché | OK : le catalogue s'ouvre |
| 3 | `/catalogue?q=zzzzzz` | Recherche sans résultat | « 0 film(s) trouve(s) » et message « Aucun film ne correspond » | OK : « 0 film(s) trouve(s) », message « Aucun film ne correspond a ta recherche. », « Page 1 sur 1 », et le graphique affiche « Pas de données pour le graphique. » au lieu de planter |
| 4 | `/catalogue?q=GODFATHER` | Recherche en majuscules | Les films dont le titre contient « godfather » sont trouvés | OK : 2 films trouvés (« Le Parrain », « Le Parrain, 2e partie »). La recherche en majuscules marche et trouve aussi grâce au titre original. Le graphique se met à jour (Crime 2, Drame 2) |
| 5 | `/catalogue?genre=18&note_min=8` | Deux filtres combinés | Seulement des drames notés 8 ou plus, formulaire pré-rempli | OK : 64 films trouvés, « Page 1 sur 4 », graphique cohérent (Drame 64). Toutes les notes affichées sont supérieures ou égales à 8,4. Le lien « Suivant » est `/catalogue?genre=18&note_min=8&page=2&par_page=20` : les deux filtres sont gardés |
| 6 | `/catalogue?genre=18&par_page=10&page=2` puis clic sur « Suivant » | Pagination avec filtre | Les liens gardent le genre et le nombre par page | OK : 64 films trouvés, 10 films par page, « Page 1 sur 7 ». Le lien « Suivant » est `/catalogue?genre=18&page=2&par_page=10` : le genre et le nombre par page sont gardés |
| 7 | `/catalogue?tri=note_asc` | Tri croissant | Les films les moins bien notés en premier | OK : 100 films, « Page 1 sur 5 ». La liste commence par des films notés 8,2 puis 8,3 (ordre croissant). Le lien « Suivant » est `/catalogue?page=2&par_page=20&tri=note_asc` : le tri est gardé |
| 8 | `/catalogue?page=abc` | Paramètre invalide | Page d'erreur 400 « Numero de page invalide » | OK : page d'erreur avec le titre « Erreur 400 », le site ne plante pas |
| 9 | `/catalogue?note_min=15` | Paramètre hors limites | Page d'erreur 400 sur la note minimale | OK : « Erreur 400 », message « La note minimale doit etre un nombre entre 0 et 10. » |
| 10 | `/catalogue?par_page=50` | Valeur non autorisée | Page d'erreur 400 sur le nombre par page | OK : « Erreur 400 », message « Le nombre par page doit etre 10, 20 ou 30. » |
| 11 | `/catalogue?page=999` | Page inexistante | Page d'erreur 404 | OK : « Erreur 404 », message « Cette page du catalogue n'existe pas. » |
| 12 | `/film?id=278` | Cas normal | Fiche du film, films similaires affichés | OK : fiche de « Les Évadés » (accroche, sortie 1994-09-23, 140 min, note 8,7, genres Drame et Crime, résumé), lien « Retour au catalogue » et 6 films similaires |
| 13 | `/film?id=999999999` | Film inconnu | Page d'erreur 404 « Ce film n'existe pas » | OK : « Erreur 404 », message « Ce film n'existe pas. » |
| 14 | `/film?id=abc` | Identifiant invalide | Page d'erreur 400 | OK : « Erreur 400 », message « Identifiant de film invalide. » |
| 15 | `/nimportequoi` | Adresse inconnue | Page d'erreur 404 | OK : « Erreur 404 », message « Cette page n'existe pas. » |
| 16 | `/catalogue` sans `TMDB_TOKEN` | API coupée | Page d'erreur 502, serveur toujours actif | OK : titre « Erreur 502 », message « Le service de films ne repond pas pour le moment ». Le terminal affiche « erreur API : variable TMDB_TOKEN manquante » à chaque requête et le serveur continue de tourner |
| 17 | `/` sans `TMDB_TOKEN` | API coupée | Accueil affiché avec « Les chiffres sont indisponibles » | OK : l'accueil s'affiche avec son menu, le texte de bienvenue et le lien « Voir le catalogue », et à la place des chiffres le message « Les chiffres sont indisponibles pour le moment. ». Aucune page cassée |
| 18 | `/apropos` | Cas normal | Page À propos avec l'équipe et le journal de bord | OK : la page affiche l'équipe (Norah, Valérie), les trois décisions du journal de bord et la section « Avec une semaine de plus », avec le menu et le pied de page communs |
 
## 6. Qui a fait quoi, et usage de l'IA
 
**Répartition du travail** :
- Norah a rédigé le README et créé le dépôt Git.
- Valérie a écrit le code du site et l'a envoyé à Norah, qui l'a ajouté au dépôt. Les commits apparaissent donc sous le nom de Norah, mais le code est de Valérie.
 
**Usage de l'IA** : nous avons utilisé l'assistant Claude pour nous aider à corriger des erreurs de compilation, à écrire du CSS (thème clair et sombre, pied de page) et à rédiger ce README et la page À propos.
Ce que nous avons vérifié : nous avons lancé le site et exécuté le scénario de test du point 5 dans Chrome, en comparant chaque résultat avec ce qui était attendu ; nous avons relu les textes proposés et retiré des fonctions que nous n'avons pas réalisées ; nous avons vérifié que le jeton TMDB n'est pas écrit dans le code.