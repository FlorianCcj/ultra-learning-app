# ADR 004 — Accès aux données par sqlc, migrations par goose

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Un agent peut inventer une colonne ou une requête. Le schéma doit être décrit à un seul endroit.

## Decision
Pas d'ORM. Le SQL est écrit à la main dans le `queries.sql` de chaque feature, et sqlc génère le code Go typé. Il lit le schéma dans `api/migrations/`, géré par goose. La CI applique les migrations en production.

## Considered options
- ORM Go (GORM, Ent) — rejeté : cache le vrai SQL, que je veux relire
- Scripts de migration maison — rejeté : à écrire et à maintenir
- Atlas — rejeté : un outil de plus sans besoin identifié

## Consequences
- Une colonne inconnue échoue à la génération, avant l'exécution.
- Une migration appliquée ne se modifie jamais. Une correction est une nouvelle migration.
- Une migration doit rester compatible avec la version précédente de l'API : elle passe avant le déploiement, et un retour arrière ne l'annule pas.
- Une migration qui supprime des données est signalée dans la PR.
