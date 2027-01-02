# ADR 010 — Tout héberger sur Vercel

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Il faut héberger un front statique, une API en Go et un worker continu, en Europe, sous 50 € par mois avec l'IA. `choix.md` écartait Vercel, pensé d'abord pour Next.js ; ce choix est remplacé par décision du porteur du projet.

## Decision
Un seul projet Vercel, décrit par `vercel.json` : le service `web` (Vite), le service `api` (Go) et, à partir de s13, le daemon `worker`. Les deux services partagent un domaine ; `/api` va à l'API. Région : Dublin (`dub1`), la plus proche de la base si elle est en Irlande.

## Considered options
- Clever Cloud, Paris — rejeté : environ 15 € par mois avec base et fichiers, fonctions stables ; non retenu
- Scaleway — rejeté : environ 30 à 41 € par mois
- Render, Francfort — rejeté : environ 27,50 $ par mois sans stockage de fichiers
- Fly.io — rejeté : environ 43 à 46 $ par mois
- Front sur Vercel, API ailleurs — rejeté : deux plateformes à gérer

## Consequences
- **Risque : trois fonctions utilisées sont en bêta** (services, Go, daemons).
- Le front n'est plus servi par le binaire Go, contrairement à ce que prévoyait `choix.md`.
- Une requête est limitée à 4,5 Mo : un document déposé va directement du navigateur au stockage.
- Une fonction dure 300 s au maximum en Hobby, 800 s en Pro : la génération passe par le worker.
- Coût : 20 $ par mois en Pro, avec 20 $ de crédit. En Hobby, le worker seul (1 Gio) épuise son quota de 420 Go-heures en 17 jours.
- `vercel.json` a été essayé en local avec `vercel dev`. Aucun déploiement réel n'a eu lieu.
