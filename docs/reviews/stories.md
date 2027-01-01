# Stories Review — Ultra Learning App

> Fresh-context review of `docs/stories.md` against `docs/prd.md` and linked accepted intents. Each issue classified: critical / major / minor.

Sources reviewed:
- `docs/prd.md`, version 1.9 (2027-01-01), fichier de travail non commité au-dessus de `264d4f3`.
- `docs/stories.md`, 64 stories (s01 à s64), qui cite le PRD 1.9, fichier de travail non commité au-dessus de `264d4f3`.
- Intents acceptés : aucun lien dans `docs/stories.md` (cadrage initial). Aucune source inaccessible.
- Limites : sans shell, je reprends le commit et l'état « non commité » de la demande et de l'état git de la session. Je n'ai pas ouvert la revue précédente (`docs/reviews/stories.md`), `docs/lots.md` ni `docs/chiffrage.md`.

## Perimeter coverage

| PRD feature / accepted intent outcome | Covered by | OK? |
|---|---|---|
| 1. Compte, e-mail vérifié, connexion, mot de passe oublié | s01, s02, s03 | ✅ |
| 2. Connexion Google | s04 | ✅ |
| 3. Decks et flashcards | s05 | ✅ |
| 4. Répétition espacée | s06 | ✅ |
| 5. Cours en leçons, flashcards associées | s07, s08 | ✅ |
| 6. Quiz à correction immédiate | s09, s10 | ✅ |
| 7. Examens notés | s11, s12 | ✅ |
| 8. Partage en lecture ou en modification | s15, s16, s17 | ✅ |
| 9. Classes : invitation, consentement, cours, ajouts | s18, s19, s20, s21, s24, s34, s36, s51, s60, s62 | ✅ |
| 10. Retours sur un cours | s23 | ✅ |
| 11. Progression vue par le professeur | s22 | ✅ |
| 12. Établissement, données séparées | s49, s50, s51 | ✅ |
| 13. Résultats par classe, détail sur accord | s52, s53 | ✅ |
| 14. Document → cours, flashcards, quiz, examens | s26, s27, s29, s30, s31, s32, s62 | ✅ |
| 15. Relecture avant publication | s28, s30, s31, s36 | ✅, approbation contournable : M1 |
| 16. Clés d'API personne, classe, établissement | s25, s34, s56, s58, s63 | ✅ |
| 17. Consommation, forfaits, plafonds | s33, s35, s45, s46, s47, s48, s57, s59 | ✅ |
| 18. Discussion avec l'IA (3 modes, fermeture) | s37, s38, s39, s40 | ✅ |
| 19. Signalements et suivi | s41, s42 | ✅ |
| 20. Notifications réglables | s13, s14, puis les stories qui émettent chaque type | ✅, chaque ligne du tableau du PRD a une story émettrice ; voir m1 |
| 21. Accès de l'administrateur | s43 | ✅ |
| 22. Notes par API | s54, s55 | ✅ |
| 23. Suppression du compte | s61, s64 | ✅ |
| 24. Bêta-testeurs | s44, puis s45, s46, s48, s59 | ✅ |

- [x] Every feature of the PRD "In scope (core loop)" table is delivered by at least one story
- [x] Every linked intent is accepted and its outcome covered; canonical tracker sources verified — sans objet, aucun intent

Les ajouts récents du PRD sont repris :

| Décision | Stories |
|---|---|
| D-34, nom demandé en classe | s01, s04, s18, s19 |
| D-35, deux dates pour l'API | s54 |
| D-36, notes d'avant le départ | s54 AC6 et AC8 |
| D-37, refus de l'établissement seul | s51 AC4 |
| D-38, plusieurs clés | s25, s56 |
| D-39, forfait d'établissement | s59 AC8 et AC9 |
| D-40, compte supprimé retiré de l'API | s61 AC4 |

## Scope
- [x] Any change to a PRD exclusion has an explicit approved intent decision — aucune exclusion n'est réintroduite. s17 détecte un conflit sans édition simultanée, s29 refuse les PDF scannés, s38 n'est pas une messagerie.
- [ ] No story goes beyond the perimeter — pas de fuite hors périmètre, mais s16 étend le PRD sans le signaler (m2)

## Story quality
- [x] Each story is an end-to-end shippable slice, not a technical layer
- [ ] Every acceptance criterion can become a test — oui pour presque tous ; trois restent ambigus (M1, m3, m4)
- [x] Agentic notes present and useful (files, constraints, traps) — les fichiers sont renvoyés à `/ztp-architect`, ce qui est normal sans code
- [x] Complexity scored; no unsplit 5; every 4 states its risk — la fonctionnalité 14, notée 5, est découpée

