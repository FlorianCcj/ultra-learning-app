# Stories Review — Ultra Learning App

> Relecture en contexte neuf de `docs/stories.md` par rapport à `docs/prd.md`. Chaque problème est classé critical, major ou minor.

**Sources relues**
- `docs/prd.md` : version 1.7 du 2026-12-28, copie de travail non commitée au-dessus de `12501d1`, lue en entier.
- `docs/stories.md` : 61 stories (s01 à s61), copie de travail non commitée au-dessus de `12501d1`, lue en entier.
- Intents acceptés : aucun lié (cadrage initial) ; aucun fichier dans `docs/intents/`.
- `docs/reviews/stories.md` (rapport sur le PRD 1.6) : lu après mes propres constats, seulement pour le suivi de m1 à m10.

## Perimeter coverage

| PRD feature | Covered by | OK? |
|---|---|---|
| 1 Compte, e-mail, connexion, mot de passe | s01, s02, s03 | oui (voir n2) |
| 2 Google | s04 | oui |
| 3 Decks et flashcards | s05 | oui (voir n6) |
| 4 Répétition espacée | s06 | oui |
| 5 Cours en leçons, flashcards associées | s07, s08 | oui |
| 6 Quiz | s09, s10 | oui (voir n6) |
| 7 Examens | s11, s12 | oui (voir n6) |
| 8 Partage en lecture ou en modification | s15, s16, s17 | oui |
| 9 Classes | s18, s19, s20, s21, s24, s34, s36, s51, s60 | oui |
| 10 Retours sur un cours | s23 | oui |
| 11 Progression des élèves | s22 | oui (voir n7) |
| 12 Établissement | s49, s50, s51 | oui (voir n8) |
| 13 Résultats par classe, détail sur accord | s52, s53 | oui (voir n7) |
| 14 Document → cours, flashcards, quiz, examens | s26, s27, s29, s30, s31, s32 | oui |
| 15 Relecture avant publication | s28, s30, s31, s36 | oui |
| 16 Clés personne / classe / établissement | s25, s34, s56, s58 | oui (voir n5) |
| 17 Consommation, forfaits, plafonds | s33, s35, s45, s46, s47, s48, s57, s59 | oui (voir n4) |
| 18 Discussion avec l'IA | s37, s38, s39, s40 | oui |
| 19 Signalements | s41, s42 | oui |
| 20 Notifications | s13, s14, puis les stories qui émettent chaque type | oui : les 13 types du tableau du PRD ont une story |
| 21 Accès de l'administrateur | s43 | oui |
| 22 Notes par API | s54, s55 | oui (voir n1, n3) |
| 23 Suppression du compte | s61 | oui |
| 24 Bêta-testeurs | s44, appliqué aux forfaits par s45, s46, s48, s59 | oui (voir n4, n9) |

- [x] Chaque fonctionnalité de « In scope (core loop) » est livrée par au moins une story
- [x] Intents liés : sans objet (cadrage initial)

**Nouveautés du PRD 1.7**

| Décision | Preuve dans les stories |
|---|---|
| D-30 Classe fermée, notes gardées par l'API | s60 AC5, s61 AC5 (voir n1) |
| D-31 Rattachement définitif | s51 AC5 et note |
| D-32 Bêta-testeur retiré ; classe fermée | s44 AC5, s46 AC6 ; s60 AC7 (voir n4) |
| D-33 Usage sans IA | s26 AC6 et note |

## Scope
- [x] Aucune exclusion du PRD n'est modifiée
- [x] Aucune story ne sort du périmètre. Cas limites vérifiés :
  - s17 détecte un conflit, sans édition simultanée.
  - s29 refuse les PDF scannés.
  - s32 complète le document, sans prendre un site web comme source du cours.
  - s38 n'accepte que des questions à l'IA, donc pas de messagerie.
  - s53 et s54 fournissent des données, pas des bulletins.

## Story quality
- [x] Chaque story est une tranche de bout en bout, pas une couche technique
- [x] Chaque critère peut devenir un test ; s52 AC1 et s22 AC1 demandent d'abord une définition (n7)
- [x] Notes agentiques présentes et utiles ; les fichiers sont renvoyés à `/ztp-architect`, ce qui est justifié sans code existant
- [x] Complexité notée partout, aucun 5, chaque 4 énonce son risque

## The list as a whole
- [x] Ordre exécutable de haut en bas : chaque dépendance déclarée pointe vers une story antérieure, sans cycle. Un critère cite une story ultérieure, sans bloquer l'ordre (n9)
- [x] Ids bien formés et uniques, de s01 à s61, inchangés en nombre depuis le rapport précédent
- [x] Aucun doublon : s34, s35, s48, s56, s57, s58 et s59 partagent la règle de paiement, mais chacune y ajoute un cas distinct

## Findings

### Critical
Aucun.

### Major
Aucun.

### Minor
- **n1 — minor — s54, s60, s61 : « la période » a deux sens.**
  - La note de s54 propose que ce soit celle du **passage des examens**.
  - Le PRD (règle « Par API », D-30), s60 AC5 et s61 AC5 en font la **durée de l'accès** : l'API répond « jusqu'à la fin de la période accordée ».
  - Si les deux sens se confondent, l'établissement perd l'accès aux notes du trimestre le jour où il se termine, au moment de préparer les bulletins.
  - *Correction : trancher avant le plan de s54. Je recommande deux dates distinctes : les examens concernés et la fin de l'accès.*
