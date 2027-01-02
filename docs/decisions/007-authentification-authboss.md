# ADR 007 — Authentification par Authboss, sessions en base

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Il faut l'inscription, la vérification de l'e-mail, le mot de passe oublié et Google. Changer de mot de passe doit fermer toutes les sessions.

## Decision
Authboss v3, dans l'API. Les sessions sont en base. **Il est installé par la story s01**, pas par la fondation.

## Considered options
- Service séparé (Ory Kratos, Zitadel) — rejeté : un service de plus à déployer et à maintenir
- Tout écrire à la main — rejeté : trop risqué pour des mots de passe

## Consequences
- Authboss ne fournit pas le stockage des sessions : s01 écrit cette partie.
- Mobile : l'interface de session d'Authboss permet en principe un jeton dans un en-tête. À vérifier au début de s01.
- Dernière version publiée en novembre 2025 : activité du projet à surveiller.
