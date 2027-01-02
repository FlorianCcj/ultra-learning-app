# ADR 003 — SQLite chez Turso, avec le moteur libSQL

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Les données sont reliées entre elles : cours, classes, élèves, notes. La base doit être gérée par un service, en Europe de préférence, et tenir dans 50 € par mois avec tout le reste. `choix.md` retenait Postgres et écartait Turso ; ce choix est remplacé par décision du porteur du projet, le 2 janvier 2027.

## Decision
SQLite chez Turso Cloud, avec le moteur **libSQL**. Le pilote est `libsql-client-go`, connu du seul fichier `api/internal/platform/database/database.go` et de l'aide aux tests `dbtest`.

En local et dans les tests, un vrai serveur libSQL tourne dans Docker. Chaque test reçoit sa propre base, migrée puis supprimée.

## Considered options
- Postgres chez Neon — rejeté : recommandé pendant `/ztp-architect` (River et sqlc y sont stables), non retenu ; environ 19,50 $ par mois dès que le worker tourne en continu
- Postgres chez Supabase — rejeté : 25 $ par mois
- Turso avec son nouveau moteur, Turso Database — rejeté : encore en bêta sur Turso Cloud le 2 janvier 2027
- Pilote `go-libsql` — rejeté : demande CGO
- Pilote `tursogo-serverless` — rejeté : prévu pour le nouveau moteur ; il a aussi passé nos essais sur libSQL, c'est donc le repli
- Un fichier SQLite pour les tests — rejeté : plus rapide, mais il accepte des instructions que Turso refuse, comme `CREATE TEMP TABLE`

## Consequences
- Coût bas : offre gratuite, puis 4,99 $ par mois (tarif annuel).
- **Risque : le dépôt du pilote se dit déprécié**, alors que la documentation de Turso le recommande encore pour libSQL. Le changer touche deux fichiers.
- **Risque : River n'est qu'expérimental sur SQLite** (ADR 009), et sqlc y est en bêta.
- **Risque : Turso appartient maintenant à Supabase.** L'évolution de l'offre est à surveiller.
- Une seule écriture à la fois : les transactions restent courtes, sans appel réseau (IA, e-mail) à l'intérieur.
- `CREATE TEMP TABLE` est refusé. `PRAGMA busy_timeout` et `journal_mode` sont sans effet.
- Le contrat de traitement des données (DPA) ne couvre que les offres payantes : passer au payant avant de stocker des données d'élèves.
