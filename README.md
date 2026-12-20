# Stock filaments

Petite application Windows pour savoir quelles bobines de filament Bambu Lab on a, où elles sont rangées et lesquelles sont chargées dans les imprimantes.

<img src="icon/logo-256.png" alt="Logo" width="96">

**[Télécharger pour Windows (zip)](https://github.com/Ciwil25/stock-filaments/raw/main/telechargement/Stock-filaments-Windows.zip)**

![L'étagère](docs/etagere.png)

## Ce qu'elle fait

- **Étagère** : tout le catalogue Bambu Lab en PLA et PETG (204 couleurs, 22 gammes, relevées sur la boutique Bambu Lab le 20 décembre 2026). On touche une bobine pour dire qu'on l'a, puis on règle le nombre avec − et +. On peut filtrer par matière, par gamme, par caisse, ou chercher un nom ou une référence.
- **Mes machines** : on ajoute ses imprimantes (A1 mini, A1, P1S, P2S, P3C, X1C, H2D, H3C…) et on indique quelle bobine est dans chaque emplacement de l'AMS ou en bobine externe. Sur l'étagère, ces bobines portent l'étiquette « dans P3C ».
- **Mes caisses** : on ajoute ses caisses de rangement, on leur donne une couleur et on y range ses bobines. Sur l'étagère, le petit numéro coloré en bas à gauche d'une bobine indique sa caisse.

## Aperçu

| Mes machines | Mes caisses |
|---|---|
| ![Mes machines](docs/machines.png) | ![Mes caisses](docs/caisses.png) |

*Captures avec un stock d'exemple.*

## Installation

1. Télécharger [`Stock-filaments-Windows.zip`](https://github.com/Ciwil25/stock-filaments/raw/main/telechargement/Stock-filaments-Windows.zip) (dossier `telechargement/`).
2. Le décompresser, puis double-cliquer sur `Stock filaments.exe`. Rien à installer.
3. Au premier lancement, Windows peut afficher « Windows a protégé votre ordinateur », car l'application n'est pas signée : cliquer sur « Informations complémentaires » puis « Exécuter quand même ».

L'application s'ouvre dans une fenêtre Microsoft Edge (déjà présent sur Windows), sans barre d'adresse.

## Où sont mes données ?

Tout reste sur l'ordinateur, sans compte ni abonnement :

- `Documents\Stock filaments\stock-filaments.json` : le stock, les machines et les caisses, enregistrés à chaque changement ;
- `Documents\Stock filaments\sauvegardes\` : une copie par jour, les 60 derniers jours sont gardés.

Les boutons « Exporter une sauvegarde » et « Importer une sauvegarde » permettent de garder une copie ailleurs ou de passer d'un ordinateur à l'autre.

## Compiler soi-même

Il faut [Go](https://go.dev/dl/) 1.24 ou plus récent :

```
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o "Stock filaments.exe" .
```

Sous Windows (PowerShell) : `$env:GOOS="windows"; go build -trimpath -ldflags "-H windowsgui -s -w" -o "Stock filaments.exe" .`

Pour tester l'interface sous Linux ou macOS : `go run .`, puis ouvrir http://127.0.0.1:47123/.

## Modifier l'application

Le projet est volontairement simple : toute l'interface est dans `web/index.html`, et `main.go` ne fait que l'afficher et enregistrer le fichier. Le fichier [CLAUDE.md](CLAUDE.md) décrit l'organisation du code, pour modifier l'application soi-même ou avec Claude Code.

## Avertissement

Projet personnel, sans lien avec Bambu Lab. Les noms et références des filaments et des machines viennent de la boutique Bambu Lab. Les teintes affichées sont approximatives : il vaut mieux se fier au nom et à la référence de l'étiquette.

## Licence

MIT : voir [LICENSE](LICENSE).
