# Architecture — Ultra Learning App

## Starting point

Nouveau projet. `learning-app` est remplacé, aucun code n'en est repris. La stack a été recommandée puis validée le 2 janvier 2027. La fondation est vérifiée dans [foundation.md](foundation.md).

## Stack

| Rôle | Choix | Décision |
|---|---|---|
| Contrat entre front et API | OpenAPI (`openapi.yaml`) | [001](decisions/001-front-api-separes.md) |
| API | Go 1.27, chi, oapi-codegen | [002](decisions/002-api-go-chi.md) |
| Base de données | SQLite chez Turso, moteur libSQL | [003](decisions/003-sqlite-turso.md) |
| Requêtes et migrations | sqlc, goose | [004](decisions/004-sqlc-goose.md) |
| Front | React 19, Vite 8, TypeScript, React Router, TanStack Query | [005](decisions/005-front-react-vite.md) |
| Organisation du code | un dossier par feature, avec les mêmes couches | [006](decisions/006-structure-feature-couches.md) |
| Hébergement | Vercel : front, API et worker | [010](decisions/010-hebergement-vercel.md) |
| Déploiement | automatique à la fusion | [013](decisions/013-deploiement-automatique.md) |
| Outils | golangci-lint, `go test`, Biome, Vitest, Playwright, Makefile | [002](decisions/002-api-go-chi.md), [005](decisions/005-front-react-vite.md) |

Décidé maintenant, installé par la story qui en a besoin :

| Rôle | Choix | Installé par | Décision |
|---|---|---|---|
| Authentification | Authboss, sessions en base | s01 | [007](decisions/007-authentification-authboss.md) |
| Droits | dans la couche service | s01 | [008](decisions/008-autorisation-service.md) |
| E-mails | Resend en SMTP, Mailpit en local | s01 | [012](decisions/012-emails-resend.md) |
| Tâches en arrière-plan | River, dans un worker séparé | s13 | [009](decisions/009-taches-river.md) |
| Fichiers | stockage compatible S3 | lot 3 | [011](decisions/011-fichiers-s3.md) |

## Repo structure

```
openapi.yaml              contrat de l'API, écrit en premier
api/
  cmd/api/                programme de l'API : assemble les features
  internal/features/      un dossier par feature (handler, service, repository, queries.sql)
  internal/platform/      code technique commun : config, base, serveur HTTP
  internal/openapi/       généré depuis openapi.yaml
  migrations/             migrations goose, seule description du schéma
web/
  src/features/           un dossier par feature (composants, hooks de données)
  src/shared/             code commun ; shared/api/ contient le client de l'API
  e2e/                    tests Playwright
scripts/                  appelés par le Makefile
compose.yaml              serveur libSQL local
vercel.json               services et routes en production
```

## Patterns & conventions

Le chemin d'une requête :

```
navigateur → composant → hook (TanStack Query) → client typé → /api
  → handler (HTTP) → service (règles et droits) → repository (sqlc) → libSQL
```

- Une erreur de l'API a toujours la même forme : `code`, stable et testable, et `message`, lisible. Un détail interne part dans les logs, jamais dans la réponse.
- En local comme en production, le navigateur ne voit qu'une adresse : pas de CORS.
- Les règles à appliquer sont dans `AGENTS.local.md` et `.claude/rules/`.

## Data model

Aucune table métier n'existe encore : chaque story crée les siennes. Les grands ensembles, d'après le [PRD](prd.md) :

- **Personnes** : comptes, sessions, rôle d'administrateur.
- **Contenu** : decks, flashcards, cours, leçons, quiz, examens, et les partages.
- **Apprentissage** : révisions, réponses, notes, progression.
- **Groupes** : classes, invitations, établissements, rattachements.
- **IA** : documents déposés, générations, clés d'API, consommation, forfaits.
- **Service** : notifications, signalements, accès de l'administrateur.

À fixer par s01, première story à créer une table : la forme des identifiants et des dates. Le choix devient alors une règle de la zone « migrations ».

## Integration points

| Service | Usage | État |
|---|---|---|
| Turso | base de données | compte et base à créer |
| Vercel | hébergement | compte et projet à créer |
| Resend | e-mails | s01 ; nom de domaine nécessaire pour écrire à d'autres |
| Google | connexion | story dédiée |
| Stockage S3 | documents et images | fournisseur ouvert, lot 3 |
| IA | génération et discussion | fournisseur ouvert, lot 3 |
| Paiement | forfaits | fictif pendant la phase de test |

### Comparaison de l'IA, notée pour le lot 3

Relevée le 1er janvier 2027. Prix par million de tokens, en entrée puis en sortie. À revérifier au moment du choix.

| Fournisseur | Prix | Recherche Internet | Données en Europe |
|---|---|---|---|
| Claude Haiku 5.5 | 0,10 $ / 0,50 $ | 10 $ les 1 000 | non : États-Unis ou monde entier |
| gpt-6-luna (OpenAI) | 0,10 $ / 0,50 $ | 10 $ les 1 000 | oui, avec la recherche |
| Mistral Small 4 | 0,15 $ / 0,60 $ | prix non trouvé | oui, mais sans la recherche |

## Target environment

L'API tourne sur Vercel, et la page dans un navigateur, sur ordinateur et téléphone. Le produit est vérifié dans Chromium. Environnements et déploiement : [deployment.md](deployment.md).

### Coût mensuel estimé, hors IA

| Poste | Jusqu'à s13 | Avec le worker |
|---|---|---|
| Vercel | 0 $ en Hobby, si l'usage est autorisé (voir les points ouverts) | 20 $ en Pro, crédit de 20 $ inclus ; le worker en consomme environ 10 |
| Turso | 0 $ | 0 à 4,99 $ |
| Total | 0 $ | 20 à 25 $ |

Le PRD fixe un plafond de 50 € par mois, IA comprise.

## Design / UX

Traité par `/ztp-design-system`. La page actuelle n'affiche que l'état du service, sans style : elle prouve que la chaîne fonctionne.
