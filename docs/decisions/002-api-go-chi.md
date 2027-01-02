# ADR 002 — API en Go, avec chi et oapi-codegen

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
L'API porte les règles métier et les droits. Le langage doit être simple à relire, car des agents écrivent le code.

## Decision
Go 1.27. Le routeur est chi. `oapi-codegen`, en mode strict, génère les types et l'interface que les handlers doivent remplir. Go est utilisé sans CGO.

## Considered options
- API en TypeScript — rejeté : écartée dans choix.md : un seul thread par défaut et plus de dépendances à maintenir
- Bibliothèque standard seule (`net/http`) — rejeté : possible, mais chi apporte les middlewares et reste compatible avec elle
- Gin ou Echo — rejeté : leurs propres types de requête éloignent de la bibliothèque standard, sans gain utile ici

## Consequences
- Une route du contrat sans handler ne compile pas.
- Sans CGO, aucun compilateur C n'est nécessaire, en local comme sur Vercel. Une dépendance qui en demande un est refusée.
