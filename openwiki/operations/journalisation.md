---
type: operations
title: Journalisation et format des logs
description: Comment HellPot écrit ses logs (JSON zerolog dans un fichier ou sur stdout, console lisible), le nom du fichier, le catalogue des messages et de leurs champs, et la contrainte de ne pas changer ce format.
tags: [logs, zerolog, json, observabilite, compatibilite]
sources:
  - id: openwiki-source-c34322bad84de7b6c0a25de1
    resource: repo://cmd/HellPot/HellPot.go
  - id: openwiki-source-bb1ebe868e35e9e500714501
    resource: repo://Dockerfile
  - id: openwiki-source-499d45fbdac8421cc7917be2
    resource: repo://internal/config/arguments.go
  - id: openwiki-source-a8910515ddd14810ad43f5c1
    resource: repo://internal/config/config.go
  - id: openwiki-source-091ee1219a9d0c94513b0e00
    resource: repo://internal/config/logger.go
  - id: openwiki-source-3a557b8dd2f728f27245ccf2
    resource: repo://internal/config/privdrop_linux.go
  - id: openwiki-source-a9ca8194716b05765ae68c77
    resource: repo://internal/http/robots.go
  - id: openwiki-source-e689a4a46f2ebef989178800
    resource: repo://internal/http/router.go
generated: { by: "claude-code", at: "2026-12-22T17:22:57.739Z" }
verified:
  - by: openwiki/0.11.0
    at: 2026-12-22T17:22:57.739Z
---

# Journalisation et format des logs

Les logs sont la sortie principale de HellPot : chaque bot piégé y laisse une trace, souvent exploitée par un collecteur externe (Splunk, SCOM...). **Le format est donc un contrat de compatibilité** : toute modification des clés, des niveaux, du texte des messages ou de l'ordre des champs doit être évitée. Voir [Fork et compatibilité](../guides/fork-et-compatibilite.md).

## Initialisation

