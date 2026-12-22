---
type: configuration
title: Chargement de la configuration, options et variables d'environnement
description: D'où HellPot lit sa configuration (fichier TOML, variables HELLPOT_, options de ligne de commande), dans quel ordre, pourquoi les valeurs par défaut disparaissent avec -c, et les particularités connues du code.
tags: [configuration, toml, variables-environnement, cli, koanf]
sources:
  - id: openwiki-source-c239e6e06e2b1ec445a5f81f
    resource: repo://docker_config.toml
  - id: openwiki-source-499d45fbdac8421cc7917be2
    resource: repo://internal/config/arguments.go
  - id: openwiki-source-ed952cc20b88f9a9e8bbf0c3
    resource: repo://internal/config/config_test.go
  - id: openwiki-source-a8910515ddd14810ad43f5c1
    resource: repo://internal/config/config.go
  - id: openwiki-source-871a8611f939f64b133e20a8
    resource: repo://internal/config/defaults.go
  - id: openwiki-source-cd862ac729c594a324d155a6
    resource: repo://internal/config/help.go
generated: { by: "claude-code", at: "2026-12-22T18:13:46.778Z" }
verified:
  - by: openwiki/0.11.0
    at: 2026-12-22T18:13:46.778Z
---

# Chargement de la configuration, options et variables d'environnement

