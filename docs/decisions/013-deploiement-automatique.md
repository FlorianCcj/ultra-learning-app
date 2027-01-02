# ADR 013 — Déploiement automatique à la fusion

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Une fusion dans `main` est déjà validée par une personne. Les migrations doivent passer avant le nouveau code.

## Decision
GitHub Actions lance toutes les vérifications, applique les migrations, déploie sur Vercel, puis lance le smoke test. Les déploiements automatiques de Vercel sont coupés (`git.deploymentEnabled: false`).

## Considered options
- Intégration Git de Vercel — rejeté : déploierait sans attendre les tests ni les migrations
- Déploiement par une commande manuelle — rejeté : un oubli laisserait la production en retard sur `main`

## Consequences
- Le déploiement reste coupé tant que la variable GitHub `DEPLOY_ENABLED` ne vaut pas `true`.
- Pas de préversion par PR : il faudrait une base par PR. À reconsidérer si le besoin apparaît.
- Le retour arrière restaure le code, pas la base (docs/deployment.md).
