# Choix · Ultra Learning App

> Mes préférences, avant `/ztp-architect`, qui les reprendra. Chaque décision aura ensuite son ADR.

## Architecture

Choix : front + API séparés

Raison :

- **Mon expérience.** Quand je suis passé en front + API, j'ai trouvé ça très agréable, bien séparé, bien distinct. C'était beaucoup plus clair, pour moi comme pour la relecture, et encore plus pour la séparation ensuite.
- **La suite.** Mon but, à l'avenir, est d'avoir une application mobile.

Option écartée : monolithe full-stack

- Par expérience. J'ai commencé à travailler en monolithe, avec Symfony : il y en avait partout, le code était imbitable, et la maintenance n'était ni pratique ni agréable.
- C'était à mes débuts de développeur : je ne connaissais pas encore les design patterns et les architectures. Cela a pu jouer, mais mes expériences ont été très négatives.

### Gestion des droits

Choix : aux deux niveaux, le front et l'API sont tous les deux capables de gérer les droits.

Raison : mon objectif, dans un futur très lointain, est de faire du hors ligne.

Précision : l'API revérifie toujours chaque lecture et chaque écriture (règle commune de [stories.md](stories.md)). Le hors ligne reste hors périmètre du PRD.

### Dépôt

Choix : un seul et unique dépôt pour le front et l'API.

### Langage de l'API

Choix : Go

Raison :

- **Déploiement.** Il compile en un seul binaire, sans runtime ni `node_modules`. Les images Docker sont minuscules et le démarrage quasi instantané.
- **Concurrence.** Les goroutines exploitent tous les cœurs du processeur. Node exécute le code sur un seul thread, sauf à passer par des workers.
- **Performances.** Il est souvent nettement plus rapide sur du calcul et consomme moins de mémoire. L'équipe TypeScript a d'ailleurs choisi Go pour réécrire son propre compilateur.
- **Simplicité.** Le langage est petit, avec un formatage unique et des outils intégrés (tests, profilage, build). Le code d'un autre se lit facilement.
- **Stabilité.** La bibliothèque standard est riche, donc il y a moins de dépendances à maintenir, et la compatibilité entre versions est très bonne.

Option écartée : TypeScript

### Structure du code

Choix : un mix feature et couches, pour le front et l'API. Un dossier par feature, avec les mêmes couches dans chacun.

Raison : avec 61 stories, un agent trouve tout ce qui concerne une feature au même endroit, et chaque nouvelle feature reprend la même forme.

Option écartée : par couches seules. Le code d'une même feature serait dispersé dans tout le projet.

## Authentification

Choix : Authboss, une bibliothèque Go, dans l'API. Les sessions sont en base, pour pouvoir fermer toutes celles d'un compte quand le mot de passe change.

Raison : je ne veux pas écrire moi-même la gestion des mots de passe. Une bibliothèque existante couvre déjà l'inscription, la vérification de l'e-mail, le mot de passe oublié et Google. Je la garde dans l'API pour rester sur un seul binaire, sans service de plus à déployer et à maintenir.

Options écartées : un service séparé (Ory Kratos, Zitadel) ; tout écrire à la main.

À vérifier pendant `/ztp-architect` : l'usage d'Authboss depuis une application mobile.

## Autorisation

Choix : dans le code, dans la couche service de l'API. Les règles combinent le rôle (administrateur), le propriétaire (mon cours) et le lien entre personnes (élève de cette classe, partage accepté).

- L'API envoie les droits avec les données, et le front les applique à l'affichage. Les règles ne sont écrites qu'une fois.
- Un test échoue si une route ne déclare pas son contrôle de droits.

Raison : mes règles dépendent des classes, des établissements et des partages. Elles sont plus faciles à écrire, à relire et à tester en Go qu'en SQL. Elles sont à un seul endroit, et la future application mobile passera par la même API, donc par les mêmes contrôles.

Option écartée : les droits dans la base (RLS).

## Base de données

Choix : Postgres, chez un service géré. Le fournisseur se choisira avec `/ztp-architect`, en même temps que l'hébergement, de préférence dans une région en Europe à cause des données d'élèves.

Raison : mes données sont reliées entre elles : cours, leçons, classes, élèves, notes. Je prends un service géré pour ne pas m'occuper des sauvegardes et du serveur.

Options écartées : SQLite ou Turso ; une base NoSQL ; Postgres hébergé moi-même.

## ORM

Choix : pas d'ORM, mais sqlc. Le SQL est écrit à la main, et sqlc génère le code Go typé. Il lit le schéma dans les migrations, seul endroit où il est décrit.

Raison : je veux voir et relire le vrai SQL, avec des types générés qui suivent le schéma. Une colonne inventée par un agent est bloquée avant l'exécution.

Option écartée : un ORM Go (GORM, Ent).

## Migrations

Choix : goose.

- Créer une migration : `goose create <nom> sql`.
- L'appliquer : `goose up`, en local à la main, en production par la CI.

Raison : chaque changement de la base est un fichier versionné dans git, relu, puis appliqué par la CI. Personne ne touche la base de production à la main.

Règles :

- Une migration appliquée ne se modifie jamais. Une correction est une nouvelle migration.
- Une migration qui supprime des données est signalée et relue avant d'être appliquée.

Options écartées : des scripts maison ; Atlas.