- **n2 — minor — s01 : le nom de la personne n'est jamais saisi.** s01 ne parle que d'un e-mail et d'un mot de passe. Pourtant s18 AC7, s38 AC2 et s51 AC2 affichent un nom.
  - *Correction : ajouter le nom au formulaire dans s01, et dire d'où il vient avec Google (s04).*
- **n3 — minor — s51, s54 : effets du départ et du refus d'un élève à préciser.**
  - s51 AC6 retire l'élève parti de l'espace de l'établissement, mais aucun critère ne dit si l'API renvoie encore ses notes d'avant le départ.
  - s51 AC4 montre l'établissement dans l'invitation d'un nouvel élève, sans dire s'il peut accepter la classe et refuser l'établissement. AC3 le permet pour les élèves déjà présents.
  - Il s'agit de données personnelles : un critère pour chaque cas.
- **n4 — minor — s45, s46, s48, s59 : fin de vie des forfaits incomplète.**
  - s59 n'a aucun critère de résiliation, alors que s48 en a un (AC8).
  - Le renouvellement, accepté ou refusé, reste dans une note pour s48 et s59.
  - Le retrait d'un bêta-testeur (D-32) n'est testé que pour le forfait personnel (s46 AC6).
  - Rien ne dit ce que devient un forfait payé si l'administrateur passe les forfaits à « désactivés » (s45 AC6).
- **n5 — minor — s25, s34, s56, s57, s58 : une clé ou plusieurs ?**
  - s25 décrit une seule clé par personne ; s34 dit « une de mes clés ».
  - s56 dépose une seule clé d'établissement ; s58 affecte ou impose « une clé de l'établissement », sans dire si c'est la même ou une autre à déposer.
  - s58 ne dit pas qui fixe et suit le plafond de cette clé, le responsable ou le professeur.
  - s56 arrive sans plafond avant s57, sans consigne de les livrer dans le même lot, contrairement à s34 et s35.
- **n6 — minor — s05, s09, s11 : suppressions manquantes.** On ne peut supprimer ni une flashcard seule, ni un quiz, ni un examen. s17 AC1 et s30 AC2 supposent pourtant qu'on peut retirer une flashcard.
- **n7 — minor — s22, s52 : mesures à définir.**
  - Le PRD promet au professeur « les résultats aux quiz » ; s22 AC1 ne cite que « les quiz faits ».
  - s52 AC1 affiche une moyenne sans dire quel passage compte (dernier, meilleur ou tous), alors que tous sont conservés. Le « taux de participation » n'est pas défini non plus.
- **n8 — minor — s49, s54 : remplacement d'un responsable.** s49 AC5 retire l'accès à l'ancien responsable. Rien ne dit ce que devient l'accès technique à l'API qu'il a créé (s54 AC1), et qu'il a pu copier.
  - *Correction : un critère dans s54, qui arrive après s49.*
- **n9 — minor — s44, s60 : dépendances.**
  - s44 AC5 contient une exception sur les forfaits, livrés plus tard (s45, s46) : elle n'est pas testable dans s44. s46 AC6 la couvre déjà, donc la garder en note suffit.
  - s60 ferme les discussions de classe (note) sans déclarer s38 ni s40. L'ordre de la liste reste bon.
- **n10 — minor — taille de s54, s58 et s61.** Sept critères et deux acteurs pour s54 et s58 ; huit critères et onze dépendances pour s61. s58 et s61 ont un point de découpe ; s54 dit seulement de surveiller la taille.
- **n11 — minor — propositions à confirmer.** Trancher avant leur plan celles qui touchent aux données d'élèves : s22 (progression), s52 (minimum de 5 élèves), s53 (durée de l'accord), s54 (période, voir n1), s61 (signalements et traces conservés). Les autres peuvent attendre la validation du plan.

## Suivi des constats m1 à m10 du rapport précédent

| Constat | État | Preuve |
|---|---|---|
| m1 — accord API après suppression du professeur | résolu | s61 AC5 et note, alignés sur D-30 |
| m2 — effets du détachement d'une classe | résolu pour le détachement, qui n'existe plus (D-31, s51 AC5) ; **ouvert** pour les notes API d'un élève parti | n3 |
| m3 — vie des forfaits de classe et d'établissement | **partiellement résolu** : s48 AC8 et s60 AC7 ajoutés ; restent s59 et le renouvellement | n4 |
| m4 — une clé ou plusieurs | **ouvert** | n5 |
| m5 — retrait d'un bêta-testeur | résolu | règle du PRD, D-32, s44 AC5, s46 AC6 |
| m6 — dépôt sans moyen de paiement | résolu | s26 AC6, D-33 |
| m7 — suppressions manquantes | **ouvert** | n6 |
| m8 — résultats aux quiz | **ouvert** | n7 |
| m9 — taille de s54, s58, s61 | résolu pour la demande (point de découpe dans s61) ; la taille reste à surveiller | n10 |
| m10 — propositions à confirmer | **ouvert** | n11 |

Bilan : m1, m5, m6 et m9 sont résolus, m2 et m3 le sont en partie, m4, m7, m8 et m10 restent ouverts. n1, n2, n8 et n9 sont nouveaux.

## Verdict

Le périmètre du PRD 1.7 est couvert, rien n'en sort et l'ordre est exécutable. Aucun constat ne bloque l'architecture. Je recommande de traiter n1 à n5 avant elle : ce sont des décisions sur les données d'élèves, l'identité et le paiement, qui pèsent sur le modèle de données. Le reste peut attendre le plan de chaque story.

Max severity: minor
Stories ready: yes
