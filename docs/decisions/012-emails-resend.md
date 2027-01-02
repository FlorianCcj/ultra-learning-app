# ADR 012 — E-mails par Resend, en SMTP

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
Il faut envoyer des confirmations de compte, des invitations et des rappels. Aucun e-mail marketing.

## Decision
Resend, par SMTP, dans un seul module de l'API. En local et en test, Mailpit capture tout. **Installé par la story s01**, pas par la fondation.

## Considered options
- Scaleway Transactional Email — rejeté : données dans l'UE, mais ce n'est pas l'exemple de la formation
- Brevo — rejeté : fait surtout du marketing, inutile ici

## Consequences
- Changer de service touche surtout la configuration et le DNS.
- Les adresses sont stockées aux États-Unis : à revoir avant un vrai établissement.
- Sans nom de domaine, Resend n'écrit qu'à l'adresse de son propre compte.