Tout le code est dans `internal/config` ([config.go](../../internal/config/config.go), [defaults.go](../../internal/config/defaults.go), [arguments.go](../../internal/config/arguments.go), [globals.go](../../internal/config/globals.go), [help.go](../../internal/config/help.go)). La bibliothèque est koanf (importée sous le nom `viper`, instance `snek`). Le résultat est un ensemble de **variables globales** (`HTTPBind`, `Paths`, `MaxConnsPerIP`...) que les autres packages lisent directement : voir [Vue d'ensemble](../architecture/vue-densemble.md).

## Couches de configuration

Dans l'ordre d'application, la dernière couche gagne :

1. **Valeurs par défaut intégrées** (`defOpts`), dans les deux modes.
2. **Fichier TOML**.
3. **Variables d'environnement `HELLPOT_*`**, dans les deux modes.
4. **Options `-v`, `-vv`, `--nocolor`**, qui ne peuvent qu'activer quelque chose.

## Sans `-c` : recherche du fichier

`Init()` applique d'abord les valeurs par défaut, puis choisit un fichier :

1. `/etc/HellPot/config.toml`, s'il existe (jamais sous Windows) ;
2. sinon `config.toml` dans le répertoire de configuration utilisateur (`os.UserConfigDir()`, sous-dossier `HellPot`, créé au besoin) ;
3. repli sur `./config.toml` seulement si aucun répertoire utilisateur n'est déterminable.

Si le fichier choisi est **absent**, HellPot affiche « No configuration file found, writing new configuration file... », écrit un nouveau fichier (droits `0600`) à l'emplacement du répertoire utilisateur à partir des valeurs par défaut, puis le charge. Si le fichier existe mais **ne se lit pas** (erreur de syntaxe), HellPot affiche l'erreur et quitte avec le code 1 : il n'écrase jamais le fichier. Une erreur d'écriture ou de chargement termine aussi le processus avec le code 1.

## Avec `-c`

`-c <fichier>` (ou `--config`) charge le fichier par-dessus les valeurs par défaut, déjà appliquées par `setDefaults()` au début de `Init()`. Toute clé absente du fichier garde donc sa valeur par défaut.

- `--genconfig` écrit les valeurs par défaut dans `./config.toml` puis quitte, avec ou sans `-c`.
- Un `-c` sans fichier après lui est une erreur fatale ; un fichier illisible aussi.
- `-c` peut être répété : chaque fichier est fusionné par-dessus le précédent. C'est ce qui se produit dans l'image Docker quand on ajoute `-c` aux arguments : l'entrypoint charge déjà `/config`.

## Variables d'environnement

`associateExportedVariables` charge les variables préfixées `HELLPOT_` **après** le fichier, dans les deux modes. Transformation du nom : retrait du préfixe, minuscules, puis `__` devient un caractère réservé, chaque `_` restant devient `.`, et le caractère réservé redevient `_`. Autrement dit : un `_` sépare les niveaux, `__` représente un `_` du nom de la clé.

| Clé | Variable |
| --- | --- |
| `http.bind_addr` | `HELLPOT_HTTP_BIND__ADDR` |
| `http.router.catchall` | `HELLPOT_HTTP_ROUTER_CATCHALL` |
| `logger.docker_logging` | `HELLPOT_LOGGER_DOCKER__LOGGING` |
| `performance.max_conns_per_ip` | `HELLPOT_PERFORMANCE_MAX__CONNS__PER__IP` |

Un test (`TestMaxConnsPerIPFromEnv`, [config_test.go](../../internal/config/config_test.go)) fixe `HELLPOT_PERFORMANCE_MAX__CONNS__PER__IP=100`, appelle `associateExportedVariables` et vérifie que `MaxConnsPerIP` vaut 100. Le déploiement Docker derrière un reverse proxy dépend de cette variable : si la correspondance casse, la limite retombe silencieusement à 10.

## Correspondance clé vers variable globale

`processOpts` copie chaque clé dans une variable : `http.bind_addr` (`HTTPBind`), `http.bind_port` (`HTTPPort`), `http.real_ip_header` (`HeaderName`), `logger.console_time_format` (`ConsoleTimeFormat`), `deception.server_name` (`FakeServerName`), `http.router.paths` (`Paths`), `http.uagent_string_blacklist` (`UseragentBlacklistMatchers`), `http.use_unix_socket`, `logger.debug`, `logger.trace`, `logger.nocolor`, `logger.docker_logging`, `http.router.makerobots`, `http.router.catchall`, `performance.restrict_concurrency`, `performance.max_workers`. Cas particuliers traités après :

- `max_conns_per_ip` et `max_workers` : la valeur doit être un entier positif ou nul ; sinon HellPot s'arrête avec le code 1 (auparavant, une valeur illisible valait 0).
- `paths` : le `/` initial de chaque chemin est retiré et les doublons supprimés.
- Socket Unix : `unix_socket_path` et `unix_socket_permissions` ne sont lus que si `use_unix_socket` est vrai. Les permissions sont interprétées en **octal** ; une valeur invalide (par exemple `0o666`) est une erreur fatale : HellPot affiche le message et quitte avec le code 1. `logger.directory` n'est lu que par `prepLogDir`, au démarrage du logger.

## Valeurs par défaut

Sans `-c` : debug actif, trace inactif, `use_date_filename` actif, `docker_logging` inactif, `console_time_format` `3:04PM`, écoute `127.0.0.1:8080`, `real_ip_header` `X-Real-IP`, socket Unix désactivé (`/var/run/hellpot`, permissions `0666`), `catchall` inactif, `makerobots` actif, `paths` `wp-login.php` et `wp-login`, liste noire `Cloudflare-Traffic-Manager`, `restrict_concurrency` inactif, `max_workers` 256, `max_conns_per_ip` 10, `server_name` `nginx`.

## Configuration de l'image Docker

[docker_config.toml](../../docker_config.toml) est chargé avec `-c`, par-dessus les valeurs par défaut. Il fixe : `server_name` `nginx`, écoute `0.0.0.0:8080`, `real_ip_header` `X-Real-IP`, liste noire `Cloudflare-Traffic-Manager` et `curl`, `catchall` actif, `debug` et `trace` à `false`, répertoire de logs `/logs/`, `nocolor` actif, `use_date_filename` actif. Tout le reste (par exemple `makerobots`, `docker_logging`) garde sa valeur par défaut. Voir [Image Docker](../operations/docker-et-publication.md).

## Options de ligne de commande

`argParse` utilise le paquet `flag` de la bibliothèque standard : `-v` ou `--debug`, `-vv` ou `--trace`, `--nocolor`, `--banner`, `--genconfig` activent un booléen (une valeur comme `--debug=false` est refusée) ; `-c` ou `--config` (aussi sous la forme `--config=fichier`) charge un fichier ; `-h` ou `--help` affiche l'aide (texte fixe dans `help.go`, avec la version réelle) puis quitte avec le code 0. Une option inconnue ou un argument isolé arrête HellPot avec le code 1.

- `--genconfig` écrit `./config.toml` (droits `0600`), puis le processus quitte avec le code 0.
- Les variables d'environnement `HELLPOT_HTTP_ROUTER_PATHS` et `HELLPOT_HTTP_UAGENT__STRING__BLACKLIST` sont lues comme des listes séparées par des virgules. Les éléments sont débarrassés de leurs espaces et les éléments vides sont supprimés (`curl,` donne `["curl"]`), pour ces deux listes quelle que soit leur source : un élément vide dans la liste noire de User-Agent correspondrait à toutes les requêtes.
- Le niveau global de zerolog est fixé à la fin de `associateExportedVariables`, appelée par `config.Init()` : info par défaut, debug avec `-v` (ou la clé `debug`), trace avec `-vv` (ou la clé `trace`), qui l'emporte. Avec `debug = false` et `trace = false`, les lignes debug et trace ne sont donc pas écrites. Voir [Journalisation](../operations/journalisation.md).
