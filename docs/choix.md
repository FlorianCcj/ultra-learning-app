# Choix · Ultra Learning App

> Mes préférences, reprises par `/ztp-architect` le 2 janvier 2027. Chaque décision a son ADR dans [decisions/](decisions/), qui fait foi.
>
> **Deux choix ont changé ce jour-là** : la base (Turso remplace Postgres) et l'hébergement (Vercel, d'abord écarté). L'ancien choix reste noté dans sa section.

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

### Front

Choix : React + Vite, en TypeScript

Raison : l'API est déjà en Go, le front n'a donc pas besoin d'un deuxième serveur. Vercel sert ses fichiers, à la même adresse que l'API ([ADR 010](decisions/010-hebergement-vercel.md)).

Option écartée : Next.js, l'exemple du formateur. Il ajoute un serveur Node. Je perds le rendu côté serveur, utile surtout pour la landing page, qui sera traitée avec le design system.

### Contrat de l'API

Choix : OpenAPI. Un fichier décrit chaque route, et les types du front en sont générés.

Raison : l'API est en Go et le front en TypeScript, ils ne partagent donc pas leurs types. Avec ce contrat, un écart entre les deux se voit à la compilation.

Option écartée : pas de contrat écrit, avec des types recopiés à la main dans le front.

### Structure du code

Choix : un mix feature et couches, pour le front et l'API. Un dossier par feature, avec les mêmes couches dans chacun.

Raison : avec 61 stories, un agent trouve tout ce qui concerne une feature au même endroit, et chaque nouvelle feature reprend la même forme.

Option écartée : par couches seules. Le code d'une même feature serait dispersé dans tout le projet.

## Authentification

Choix : Authboss, une bibliothèque Go, dans l'API. Les sessions sont en base, pour pouvoir fermer toutes celles d'un compte quand le mot de passe change.

Raison : je ne veux pas écrire moi-même la gestion des mots de passe. Une bibliothèque existante couvre déjà l'inscription, la vérification de l'e-mail, le mot de passe oublié et Google. Je la garde dans l'API, sans service de plus à déployer et à maintenir.

Options écartées : un service séparé (Ory Kratos, Zitadel) ; tout écrire à la main.

À vérifier pendant `/ztp-architect` : l'usage d'Authboss depuis une application mobile.

## Autorisation

Choix : dans le code, dans la couche service de l'API. Les règles combinent le rôle (administrateur), le propriétaire (mon cours) et le lien entre personnes (élève de cette classe, partage accepté).

- L'API envoie les droits avec les données, et le front les applique à l'affichage. Les règles ne sont écrites qu'une fois.
- Un test échoue si une route ne déclare pas son contrôle de droits.

Raison : mes règles dépendent des classes, des établissements et des partages. Elles sont plus faciles à écrire, à relire et à tester en Go qu'en SQL. Elles sont à un seul endroit, et la future application mobile passera par la même API, donc par les mêmes contrôles.

Option écartée : les droits dans la base (RLS).

## Base de données

Choix : SQLite chez Turso, un service géré, dans une région en Europe à cause des données d'élèves ([ADR 003](decisions/003-sqlite-turso.md)).

Raison : mes données sont reliées entre elles : cours, leçons, classes, élèves, notes. Je prends un service géré pour ne pas m'occuper des sauvegardes et du serveur. C'est aussi l'option la moins chère : de 0 à 5 $ par mois.

Options écartées : Postgres chez Neon ou Supabase ; une base NoSQL ; une base hébergée moi-même.

Remplace : Postgres, mon premier choix, qui écartait SQLite et Turso.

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

## E-mails

Choix : Resend, par SMTP.

Raison : je suis l'exemple du formateur.

- **E-mails transactionnels** : confirmation de compte, mot de passe oublié, invitations, notifications.
- **E-mails marketing** : non.
- **Domaine d'envoi** : pas encore de nom de domaine, à acheter avant le premier envoi à une autre personne que moi. Ce sera `mail.<domaine>`, avec SPF, DKIM et DMARC à configurer, et la région d'envoi `eu-west-1` (Irlande). En attendant, l'adresse de test de Resend n'écrit qu'à l'adresse de mon propre compte.
- **En local et en test** : Mailpit, un faux serveur SMTP, capture tout. Aucun envoi réel.
- **Code** : un seul module e-mail dans l'API. La clé est dans `.env`, jamais dans le dépôt.
- **Adresses invalides** : les rebonds sont suivis.

Services comparés le 1er janvier 2027 :

| Service | Gratuit | Données | Avis |
|---|---|---|---|
| **Resend** (retenu) | 100 par jour, 3 000 par mois | Stockées aux États-Unis, même avec une région d'envoi en Europe | L'exemple de la formation ; ses modèles React Email ne servent pas dans une API en Go |
| Scaleway Transactional Email | 300 par mois | Infrastructure dans l'UE | Le plus simple pour les données d'élèves |
| Brevo | 300 par jour | Non trouvé | Fait aussi le marketing, inutile ici |

À revoir avant d'ouvrir à un vrai établissement : des adresses d'élèves seront stockées aux États-Unis, et le RGPD n'est pas encore vérifié ([prd.md](prd.md)). Comme l'envoi passe par SMTP, changer de service touche surtout la configuration et le DNS.

## Tâches en arrière-plan

Choix : River, une bibliothèque Go.

Raison : la génération d'un cours est longue et les notifications sont programmées. River garde ses tâches dans la base, sans service de plus. Son support de SQLite est expérimental, et le worker tourne à part de l'API ([ADR 009](decisions/009-taches-river.md)).

Options écartées : Inngest, choisi dans la vidéo du formateur ; Redis.

## Fichiers

Choix : un stockage compatible S3, pour les documents déposés et les images. Le fournisseur se choisira au lot 3 ([ADR 011](decisions/011-fichiers-s3.md)).

Raison : les fichiers ne vont ni dans la base ni sur le disque du serveur, et le fournisseur reste remplaçable.

Options écartées : le disque du serveur ; la base de données.

## Hébergement

Choix : tout sur Vercel, dans un seul projet : le front, l'API et le worker ([ADR 010](decisions/010-hebergement-vercel.md)).

Raison : une seule plateforme à gérer.

- Région en Europe : Dublin.
- 50 € par mois au maximum pendant la phase de test, IA comprise ([prd.md](prd.md)).
- Déploiement automatique à la fusion dans `main` ([ADR 013](decisions/013-deploiement-automatique.md)).

Options écartées : Clever Cloud, Scaleway, Render, Fly.io.

Remplace : « à décider », avec Vercel écarté parce que pensé d'abord pour Next.js.

## Points ouverts

- **Fournisseur d'IA** : choisi au lot 3. Il faut la recherche Internet. Comparaison dans [architecture.md](architecture.md).
- **Stockage des fichiers** : fournisseur à choisir au lot 3.
- **Paiement** : fictif pendant la phase de test, le service se choisira plus tard.
