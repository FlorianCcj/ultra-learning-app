# ADR 011 — Fichiers dans un stockage compatible S3

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Les documents déposés et les images ne vont ni dans la base, ni sur le disque : une fonction Vercel n'en garde pas.

## Decision
Un stockage compatible S3, hors du dépôt de code. Le navigateur y dépose le fichier avec une adresse signée par l'API. **Il est installé par la première story qui en a besoin**, au lot 3. Le fournisseur reste un point ouvert.

## Considered options
- Disque du serveur — rejeté : effacé à chaque arrêt
- Base de données — rejeté : lourde et coûteuse
- Vercel Blob — rejeté : compatibilité S3 non annoncée, donc fournisseur non remplaçable

## Consequences
- Le fournisseur reste remplaçable.
- Supprimer un compte ou un cours doit aussi supprimer ses fichiers.
