# Stories Review — Ultra Learning App

> Fresh-context review of `docs/stories.md` against `docs/prd.md` and linked accepted intents. Each issue classified: critical / major / minor.

Sources reviewed :
- `docs/prd.md`, version 1.8 (2027-01-01), décisions D-01 à D-39.
- `docs/stories.md`, qui se réfère à la version 1.8 : 61 stories, s01 à s61.
- Commit `5ca07b3` pour les deux fichiers : information reçue avec la demande. Je n'ai pas d'outil git pour la vérifier ; j'ai lu les fichiers du répertoire de travail.
- Intents : aucun lié dans `docs/stories.md`. C'est le cadrage initial, aucune source n'est inaccessible.
- `docs/reviews/stories.md` existe déjà. Je ne l'ai pas lu, pour garder un regard neuf.

## Perimeter coverage

| PRD feature / accepted intent outcome | Covered by | OK? |
|---|---|---|
| 1. Compte, vérification, connexion, mot de passe oublié | s01, s02, s03 | ✅ |
| 2. Connexion Google | s04 | ✅ |
| 3. Decks et flashcards | s05 | ✅ |
| 4. Répétition espacée | s06 | ✅ |
| 5. Cours en leçons, flashcards associées | s07, s08 | ✅ |
| 6. Quiz à correction immédiate | s09, s10 | ✅ |
| 7. Examens notés | s11, s12 | ✅ |
| 8. Partage en lecture ou modification | s15, s16, s17 | ✅ |
| 9. Classes | s18, s19, s20, s21, s24, s34, s36, s51, s60 | ✅ (dépôt de document dans la classe implicite : M1) |
| 10. Retours sur un cours | s23 | ✅ |
| 11. Progression des élèves | s22 | ✅ |
| 12. Établissement | s49, s50, s51 | ✅ |
| 13. Résultats par classe, détail sur accord | s52, s53 | ✅ |
| 14. PDF, Word, Markdown → cours, flashcards, quiz, examens | s26, s27, s29, s30, s31, s32 | ✅ |
| 15. Relecture avant publication | s28, s30, s31, s36 | ✅ |
| 16. Clés d'API personne, classe, établissement | s25, s34, s56, s58 | ✅ |
| 17. Consommation, forfaits, plafonds | s33, s35, s45, s46, s47, s48, s57, s59 | ✅ (renouvellement du forfait de classe sans critère : M2) |
| 18. Discussion avec l'IA, trois modes | s37, s38, s39, s40 | ✅ |
| 19. Signalements | s41, s42 | ✅ |
| 20. Notifications réglables | s13, s14, puis chaque story émettrice | ✅ |
| 21. Accès de l'administrateur | s43 | ✅ |
| 22. Notes par API | s54, s55 | ✅ (avertissement au départ sans critère : M3) |
| 23. Suppression du compte | s61 | ✅ |
| 24. Bêta-testeurs | s44 (et s45, s46 pour les forfaits) | ✅ |

Chaque fonctionnalité a au moins une story. Trois règles détaillées du PRD sont livrées sans critère propre.

- [x] Every feature of the PRD "In scope (core loop)" table is delivered by at least one story
- [x] Every linked intent is accepted and its outcome covered; canonical tracker sources verified (sans objet : aucun intent)

## Scope
- [x] Any change to a PRD exclusion has an explicit approved intent decision (sans objet : aucune exclusion modifiée)
- [x] No story goes beyond the perimeter

Les exclusions les plus exposées sont respectées :
- PDF scannés : refusés (s29 AC3).
- Modification simultanée : détection de conflit seulement (s17 AC4).
- Messagerie : questions à l'IA seulement (s38).
- IA qui améliore seule le cours : exclue (s37).
- Bulletins : seules les notes sortent (s54).

## Story quality
- [x] Each story is an end-to-end shippable slice, not a technical layer (réserve : m1)
- [ ] Every acceptance criterion can become a test (m2, m3, m4)
- [x] Agentic notes present and useful (files, constraints, traps). L'absence de fichiers est justifiée : aucun code n'existe.
- [x] Complexity scored; no unsplit 5; every 4 states its risk (aucun 5 affiché ; taille de s58 et s61 : M4)

## The list as a whole
- [x] Dependency order executable: no cycle, no forward reference. Chaque dépendance déclarée pointe vers une story antérieure ; un critère renvoie à une story ultérieure (m4).
- [x] Ids well-formed (`s<number>-<slug>`), unique and stable
- [x] No overlap or duplication between stories (un recoupement léger : m4)

## Findings

**Critical** : aucun.

**Major**

