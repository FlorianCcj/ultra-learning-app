# Deployment — Ultra Learning App

> Defined once by /ztp-architect. Read by /ztp-ship after every merge. The commands quoted
> here are the ones in the "Project commands" block of AGENTS.local.md.

**La production n'existe pas encore.** Les points ouverts 1 à 3, en bas de page, bloquent le premier déploiement.

## Environments

| Environment | URL / access point / registry | Deployed from | Configuration and secrets |
|---|---|---|---|
| production | adresse `*.vercel.app`, à noter ici à la création du projet | `main` | Vercel : `DATABASE_URL`, `DATABASE_AUTH_TOKEN`. GitHub, environnement `production` : secrets `DATABASE_URL`, `DATABASE_AUTH_TOKEN`, `VERCEL_TOKEN`, `VERCEL_ORG_ID`, `VERCEL_PROJECT_ID`. GitHub, variables du dépôt : `PRODUCTION_URL`, `DEPLOY_ENABLED` |
| local | `http://localhost:3000` | la branche en cours | `.env`, facultatif, ignoré par git ; `.env.example` décrit chaque variable |

Pas de préversion par PR ([ADR 013](decisions/013-deploiement-automatique.md)). `APP_VERSION` est donnée par le déploiement : c'est le commit, que `/api/health` renvoie.

## Deployment trigger

Automatique à la fusion dans `main`, par `.github/workflows/ci.yml` :

1. toutes les vérifications : code généré à jour, lint, types, tests, bout en bout ;
2. les migrations : `make migrate` ;
3. le déploiement : `make deploy` ;
4. le smoke test : `make smoke`, qui attend la version du commit fusionné.

Une étape rouge arrête la suite. Les étapes 2 à 4 ne tournent que si la variable `DEPLOY_ENABLED` vaut `true`.

## Smoke test

`SMOKE_URL=<adresse de production> make smoke`

La page doit s'afficher, et `/api/health` doit répondre `"status":"ok"`, ce qui demande une vraie requête à la base. Avec `SMOKE_VERSION=<commit>`, il vérifie aussi que la bonne version est en ligne. La boucle principale s'y ajoutera quand elle existera.

## Rollback

1. Trouver le déploiement précédent dans Vercel, page « Deployments ».
2. `make rollback to=<adresse de ce déploiement>`. En offre Hobby, seul le déploiement juste avant est accepté.
3. `SMOKE_URL=<adresse de production> make smoke`
4. Corriger dans `main`. Après un retour arrière, Vercel n'active plus seul les nouveaux déploiements : lancer `vercel promote <adresse du nouveau déploiement>` pour reprendre le cours normal.

What a rollback does NOT undo:

- **Une migration.** Elle reste appliquée, d'où la règle : chaque migration marche aussi avec la version précédente de l'API. Une colonne se supprime dans une livraison suivante.
- **Les données écrites.** Turso restaure une base à un instant passé, mais dans une **nouvelle** base : il faut ensuite changer `DATABASE_URL` et le jeton. Durée conservée : 24 h en offre gratuite, 10 jours en offre Developer.
- **Les variables d'environnement** de Vercel.
- **Les e-mails envoyés et les appels à l'IA.**

## Open points

Bloquent le premier déploiement :

1. **Compte et projet Vercel.** Au choix : Hobby pour commencer, ou Pro (20 $ par mois), nécessaire au plus tard à s13. Hobby est à confirmer : je n'ai pas vérifié si ses conditions autorisent ce projet.
2. **Compte et base Turso.** Créer la base avec le moteur libSQL, sans l'option `--tursodb`. **Région à vérifier** avec `turso db locations` : la documentation montre l'Irlande, sans donner la liste complète. Si ce n'est pas l'Irlande, changer `regions` dans `vercel.json`.
3. **Secrets et variables** du tableau ci-dessus, à saisir par toi. Mettre `DEPLOY_ENABLED` à `true` en dernier.

Ne bloquent pas le premier déploiement :

4. **Nom de domaine** : avant le premier e-mail à une autre personne que toi, donc avant le premier bêta-testeur.
5. **Offre Turso payante** : avant de stocker des données d'élèves, car le contrat de traitement des données ne couvre pas l'offre gratuite.
6. **RGPD** : non vérifié, à faire avant un vrai établissement ([prd.md](prd.md)).
7. **Worker** : ajouté à `vercel.json` par s13 ([ADR 009](decisions/009-taches-river.md)).
8. **Stockage des fichiers et fournisseur d'IA** : lot 3.
9. **Logs et suivi des erreurs** : aucun outil choisi, donc `/ztp-ops` n'a rien à lire.
