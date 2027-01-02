# ADR 006 — Un dossier par feature, les mêmes couches dans chacun

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Le découpage compte 64 stories. Un agent doit trouver au même endroit tout ce qui concerne une feature.

## Decision
API : `internal/features/<feature>/` contient `handler.go` (HTTP), `service.go` (règles), `repository.go` et `queries.sql` (données). Le code commun technique vit dans `internal/platform/`.

Front : `src/features/<feature>/` contient les composants et les hooks de données. Le code commun vit dans `src/shared/`.

## Considered options
- Par couches seules — rejeté : le code d'une même feature serait dispersé dans tout le projet

## Consequences
- La feature `health` est le modèle : elle traverse toutes les couches.
- Une feature n'importe pas le repository d'une autre : elle passe par son service.
