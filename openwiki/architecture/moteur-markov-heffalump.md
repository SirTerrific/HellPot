---
type: architecture
title: Moteur de chaînes de Markov (heffalump)
description: Comment le package heffalump fabrique le flux de texte infini envoyé aux robots, de la décompression du texte source à l'écriture dans la réponse HTTP, et comment il s'arrête quand le client part.
tags: [heffalump, markov, streaming, tarpit]
verified:
  - by: openwiki/0.11.0
    at: 2026-12-22T17:22:57.739Z
sources:
  - id: openwiki-source-a97afb7f0fe6ba7d781c5467
    resource: repo://heffalump/heffalump_test.go
  - id: openwiki-source-6225717d77c0df8b3a43d4df
    resource: repo://heffalump/heffalump.go
  - id: openwiki-source-db1e1e64f92e7e42faa4177e
    resource: repo://heffalump/markov.go
  - id: openwiki-source-e689a4a46f2ebef989178800
    resource: repo://internal/http/router.go
generated: { by: "claude-code", at: "2026-12-22T17:22:57.739Z" }
---

# Moteur de chaînes de Markov (heffalump)

Le package `heffalump` produit le contenu du piège : un flux de texte pseudo-aléatoire, sans fin, qui ressemble à du HTML. Il est issu du projet Heffalump de Carl Johnson (voir l'en-tête de [heffalump.go](../../heffalump/heffalump.go)). Il ne connaît ni HTTP ni la configuration, à l'exception du logger partagé. Son seul client est le gestionnaire de requêtes décrit dans [Serveur HTTP, routage et piège](serveur-http-et-routage.md).

## Initialisation : table construite une fois au démarrage

Au chargement du package, `init()` décompresse le texte source embarqué (`srcGz`, dans `src.go`) avec `unpack.Str` (`internal/unpack` : base64 puis gzip de la bibliothèque standard), puis construit `DefaultMarkovMap` et `DefaultHeffalump`. Le processus **panique** si la décompression échoue ou si le texte obtenu est vide : il n'y a pas de mode dégradé. La table est donc entièrement en mémoire avant que le serveur n'écoute, et elle est ensuite en lecture seule.

Le texte source est *La Naissance de la tragédie* de Nietzsche (en anglais), comme l'indique le [README](../../README.md).

## Structure de données

- `MarkovMap` associe une **paire** de tokens consécutifs (`tokenPair`) à la liste de tous les tokens qui ont suivi cette paire dans le texte. Les doublons sont conservés : un suffixe fréquent apparaît plusieurs fois, ce qui le rend plus probable.
- `Fill` lit le texte avec un `bufio.Scanner` dont la fonction de découpage est `ScanHTML`. Celle-ci renvoie soit un mot (délimité par des espaces ou par un `<`), soit une balise HTML entière de `<` à `>`. Les balises sont donc traitées comme des tokens, ce qui permet au texte généré de contenir de vraies balises.
- La paire de départ est `("", "")`.

## Génération

- `Get(w1, w2)` choisit un suffixe au hasard parmi ceux de la paire, avec `math/rand`. Ce n'est pas un générateur cryptographique, ce qui est assumé (commentaire `#nosec` pour gosec G404). Si la paire est inconnue, il renvoie la chaîne vide.
- `Reader()` renvoie un `io.Reader` propre à un flux : il enchaîne les appels à `Get` et **garde sa position** dans la chaîne (les deux derniers mots) d'une lecture à l'autre. Sans cela, le document recommençait par la même ouverture (`<!DOCTYPE ...`) tous les 4 Ko. Chaque mot est suivi d'un saut de ligne ; `p` est toujours rempli entièrement, et un mot qui ne tient pas est terminé par la lecture suivante. Il ne renvoie **jamais** d'erreur ni `io.EOF`. Un `Reader` ne doit pas être partagé entre goroutines ; la table derrière lui peut l'être. Parcourir toute la table coûte plus de CPU par octet que l'ancien code, qui restait sur les mêmes états.

Quand la chaîne atteint la fin du texte, `Get` renvoie des chaînes vides. D'après le code, l'état redevient alors `("", "")`, c'est-à-dire la paire de départ, et la génération reprend depuis le début du texte.

## Écriture dans la réponse : `WriteHell`

`WriteHell(bw *bufio.Writer)` écrit d'abord l'en-tête `<html>\n<body>\n`, puis appelle `io.Copy(bw, h.mm.Reader())`. Comme ce flux ne finit jamais, l'appel ne rend la main que lorsqu'une **écriture échoue**, c'est-à-dire en pratique quand le client s'est déconnecté. Il renvoie alors le nombre d'octets écrits et l'erreur de `io.Copy`.

Le routeur appelle `WriteHell` **une seule fois** par requête ; si une erreur est renvoyée il journalise `END_ON_ERR`, puis `FINISH`. Si le client part avant l'écriture complète de l'en-tête, l'erreur vient de l'écriture de l'en-tête (le `bufio.Writer` conserve son erreur). Voir [Journalisation](../operations/journalisation.md).

Une panique survenue pendant l'écriture est interceptée par un `recover` : elle est journalisée au niveau `error` avec le message `panic recovered!`, et ne fait pas tomber le processus ; `WriteHell` la renvoie alors comme erreur.

## Pas de pool de buffers

Une version antérieure gardait un `sync.Pool` de buffers de 100 Kio passé à `io.CopyBuffer`. Il n'était jamais utilisé : `*bufio.Writer` implémente `io.ReaderFrom`, donc la copie passait par son propre mécanisme. Le pool a été supprimé, puis le paramètre `buffsize` de `NewHeffalump`, devenu inutile. Aucune différence de sortie ni de logs. Voir [Limites de connexions et performance](../operations/limites-et-performance.md).

## Vérification

`heffalump_test.go` vérifie, avec un `Writer` qui échoue après une limite (simulation d'un client qui raccroche) : la fin sur erreur, un seul en-tête HTML, un document qui ne recommence pas à chaque lecture, et des mots coupés entre deux lectures correctement terminés. Il est exécuté par le Dockerfile et par la CI ([CI, sécurité et releases](../operations/ci-securite-et-releases.md)).
