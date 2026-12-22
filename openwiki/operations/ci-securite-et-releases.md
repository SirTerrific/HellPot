---
type: operations
title: CI, sécurité et releases
description: Les trois workflows GitHub Actions du dépôt, les contrôles de sécurité automatiques, la mise à jour des dépendances par Dependabot, la procédure de publication par tag et la règle de nommage des versions.
tags: [ci, github-actions, securite, release, dependabot]
sources:
  - id: openwiki-source-79b37831c9c81206da1d88ec
    resource: repo://.github/dependabot.yml
  - id: openwiki-source-1bc83e59b3e3c64091f68169
    resource: repo://.github/workflows/docker.yml
  - id: openwiki-source-15f4e91280f1a3e266ffc6ab
    resource: repo://.github/workflows/go.yml
  - id: openwiki-source-6fc8389dad89bcb0319c264a
    resource: repo://.github/workflows/release-command.yml
  - id: openwiki-source-c34322bad84de7b6c0a25de1
    resource: repo://cmd/HellPot/HellPot.go
  - id: openwiki-source-f4868503981e3b707b159bb2
    resource: repo://internal/extra/banner.go
  - id: openwiki-source-e689a4a46f2ebef989178800
    resource: repo://internal/http/router.go
  - id: openwiki-source-012f2c78e3b1446dfc35803f
    resource: repo://Makefile
generated: { by: "claude-code", at: "2026-12-22T17:22:57.739Z" }
verified:
  - by: openwiki/0.11.0
    at: 2026-12-22T17:22:57.739Z
---

# CI, sécurité et releases

Trois workflows vivent dans `.github/workflows/`, plus la configuration Dependabot. Le dépôt n'utilise pas de secret personnalisé : la publication de l'image emploie le `GITHUB_TOKEN` du workflow.

## Workflows

| Fichier | Nom | Déclenchement | Rôle |
| --- | --- | --- | --- |
| [go.yml](../../.github/workflows/go.yml) | Vibe Check | tout push, et pull request vers `main` | Contrôles qualité et sécurité |
| [docker.yml](../../.github/workflows/docker.yml) | Docker (GHCR) | push sur `main`, tag `v*`, pull request vers `main`, manuel, et chaque lundi à 06:00 UTC | Construit et publie l'image : voir [Image Docker](docker-et-publication.md) |
| [release-command.yml](../../.github/workflows/release-command.yml) | Build and Release | création d'une release GitHub | Binaires multi-plateformes, sans déclenchement manuel |

## Contrôles du workflow « Vibe Check »

Dans l'ordre : `go vet`, `gosec`, `go test -race`, `go build`, `govulncheck`. Le workflow utilise la **dernière version stable de Go** (`go-version: stable`) et non la version minimale déclarée dans `go.mod`. Le choix est délibéré : installer exactement Go 1.26.0 faisait échouer `govulncheck` sur 13 vulnérabilités connues de la bibliothèque standard, corrigées dans les versions correctives suivantes. L'image Docker (`golang:1.27`) et les binaires de release (version par défaut de l'action, la dernière) utilisent eux aussi un Go à jour. Quiconque compile depuis les sources avec exactement 1.26.0 produit un binaire concerné : la dernière version corrective est recommandée. `gosec` et `govulncheck` sont installés à chaque exécution avec `@latest` : ils ne sont **pas épinglés**, ce qui garde leurs bases de règles à jour mais peut faire échouer le workflow sans qu'aucun code n'ait changé.

`gosec` signale la règle G115 (conversion d'entier) sur le tirage aléatoire de la bannière ; la ligne concernée de `internal/extra/banner.go` porte un commentaire `#nosec G115` qui explique que la liste de mots est courte et fixe, donc que sa longueur ne s'approche jamais de `MaxUint32`.

De même, `internal/unpack/unpack.go` porte `#nosec G110` (bombe de décompression) : l'entrée est une constante embarquée dans le binaire, jamais une donnée d'utilisateur.

Les tests, exécutés avec le détecteur de concurrence, couvrent [heffalump](../architecture/moteur-markov-heffalump.md), la configuration, la bannière, `internal/unpack` et le format des lignes de log d'une requête (`internal/http/logformat_test.go`). Le test de changement de propriétaire des logs ne s'exécute que sous root, donc dans le build Docker. Le Dockerfile rejoue `go vet` et `go test` avant de compiler.

## Mise à jour des dépendances

Dependabot ouvre des pull requests groupées : modules Go et GitHub Actions chaque jour, images de base Docker chaque semaine. Le workflow Docker est lui aussi reconstruit chaque lundi, ce qui reprend les correctifs de la base distroless et de Go même quand aucun commit n'a eu lieu.

## Publier une version

1. Choisir un tag qui commence par **un caractère de préfixe**, en pratique `v1.2.3`. Le programme retire le premier caractère de la version fournie par le linker : un tag `1.2.3` s'afficherait `.2.3`.
2. Pousser le tag : le workflow Docker publie les tags d'image versionnés.
3. Créer la release GitHub à partir de ce tag : le workflow « Build and Release » compile et attache les binaires, avec leur somme SHA-256. Règle du projet : chaque changement de code poussé sur `main` reçoit un nouveau tag `vX.Y.Z` et sa release, afin que binaires et image Docker soient reconstruits ; sans commit depuis le dernier tag, aucun tag n'est créé.

L'action `wangyoucao577/go-release-action` est **épinglée au commit** `481a2c1a0f1be199722e3e9b74d7199acafc30a8` (commentaire `# v1.53`) et non à un tag mobile, car l'action reçoit un jeton `GITHUB_TOKEN` en écriture. Le workflow n'a plus de déclencheur `workflow_dispatch` : il ne se lance qu'à la création d'une release. Dependabot proposera les montées de version de cette action avec leur nouveau SHA.

Matrice des binaires : Linux, Windows, macOS (darwin) et FreeBSD en `386`, `amd64`, `arm64`, sauf darwin/`386` et windows/`arm64`. Les binaires sont compilés sans CGO et reçoivent le nom du tag dans `main.version`. Dans le projet d'origine, le workflow y plaçait la référence git complète (`refs/tags/...`), ce qui donnait une version erronée à l'affichage ; le fork utilise le nom du tag.

La version affichée par `--banner` est donc le tag sans son premier caractère ; sans tag, c'est le hash court du commit ou `dev`. Le Makefile suit la même logique : `make build` prend le dernier tag git trié par version. Voir aussi [Vue d'ensemble](../architecture/vue-densemble.md).

## Limites de confiance

- **`X-Real-IP` est cru tel quel.** HellPot lit l'IP du client dans l'en-tête configuré par `real_ip_header` sans en vérifier l'origine. Exposé directement sur Internet, un client peut donc falsifier le `REMOTE_ADDR` journalisé. Le service doit être derrière un reverse proxy qui écrase cet en-tête, ou sur un réseau interne. Voir [Serveur HTTP](../architecture/serveur-http-et-routage.md).
- L'image s'exécute avec l'utilisateur non-root `65532` (`distroless:nonroot`) et n'a besoin d'aucune capability ni d'un système de fichiers inscriptible hors `/logs`.
- Le dépôt n'a pas de fichier `SECURITY.md` : les vulnérabilités connues des dépendances sont détectées automatiquement par `govulncheck`.
