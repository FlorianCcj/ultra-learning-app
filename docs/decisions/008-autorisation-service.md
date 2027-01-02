# ADR 008 — Droits vérifiés dans la couche service

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Les droits combinent le rôle, le propriétaire et le lien entre personnes (élève d'une classe, partage accepté).

## Decision
Les règles sont écrites en Go, dans les services. L'API revérifie chaque lecture et chaque écriture. Elle envoie les droits avec les données, et le front les applique à l'affichage.

## Considered options
- Droits dans la base (RLS) — rejeté : plus difficiles à relire et à tester, et absents de SQLite
- Droits dans le front seul — rejeté : contournables en appelant l'API

## Consequences
- Les règles ne sont écrites qu'une fois, et valent aussi pour une future application mobile.
- s01 ajoute un test qui échoue si une route ne déclare pas son contrôle de droits.