## The list as a whole
- [x] Dependency order executable: no cycle, no forward reference — les 64 stories s'exécutent de haut en bas ; s62, s63 et s64 sont placées avant les stories qui en dépendent, ou en fin de liste
- [x] Ids well-formed (`s<number>-<slug>`), unique and stable
- [x] No overlap or duplication between stories — s58/s63, s61/s64 et s34/s56 ont des frontières explicites

## Findings

### Critical
Aucun.

### Major
- **M1** — major — s36-approve-generated (avec s21, s28) — **L'approbation du professeur peut être contournée.**
  - Le PRD dit que le professeur choisit si « un cours généré par un élève » attend son approbation.
  - s36 AC1 ne vise que le cours « qu'un élève publie dans la classe ».
  - Un élève peut générer son cours hors de la classe et le publier : il devient un « cours ordinaire » (s28 AC4). Il l'ajoute ensuite par s21 AC2, visible de tous sans approbation.
  - Aucun critère ne dit non plus ce que devient un cours approuvé que l'élève modifie ensuite.
  - À trancher : l'approbation vaut-elle pour tout cours d'origine générée, quel que soit le chemin d'entrée ?
- **M2** — major — s51-attach-class (avec s52, s53) — **La demande d'accord n'annonce pas tout ce que l'établissement verra.**
  - s51 AC1 annonce seulement le nom et l'adresse e-mail.
  - Le tableau du PRD, à afficher avant la réponse, ajoute les résultats de la classe, le détail d'un élève avec l'accord du professeur, et les notes par API.
  - s52 et s53 s'appuient sur cet accord sans compléter le texte ni redemander l'accord. s54 AC5 ne traite que l'API.
  - Un élève accepterait donc pour son nom, et ses résultats seraient ensuite utilisés.
  - À corriger : s51 AC1 doit reprendre toute la ligne « L'établissement » du tableau.

### Minor
- **m1** — minor — s14-notification-settings — Le PRD a trois cas : « oui », « non » et « canal au choix ». Aucun critère ne dit si un type « canal au choix » (forfait bientôt épuisé, renouvellement refusé) doit garder au moins un canal actif.
- **m2** — minor — s16-share-invite, s15-share-read — Inviter une adresse sans compte à un partage n'est pas dans le PRD, qui ne le prévoit que pour les classes. s50 note la même extension comme « proposition », s16 non.
- **m3** — minor — s54-grades-api — AC8 ne dit pas ce qui se passe si le professeur ouvre l'accès API **après** le départ de l'élève, pour une période qui couvre ses anciens examens. L'élève n'aurait reçu ni la notification (AC5) ni l'avertissement (AC6). Le PRD dit « encore », ce qui suggère un accès déjà ouvert ; à préciser.
- **m4** — minor — s58-school-class-key, s63-impose-class-key — Le plafond « suit s35 », où c'est le **professeur** qui le fixe et reçoit l'alerte. Avec une clé payée par l'établissement, aucun critère ne dit qui fixe le plafond, qui peut le changer et qui est alerté.
- **m5** — minor — s25, s34, s56, s58, s63 — Supprimer une clé encore affectée ou imposée à une classe n'est pas décrit. s34 AC6 traite le retrait de la classe, et s56 AC7 seulement la clé par défaut.
- **m6** — minor — s05, s07, s09, s11 — Opérations courantes absentes des critères : supprimer une seule flashcard, renommer un deck ou un cours, supprimer un quiz ou un examen entier.
- **m7** — minor — s54, s18, s48, s59 — Stories larges, de 8 à 9 critères. s54 est la plus exposée : accès technique, accord du professeur, notifications et départ d'un élève. s18 et s54 le signalent et s18 prévoit une coupe ; s48 et s59 ne disent rien.
- **m8** — minor — s36-approve-generated — Dépend de s34-class-api-key alors que ses critères ne demandent que s62-class-document. L'ordre reste valide, mais la story attend sans raison.
- **m9** — minor — s49-create-school — Rien ne dit si le responsable nommé, ou son remplaçant, doit déjà avoir un compte. Rien non plus sur le forfait d'établissement (s59) si le nouveau responsable n'est pas bêta-testeur.
- **m10** — minor — s64-delete-teacher-account — Notée 3, alors qu'elle ferme plusieurs classes et supprime un compte en tout ou rien, tout en gardant l'API active. Un 4 avec son risque écrit serait plus cohérent avec s61.

## Verdict
Aucun point bloquant : le périmètre est couvert, l'ordre est exécutable et aucune exclusion n'est réintroduite. Je recommande de corriger M1 et M2 avant l'architecture. Ce sont des modifications de texte, et elles touchent le consentement et le contrôle du professeur.

Max severity: major
Stories ready: yes
