# ADR 009 — Tâches en arrière-plan avec River, dans un worker séparé

- Status: accepted
- Date: 2027-01-02
- Scope: framing

## Context
La génération d'un cours est longue et les rappels sont programmés. Une fonction Vercel ne tourne pas en continu.

## Decision
River, avec son pilote SQLite. Les tâches sont dans la même base. Un second programme, `api/cmd/worker`, les exécute dans un daemon Vercel. **Il est installé par la story s13**, pas par la fondation.

## Considered options
- Inngest, choisi dans la vidéo du formateur — rejeté : un service de plus
- Redis — rejeté : une base de plus à gérer
- Vercel Queues — rejeté : pas de SDK Go trouvé
- Tâches dans l'API elle-même — rejeté : la fonction s'arrête quand il n'y a plus de trafic

## Consequences
- Essai du 2 janvier 2027 avec River v0.51.3 sur un serveur libSQL : 21 tâches sur 21 exécutées, y compris une tâche ajoutée dans une transaction.
- **La migration 008 de River échoue sur libSQL**, à cause de `CREATE TEMP TABLE`. L'essai s'arrête à la migration 007. s13 doit réécrire la 008 comme migration goose, puis refaire l'essai.
- River qualifie SQLite d'expérimental. Repli si s13 échoue : une table de tâches maison lue par le même worker.
- Un daemon ne tourne pas en préversion, et il peut être arrêté à tout moment : chaque tâche doit pouvoir être relancée sans effet double.
- Le worker est facturé même au repos : environ 10 $ par mois pour 1 Gio à Dublin (720 h × 0,0139 $), hors processeur.
