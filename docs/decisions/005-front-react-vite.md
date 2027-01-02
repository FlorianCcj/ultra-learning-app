# ADR 005 — Front en React avec Vite

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Le front appelle une API en Go. Il n'a pas besoin de son propre serveur.

## Decision
React 19, Vite 8 et TypeScript. React Router gère les pages, TanStack Query les données du serveur, `openapi-fetch` les appels typés. Biome vérifie et formate. Vitest teste les composants, Playwright le produit entier dans Chromium.

## Considered options
- Next.js, l'exemple du formateur — rejeté : ajoute un serveur Node. Le rendu côté serveur est perdu, utile surtout à la page d'accueil publique
- Redux ou un autre état global — rejeté : les données viennent du serveur, TanStack Query suffit
- ESLint et Prettier — rejeté : deux outils là où Biome suffit

## Consequences
- Le front compilé est un ensemble de fichiers statiques.
- Le référencement de la page d'accueil est à traiter avec le design system.
- `openapi-typescript` n'accepte pas encore TypeScript 7 : il tourne à part avec TypeScript 5.9.3, sans effet sur le front.
