# CLAUDE.md

Notes pour Claude Code (et pour toute personne qui modifie ce projet).

## Le projet

Application Windows de suivi de stock de filaments Bambu Lab, en français. Un seul exécutable Go, sans installation :

- il démarre un petit serveur HTTP sur `127.0.0.1:47123` ;
- il ouvre l'interface dans sa propre fenêtre WebView2 (bibliothèque `github.com/jchv/go-webview2`, sans cgo ; données du composant dans `%LOCALAPPDATA%\StockFilaments\webview`), pour que l'épinglage à la barre des tâches épingle bien l'application ;
- si WebView2 manque, il se rabat sur une fenêtre Edge (ou Chrome) en mode `--app` avec un profil dédié dans `%LOCALAPPDATA%\StockFilaments\fenetre`, sinon sur le navigateur par défaut ;
- il s'arrête (`os.Exit`) dès que sa fenêtre se ferme ; en mode Edge ou navigateur, la page envoie `/api/bye` en se fermant (arrêt 3 s après, sauf nouveau signal de vie) et un signal de vie toutes les 3 s (arrêt après 15 s sans signal) ;
- si le port est déjà pris, l'application tourne déjà : il ouvre seulement une nouvelle fenêtre.

## Un projet fait pour être adapté

L'application a été faite pour l'atelier de son auteur (une P3C, des caisses en bois). Les personnes qui récupèrent le projet sont invitées à l'adapter entièrement à leur usage : renommer ou remplacer l'onglet « Mes caisses », ajouter des marques, des machines, des champs ou des onglets, changer la langue ou le style. Quand on te demande ce genre de changement :

- fais-le franchement, sans chercher à garder les choix de l'auteur, sauf ceux de la section « Conventions » qui protègent les données (identifiants, lecture des anciens fichiers, `esc()`) ;
- renommer un onglet ou un mot dans l'interface ne demande pas de renommer les clés du fichier de données (`boites`, `rangement`…) ; si tu les changes quand même, garde la lecture de l'ancien format dans `clean*()` ;
- pour une nouvelle marque de filament, ajoute des gammes dans `const C` avec un préfixe de marque dans le nom de gamme (par ex. `Polymaker PLA`) pour ne pas créer d'identifiants en double ;
- termine en refabriquant l'exécutable (voir « Compiler et tester ») et, si le dépôt en contient un, en remplaçant le zip de `telechargement/`.

## Fichiers

- `main.go` : serveur, enregistrement, ouverture de la fenêtre. `web/index.html` est intégré dans l'exe avec `go:embed`.
- `hide_windows.go` / `hide_other.go` : masquent la console des processus lancés sous Windows.
- `window_windows.go` / `window_other.go` : fenêtre WebView2 et icône de la fenêtre (logo `web/logo.png` intégré, posé avec `WM_SETICON`). Le fil principal est verrouillé (`runtime.LockOSThread`) pour la fenêtre.
- `web/index.html` : toute l'interface (HTML, CSS et JavaScript en un seul fichier, sans bibliothèque ni étape de build).
- `telechargement/Stock-filaments-Windows.zip` : l'exe prêt à l'emploi (avec LISEZMOI.txt et le logo), lié depuis le README. À reconstruire et remplacer à chaque nouvelle version.
- `docs/` : captures d'écran du README.
- `icon/` : logo (SVG source et PNG). Le logo est intégré à la page en favicon `data:` et sert d'icône de fenêtre.
- `rsrc_windows_amd64.syso` : icône et informations du fichier exe, liées automatiquement par `go build` pour Windows. Pour changer l'icône : `go run github.com/tc-hib/go-winres@v0.3.3 simply --icon icon/logo-256.png --manifest gui --product-name "Stock filaments" --arch amd64`.

## API locale (main.go)

Toutes les routes refusent un `Host` autre que `127.0.0.1:47123` ou `localhost:47123`, et toute requête non-GET sans l'en-tête `X-Stock: 1` (protection contre les autres sites).

- `GET /` : la page.
- `GET /api/stock` : le fichier JSON tel quel (ou `{"version":1,"stock":{}}` s'il n'existe pas).
- `PUT /api/stock` : remplace le fichier. Le corps doit contenir un objet `stock` ; tous les autres champs sont conservés tels quels. Écriture atomique (fichier `.tmp` puis renommage) ; avant la première écriture du jour, l'ancien fichier est copié dans `sauvegardes/stock-AAAA-MM-JJ.json` (60 gardés).
- `GET /api/info` : chemins du fichier et du dossier de sauvegardes.
- `POST /api/ping` : signal de vie de la page.
- `POST /api/bye` : la page se ferme.

Données : `Documents\Stock filaments\stock-filaments.json`. Journal : `journal.txt` dans le même dossier.

## Format du fichier de données

```json
{
  "version": 1,
  "saved": "2026-12-20T20:00:00+01:00",
  "stock": { "PLA Basic|10101": 3 },
  "machines": [ { "model": "P3C", "name": "", "u": [ { "t": "AMS 3P", "s": ["PLA Basic|10101", null, null, null, null, null, null] } ] } ],
  "boites": [ { "id": "b1", "name": "Caisse 1", "c": "#2f6fd6" } ],
  "rangement": { "PLA Basic|10101": "b1" }
}
```

L'identifiant d'une bobine est `"<gamme>|<référence>"`. **Ne pas le changer** pour une couleur existante : les fichiers des utilisateurs en dépendent. Les clés `boites` et `rangement` gardent ces noms (l'interface dit « caisses ») pour la même raison.

## Repères dans web/index.html

- `const C={...}` : le catalogue. Une gamme par clé, couleurs séparées par `;` au format `Nom|référence|#hex`. Pour une bobine bicolore ou dégradée : `#hex1/#hex2`. Les gammes dont le nom commence par `PETG` sont classées PETG, les autres PLA. Les teintes sont estimées à partir des noms.
- `const UT` : types d'unités de chargement et leur nombre d'emplacements (AMS, AMS 3P…).
- `const PRE` : modèles de machines et unités ajoutées par défaut.
- `const BC` : les 8 couleurs proposées pour les caisses.
- `S` : l'état (`st` stock, `ms` machines, `bx` caisses, `rg` rangement, plus filtres et onglet).
- `viewC` (étagère), `viewM` (machines), `viewB` (caisses) produisent le HTML de chaque onglet ; `render()` choisit l'onglet ; `spool()` dessine une bobine en SVG (badge `×2` en haut à droite, numéro de caisse en bas à gauche).
- `save()` / `push()` envoient l'état au serveur 400 ms après le dernier changement ; `load()` le relit au démarrage ; `clean*()` valident ce qui est lu ou importé.
- Un seul gestionnaire `click` sur `document`, aiguillé par les attributs `data-*` (`data-c` bobine, `data-act` actions des machines et caisses, `data-pk` choix dans la fenêtre de sélection…).

## Conventions

- Interface en français, tutoiement, termes « bobine », « caisse », « étagère ».
- Garder un seul fichier HTML sans dépendance externe obligatoire : l'application doit marcher hors ligne (la police Google est facultative, avec repli système).
- Toute valeur venant du fichier ou d'un import passe par `esc()` avant d'entrer dans du HTML.
- Après un changement de format, garder la lecture des anciens fichiers (voir `clean*()`).

## Compiler et tester

```
go vet ./... && GOOS=windows go vet ./...
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o "Stock filaments.exe" .
go run .   # sous Linux/macOS : ouvrir http://127.0.0.1:47123/ ; données dans ~/Documents/Stock filaments
```
