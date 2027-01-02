# ADR 001 — Front et API séparés, un dépôt, un contrat OpenAPI

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Le produit est une application web, et une application mobile est envisagée plus tard. Le front est en TypeScript et l'API en Go : ils ne partagent pas leurs types.

## Decision
Un front (`web/`) et une API (`api/`) séparés, dans un seul dépôt. `openapi.yaml`, à la racine, décrit chaque route. Le code du serveur et les types du front en sont générés. Toute route s'écrit d'abord dans ce fichier.

## Considered options
- Monolithe full-stack — rejeté : mauvaise expérience passée (code mêlé, maintenance pénible), et une application mobile aurait de toute façon besoin d'une API
- Deux dépôts — rejeté : un changement de contrat demanderait deux PR à synchroniser
- Types recopiés à la main dans le front — rejeté : un écart entre les deux ne se verrait qu'à l'exécution

## Consequences
- Un écart entre le front et l'API se voit à la compilation.
- Une application mobile pourra réutiliser la même API.
- Après chaque changement du contrat : `make generate`. La CI refuse un code généré en retard.