`StartLogger` ([logger.go](../../internal/config/logger.go)) est appelé une fois, au démarrage, par `cmd/HellPot` (voir [Vue d'ensemble](../architecture/vue-densemble.md)). Il construit un logger zerolog avec horodatage et le range dans une variable globale que tous les packages lisent avec `GetLogger()`.

Deux modes :

- **Mode normal** : un fichier de log JSON est ouvert (création si besoin, ajout à la fin, droits `0666` sous réserve de l'umask), **et** la console reçoit une version lisible (`ConsoleWriter`, format d'heure `console_time_format`, couleurs sauf `nocolor`).
- **Mode `docker_logging`** : le JSON est écrit uniquement sur la sortie standard. Aucun fichier, aucune couleur. C'est le mode pensé pour `docker logs` et les collecteurs qui lisent stdout. Dans ce mode, la ligne de démarrage qui nomme le fichier de log affiche `/dev/stdout`.

## Fichier de log

- **Répertoire** : `logger.directory`, ou à défaut `$HOME/.local/share/HellPot/logs`. Il est créé avec les droits `0750`. L'image Docker utilise `/logs/`.
- **Nom** : `HellPot.log`, ou avec `use_date_filename` `HellPot_<date>.log`, où la date est le format RFC822 de l'heure de **démarrage** dont les espaces deviennent `_` et les `:` deviennent `-`, par exemple `HellPot_03_Oct_26_20-56_EDT.log`. Le nom est fixé une fois : un processus de longue durée écrit toujours dans le même fichier, et chaque redémarrage en crée un nouveau.
- **Fuseau** : celui du processus, donc la variable `TZ` en conteneur. Il apparaît dans le nom du fichier et dans le champ `time` de chaque ligne.
- Si le fichier ne peut pas être créé (dossier en lecture seule ou appartenant à un autre utilisateur), HellPot affiche « WARNING: cannot create log file, logging to console only » et continue sans fichier : la ligne de démarrage `caller: "logger"` indique alors `(console only)` et les logs ne sont visibles que sur la console (`docker logs`).
- **Propriétaire (Linux, image Docker)** : juste avant d'ouvrir le fichier, un processus root dont la variable `PUID` est définie donne les fichiers `HellPot*` du répertoire (et le répertoire seulement s'il ne contient rien d'autre) à `PUID`:`PGID`, puis passe sous cet utilisateur. L'image définit `PUID=65532` et `PGID=65532`, donc un dossier de l'hôte appartenant à root reçoit quand même les logs. En cas d'échec (capabilities `CHOWN`, `SETUID` ou `SETGID` retirées), HellPot affiche un avertissement `WARNING: cannot give ... to PUID` ou `WARNING: cannot switch to PUID, still running as root` et continue. Voir [Image Docker](docker-et-publication.md).

## Catalogue des messages

Une ligne JSON a toujours `level`, ses champs propres, `time`, puis `message`. Les champs de requête sont en majuscules.

| Message | Niveau | Émetteur | Champs |
| --- | --- | --- | --- |
| nom du fichier de configuration | info | démarrage | `caller: "config"`, `file` |
| chemin du fichier de log | info | démarrage | `caller: "logger"` |
| `debug enabled` | debug | démarrage | `caller: "logger"` |
| `trace enabled` | trace | démarrage | `caller: "logger"` |
| `Add route: <chemin>` | trace | routeur | `caller: "router"` |
| `Catch-All mode enabled...` | trace | routeur | |
| `Listening and serving HTTP...` | info | routeur | `caller` : adresse TCP ou chemin du socket |
| `unix_socket_path configuration directive appears to be empty` | fatal | routeur | |
| `NEW` | info | requête piégée | `USERAGENT`, `REMOTE_ADDR`, `URL` |
| `FINISH` | info | fin de requête | mêmes champs, plus `BYTES` et `DURATION` (millisecondes) |
| `END_ON_ERR` | trace | fin de requête | mêmes champs, plus `error` |
| `Ignoring useragent` | trace | liste noire | `USERAGENT`, `REMOTE_ADDR`, `URL` |
| `SERVE_ROBOTS` | debug | `robots.txt` | mêmes champs, plus `PATHS` |
| `SERVE_ROBOTS_ERROR` | error | `robots.txt` | mêmes champs, plus `error` |
| `panic recovered!` | error | heffalump | `caller` : la valeur de la panique |
| `Shutting down server...` | warn | arrêt | |
| `HTTP error` | fatal | arrêt | `error` |

`caller` s'ajoute aussi aux lignes de requête (valeur : le chemin) quand `trace` est activé.

Les messages internes de fasthttp passent par le même logger (`Logger: log` dans la configuration du serveur) et sortent au niveau **debug**, avec le texte de la bibliothèque comme `message` : par exemple `error when serving connection ...` ou `The number of connections from <ip> exceeds MaxConnsPerIP=<n>`, ce dernier signalant un client refusé en HTTP 429. Voir [Limites de connexions et performance](limites-et-performance.md). Le texte de ces messages vient de fasthttp et peut changer d'une version à l'autre de la bibliothèque.

## Niveaux : debug et trace

Le niveau global de zerolog est fixé à la fin de `config.Init()` : **info** par défaut, **debug** avec `debug = true` (ou `-v`/`--debug`), **trace** avec `trace = true` (ou `-vv`/`--trace`), qui l'emporte. Avec `debug = false` et `trace = false`, seules les lignes info, warn, error et fatal sont écrites : ni les lignes `DBG`/`TRC` du catalogue, ni les messages de fasthttp (dont les refus HTTP 429). Dans le projet d'origine ces options ne pouvaient que relever le niveau, et les lignes debug et trace étaient écrites même à `false` ; le fork a corrigé ce comportement. Voir [Chargement de la configuration](../configuration/chargement-et-reference.md).

## Exemple

```json
{"level":"info","USERAGENT":"Mozilla/5.0","REMOTE_ADDR":"1.2.3.4","URL":"/wp-login.php","time":"2026-10-03T22:00:36Z","message":"NEW"}
{"level":"info","USERAGENT":"Mozilla/5.0","REMOTE_ADDR":"1.2.3.4","URL":"/wp-login.php","BYTES":179549,"DURATION":15.914698,"time":"2026-10-03T22:00:36Z","message":"FINISH"}
```

`REMOTE_ADDR` est la valeur de l'en-tête `real_ip_header` si elle est présente, sinon l'adresse du pair : voir [Serveur HTTP](../architecture/serveur-http-et-routage.md). En mode socket Unix il n'y a pas d'adresse de pair : `REMOTE_ADDR` vaut alors `0.0.0.0` sauf si le reverse proxy envoie l'en-tête.

Le test `internal/http/logformat_test.go` fixe le texte exact des lignes JSON `NEW` et `FINISH`.