- **M1** — major — s34-class-api-key — Déposer un document **dans une classe** n'est décrit par aucune story.
  - s26 livre le dépôt personnel. s21 annonce que son réglage « vaudra pour le dépôt de documents ». s34 AC1, AC2 et AC4 supposent que ce dépôt existe.
  - Aucun critère ne dit qui peut déposer (professeur, élève autorisé), ni où arrive le brouillon.
  - C'est pourtant le montage de la phase de test. s34 cumule donc deux valeurs : déposer dans la classe, et choisir qui paie.
  - Attendu : des critères explicites, ou une story propre avant l'affectation de la clé.

- **M2** — major — s48-class-plan — Le renouvellement du forfait de classe n'a aucun critère.
  - Le PRD impose les mêmes règles de renouvellement et de résiliation à la personne, à la classe et à l'établissement.
  - s46 (AC3, AC4) et s59 (AC8) testent le paiement accepté ou refusé à l'échéance. s48 ne teste que la résiliation (AC8) ; le reste tient dans la note « comme s46 ».
  - Le professeur retiré des bêta-testeurs (D-32) n'est testé que pour le forfait personnel (s46 AC6), ni dans s48 ni dans s59.

- **M3** — major — s54-grades-api, s24-leave-class — L'avertissement de l'élève sur l'API au moment du départ n'a aucun critère.
  - Le PRD et D-36 l'exigent : l'élève est averti que l'établissement recevra encore ses notes.
  - Il n'apparaît que dans une note de s54 (« la compléter ici »). s24 AC1 dit seulement « explique les effets ».
  - C'est une règle de protection des données : sans critère, aucun test d'acceptation ne la portera.

- **M4** — major — s58-school-class-key, s61-delete-account — Deux stories trop larges, dont les notes désignent déjà un « point de découpe si le plan déborde ».
  - s58 réunit deux parcours indépendants : répondre à la demande d'un professeur, et imposer une clé.
  - s61 réunit la suppression pour l'élève, le professeur et le responsable, plus les partages, les forfaits et l'API, avec onze dépendances. Son score de 4 paraît sous-évalué.
  - La découpe coûte une édition de texte maintenant ; au plan, elle touche des ids déjà utilisés.

**Minor**

- **m1** — minor — s15/s16, s34/s35, s45/s46/s47, s56/s57 — Les notes demandent de livrer ces groupes dans le même lot. Chaque story n'est donc pas pleinement livrable seule. La contrainte est écrite, mais seulement dans les notes.
- **m2** — minor — s24 AC1, s60 AC1, s61 AC1 — « Explique les effets » est trop vague pour un test. Nommer les effets à afficher, par exemple que le professeur garde les résultats antérieurs (D-20).
- **m3** — minor — s18, s50, s51, s53 (demande au professeur), s54, s58 — « Ne peut pas être coupée » figure seulement dans les notes, alors que s43 AC3 et s53 AC4 en font un critère. s14 AC3 pose la règle générale, mais aucun type de ce genre n'existe encore à ce moment.
- **m4** — minor — s44 AC5 — L'exception « sauf un forfait déjà payé (s46-manage-plan) » n'est pas testable dans s44, car les forfaits arrivent après. s46 AC6 la couvre déjà : recoupement à retirer.
- **m5** — minor — s18-class-email-invite, s54-grades-api — Neuf et huit critères, taille signalée par l'auteur. Dans s18, la gestion du nom (AC8, AC9) est la partie la plus facile à séparer.
- **m6** — minor — s61-delete-account — Trois choix absents du PRD ne sont pas marqués « proposition » : le refus opposé au responsable (AC6), la note gardée par l'élève (AC8), le retrait immédiat de l'API. Ce dernier diffère de la règle du départ (D-36) et mérite une décision.
- **m7** — minor — s61 AC5 — Le PRD (D-24) demande de prévenir les élèves quand le compte du professeur est supprimé. Le critère ne le dit pas ; il compte implicitement sur s60 AC2.
- **m8** — minor — s48 AC1, AC2 — Les critères ne citent que les documents déposés. La discussion avec l'IA sur un cours de classe doit aussi consommer le forfait de classe (D-22).
- **m9** — minor — s26-course-from-markdown — Le rappel « ne déposer que ce qu'on a le droit d'utiliser » répond à une contrainte du PRD, mais reste une note sans critère.
- **m10** — minor — s50-attach-teacher — Aucun critère ne dit ce qui se passe si l'adresse proposée n'a pas de compte. Le PRD ne le précise pas non plus.
- **m11** — minor — s43 AC5, s61 AC2 — « La clé » au singulier, alors qu'une personne peut en avoir plusieurs (D-38). Écrire « ses clés ».

Aucun point ne bloque. Je recommande de corriger M1 à M4 avant `/ztp-research` sur les stories concernées, car ces défauts se propageraient à la recherche, au plan et aux tests.

## Verdict
Max severity: major
Stories ready: yes
