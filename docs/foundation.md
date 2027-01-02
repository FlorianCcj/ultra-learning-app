# Foundation — Ultra Learning App

> Written by /ztp-architect. Every item is run, not read: the command, its exit code, and the
> date. An item that does not apply says `n/a` and why. On a new project, every applicable
> item is green before the phase ends.

Vérifiée le 2 janvier 2027, sur macOS. Les points 1 à 6 ont tourné dans une copie neuve du projet, sur d'autres ports et une autre base.

| # | Check | Command | Result |
|---|---|---|---|
| 1 | Dependencies install and the project configures from a clean checkout | `make install` | 0 |
| 2 | The example test runs and passes | `make db-up test` | 0 · API et front verts, dont 2 tests sur une vraie base libSQL |
| 3 | The type check passes — the compile step in a compiled language | `make typecheck` | 0 |
| 4 | The linter passes | `make lint` | 0 · aucun avertissement |
| 5 | The release build succeeds (bundle, binary, package) | `make build` | 0 · binaire de 12 Mo, front de 352 Ko |
| 6 | The product starts in its target environment (server, browser, simulator, CLI) | `make e2e` | 0 · dans Chromium, la page affiche « Le service fonctionne. » après une vraie requête à la base |
| 7 | Secrets are ignored by version control; an example environment file documents every variable | `git check-ignore .env` ; `Secret scan` | yes · aucun secret trouvé |
| 8 | "Project commands" in AGENTS.local.md match the repository — none invented | — | yes · `Deploy` reste à `—` : la CI déploie |
| 9 | "Project conventions" in AGENTS.local.md describe the real code, as rules | — | yes |
| 10 | "Project profile" in AGENTS.local.md is filled — product type, target environment, UI check, E2E tool | — | yes |
| 11 | Every structural choice has an ADR in docs/decisions/ | — | 001 à 013 |
| 12 | docs/deployment.md defines production, the trigger, the smoke test and the rollback | — | open points : comptes Vercel et Turso, secrets |
| 13 | Zone rules posed in .claude/rules/ (Step 6): each derived from the code with an existing anchor, indexed under "Zone rules" with the same paths, consistent with "Project conventions" | `install.sh --check` | 0 · 6 zones : handlers, services, données, composants, données du front, tests |

Vérifié en plus :

- Code généré à jour : `make generate-check`, code 0.
- Workflow de CI valide : `actionlint`, code 0.
- Base arrêtée : l'API répond 503 avec le code `service_unavailable`.
- `vercel.json` : essayé avec `vercel dev --local`. La page, l'API et la base répondent à la même adresse.

Non vérifié, faute de compte :

- un déploiement réel sur Vercel ;
- la connexion à Turso Cloud, avec un jeton ;
- l'exécution de la CI sur GitHub, qui aura lieu au premier push.

## Red items

Aucun.

Foundation status: verified
