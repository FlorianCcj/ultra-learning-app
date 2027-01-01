# User Stories — Ultra Learning App

> One story = one shippable slice, written to be executed by an agent.
> Id format: `s<number>-<short-slug>` — reused in every pipeline file and in the branch name.

Source : [prd.md](prd.md), version 1.10.

## Notes communes à toutes les stories

- **Fichiers concernés** : aucun code n'existe encore. `/ztp-architect` fixe la structure, puis `/ztp-research` nomme les fichiers de chaque story.
- **Droits** : chaque lecture et chaque écriture vérifie côté serveur à qui appartient la donnée. Masquer un bouton ne suffit pas.
- **Écrans** : utilisables sur ordinateur et téléphone, en français.
- **Réglages** : durées, limites, seuils et prix en configuration, avec une valeur par défaut.
- **« Proposition »** dans une note : le PRD ne tranche pas. À confirmer à la validation du plan.
- **Livraisons groupées** : ces stories partent en production ensemble.
  - s15 et s16 : sinon, une adresse sans compte ne reçoit rien.
  - s34 et s35 : une clé affectée à une classe a tout de suite son plafond.
  - s45, s46 et s47 : aucun forfait sans suivi ni plafond global.
  - s56 et s57 : une clé d'établissement a tout de suite son plafond.
- **Référence** : `learning-app` montre un parcours, jamais du code à reprendre.

## Couverture du PRD

| # | Fonctionnalité | Stories |
|---|---|---|
| 1 | Compte et connexion | s01, s02, s03 |
| 2 | Google | s04 |
| 3 | Flashcards | s05 |
| 4 | Révision espacée | s06 |
| 5 | Cours et leçons | s07, s08 |
| 6 | Quiz | s09, s10 |
| 7 | Examens | s11, s12 |
| 8 | Partage | s15, s16, s17 |
| 9 | Classes | s18, s19, s20, s21, s24, s34, s36, s51, s60, s62 |
| 10 | Retours sur un cours | s23 |
| 11 | Progression des élèves | s22 |
| 12 | Établissement | s49, s50, s51 |
| 13 | Accès de l'établissement | s52, s53 |
| 14 | Document → cours | s26, s27, s29, s30, s31, s32, s62 |
| 15 | Relecture avant publication | s28, s30, s31, s36 |
| 16 | Clés d'API | s25, s34, s56, s58, s63 |
| 17 | Consommation et forfaits | s33, s35, s45, s46, s47, s48, s57, s59 |
| 18 | Discussion avec l'IA | s37, s38, s39, s40 |
| 19 | Signalements | s41, s42 |
| 20 | Notifications | s13, s14, s15, s18, s27, s33, s35, s43, s46, s48, s50, s51, s53, s54, s57, s58, s59, s60, s63, s64 |
| 21 | Accès de l'administrateur | s43 |
| 22 | Notes par API | s54, s55 |
| 23 | Suppression du compte | s61, s64 |
| 24 | Bêta-testeurs | s44 |

## Story s01-sign-up — Créer un compte et vérifier son e-mail
Source: docs/prd.md (fonctionnalité 1)

**As a** visiteur **I want** créer un compte avec mon e-mail et un mot de passe **so that** j'aie un espace à moi.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Un formulaire valide crée un compte non vérifié et envoie un message de vérification à l'adresse saisie.
- [ ] AC2 — Ouvrir le lien reçu vérifie l'adresse et connecte la personne à son espace.
- [ ] AC3 — Un formulaire invalide affiche l'erreur du champ concerné et ne crée aucun compte.
- [ ] AC4 — Une adresse déjà utilisée affiche la même confirmation qu'une adresse neuve, et ne crée pas de second compte.
- [ ] AC5 — Un lien expiré ou déjà utilisé est refusé et propose d'en recevoir un nouveau.
- [ ] AC6 — Un compte non vérifié n'accède à aucune page de l'espace personnel.

### Dependencies
Aucune

### Agentic notes
- Risque : l'envoi dépend d'un service externe ; un échec d'envoi doit laisser la personne redemander le message.
- Inscription ouverte à tous (D-14). La durée de validité du lien est configurable.
- Le nom n'est pas demandé ici : il l'est à la création ou à l'entrée dans une classe (D-34, s18-class-email-invite).

## Story s02-sign-in — Se connecter et se déconnecter
Source: docs/prd.md (fonctionnalité 1)

**As a** personne inscrite **I want** me connecter et me déconnecter **so that** je retrouve mes contenus en sécurité.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Des identifiants corrects ouvrent l'espace personnel, et la session reste ouverte après rechargement de la page.
- [ ] AC2 — Des identifiants faux affichent un message qui ne dit pas si l'adresse existe.
- [ ] AC3 — Se déconnecter ferme la session : la page précédente redemande de se connecter.
- [ ] AC4 — Après trop d'échecs successifs, les essais sont bloqués temporairement.

### Dependencies
s01-sign-up

### Agentic notes
- Le nombre d'essais, la durée du blocage et celle de la session sont configurables.

## Story s03-reset-password — Réinitialiser un mot de passe oublié
Source: docs/prd.md (fonctionnalité 1)

**As a** personne inscrite **I want** choisir un nouveau mot de passe si j'ai oublié le mien **so that** je ne perde pas mon compte.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Demander une réinitialisation envoie un lien à l'adresse d'un compte existant.
- [ ] AC2 — La demande affiche la même confirmation si l'adresse n'a pas de compte.
- [ ] AC3 — Le lien permet de choisir un nouveau mot de passe ; l'ancien ne marche plus.
- [ ] AC4 — Un lien expiré ou déjà utilisé est refusé.
- [ ] AC5 — Changer le mot de passe ferme les autres sessions ouvertes.

### Dependencies
s02-sign-in

### Agentic notes
- Risque : ce parcours ouvre un compte à qui détient le lien ; usage unique et durée courte.

## Story s04-google-sign-in — Se connecter avec Google
Source: docs/prd.md (fonctionnalité 2)

**As a** visiteur **I want** me connecter avec mon compte Google **so that** j'évite un mot de passe de plus.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Une première connexion Google crée un compte vérifié et ouvre l'espace personnel.
- [ ] AC2 — Une connexion suivante rouvre le même compte.
- [ ] AC3 — Si l'adresse Google vérifiée correspond à un compte existant, la personne retrouve ce compte, sans doublon.
- [ ] AC4 — Refuser l'autorisation chez Google ramène à la page de connexion avec un message.
- [ ] AC5 — Sans configuration Google, le bouton est absent et la connexion par e-mail fonctionne.

### Dependencies
s02-sign-in

### Agentic notes
- Risque : rattacher un compte Google à un compte existant peut permettre un vol de compte ; exiger une adresse vérifiée des deux côtés.
- Google est une alternative, jamais une obligation (D-07).
- Le nom du compte Google n'est pas enregistré (D-34).

## Story s05-create-flashcards — Créer un deck et ses flashcards
Source: docs/prd.md (fonctionnalité 3)

**As a** apprenant **I want** créer un deck et y ajouter des flashcards **so that** je prépare ce que je veux retenir.

### Complexity
2

### Acceptance criteria
- [ ] AC1 — Créer un deck avec un titre l'ajoute à la liste de mes decks ; le renommer affiche son nouveau titre.
- [ ] AC2 — Ajouter une flashcard avec un recto et un verso l'affiche dans le deck.
- [ ] AC3 — Un recto ou un verso vide affiche une erreur et n'enregistre rien.
- [ ] AC4 — Modifier une flashcard affiche son nouveau contenu.
- [ ] AC5 — Supprimer un deck demande une confirmation, puis le retire avec ses flashcards.
- [ ] AC6 — Ouvrir l'adresse d'un deck d'un autre compte est refusé.
- [ ] AC7 — Supprimer une flashcard la retire du deck, et les autres restent.

### Dependencies
s02-sign-in

### Agentic notes
- Référence : la création de decks dans `learning-app`, comme parcours seulement.

## Story s06-review-flashcards — Réviser ses flashcards en répétition espacée
Source: docs/prd.md (fonctionnalité 4)

**As a** apprenant **I want** revoir chaque flashcard au bon moment **so that** je retienne sans tout relire.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Une session présente seulement les cartes à revoir aujourd'hui.
- [ ] AC2 — Le verso apparaît après une action de l'apprenant, qui note ensuite sa réponse.
- [ ] AC3 — Une carte ratée revient plus tôt qu'une carte réussie.
- [ ] AC4 — Une carte réussie plusieurs fois de suite revient à des intervalles croissants.
- [ ] AC5 — Sans carte à revoir, la page l'indique et donne la date de la prochaine.

### Dependencies
s05-create-flashcards

### Agentic notes
- L'algorithme se choisit à la recherche ; le calcul de la prochaine date est une règle métier isolée, testée à dates fixes.
- L'avancement appartient à la personne, pas au deck : le partage en dépendra.

## Story s07-write-course — Écrire un cours en leçons
Source: docs/prd.md (fonctionnalité 5)

**As a** auteur **I want** écrire un cours découpé en leçons **so that** j'apprenne un sujet pas à pas.

### Complexity
2

### Acceptance criteria
- [ ] AC1 — Créer un cours avec un titre l'ajoute à la liste de mes cours ; le renommer affiche son nouveau titre.
- [ ] AC2 — Ajouter une leçon avec un titre et un contenu l'affiche dans le cours.
- [ ] AC3 — Changer l'ordre des leçons conserve le nouvel ordre après rechargement.
- [ ] AC4 — Marquer une leçon comme lue l'affiche comme lue pour cette personne.
- [ ] AC5 — Supprimer un cours demande une confirmation, puis le retire avec ses leçons.
- [ ] AC6 — Ouvrir l'adresse d'un cours d'un autre compte est refusé.
- [ ] AC7 — Modifier une leçon affiche son nouveau contenu.
- [ ] AC8 — Supprimer une leçon la retire du cours, et les autres gardent leur ordre.

### Dependencies
s02-sign-in

### Agentic notes
- « Leçon lue » servira à la progression.
- Le contenu affiché est nettoyé : aucun code saisi ne s'exécute.

## Story s08-link-flashcards — Associer des flashcards à une leçon
Source: docs/prd.md (fonctionnalité 5)

**As a** auteur **I want** associer un deck à une leçon **so that** on puisse réviser juste après avoir lu.

### Complexity
2

### Acceptance criteria
- [ ] AC1 — Associer un de mes decks à une leçon l'affiche dans cette leçon.
- [ ] AC2 — Depuis la leçon, un bouton lance la révision du deck associé.
- [ ] AC3 — Retirer l'association garde le deck et ses flashcards.
- [ ] AC4 — Supprimer un deck associé le retire de la leçon sans supprimer la leçon.

### Dependencies
s06-review-flashcards, s07-write-course

### Agentic notes
- Un deck peut être associé à plusieurs leçons.

## Story s09-write-quiz — Écrire un quiz pour un cours
Source: docs/prd.md (fonctionnalité 6)

**As a** auteur **I want** écrire un quiz rattaché à un cours **so that** je propose un entraînement.

### Complexity
2

### Acceptance criteria
- [ ] AC1 — Créer un quiz dans un cours l'affiche dans ce cours.
- [ ] AC2 — Ajouter une question à choix unique, à choix multiples ou vrai/faux l'enregistre avec sa bonne réponse.
- [ ] AC3 — Une question sans bonne réponse affiche une erreur et n'est pas enregistrée.
- [ ] AC4 — Une question enregistrée avec une explication la conserve ; sans explication, elle est acceptée aussi.
- [ ] AC5 — Supprimer une question la retire du quiz.
- [ ] AC6 — Modifier une question affiche son nouveau contenu et sa nouvelle bonne réponse.
- [ ] AC7 — Supprimer un quiz demande une confirmation, puis le retire du cours avec ses questions.

### Dependencies
s07-write-course

### Agentic notes
- Correction automatique seulement (D-11) : aucune réponse libre. Trois types de questions (D-19).

## Story s10-take-quiz — S'entraîner avec un quiz
Source: docs/prd.md (fonctionnalité 6)

**As a** apprenant **I want** répondre à un quiz et voir tout de suite mes erreurs **so that** je progresse en m'entraînant.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Répondre à une question affiche aussitôt si elle est juste, avec la bonne réponse et l'explication.
- [ ] AC2 — Une question à choix multiples est juste seulement si toutes les bonnes réponses, et elles seules, sont cochées.
- [ ] AC3 — La fin du quiz affiche le nombre de bonnes réponses.
- [ ] AC4 — Refaire le quiz conserve le résultat précédent.

### Dependencies
s09-write-quiz

### Agentic notes
- La correction se calcule côté serveur ; la bonne réponse n'est pas envoyée avant celle de l'apprenant.

## Story s11-write-exam — Écrire un examen pour un cours
Source: docs/prd.md (fonctionnalité 7)

**As a** auteur **I want** écrire un examen rattaché à un cours **so that** on puisse valider les acquis.

### Complexity
2

### Acceptance criteria
- [ ] AC1 — Créer un examen dans un cours l'affiche dans ce cours, distinct des quiz.
- [ ] AC2 — Ajouter une question avec un nombre de points l'enregistre.
- [ ] AC3 — Ouvrir un examen le rend visible des apprenants ; un examen sans question ne peut pas être ouvert.
- [ ] AC4 — Supprimer une question la retire de l'examen.
- [ ] AC5 — Modifier une question ou ses points enregistre le changement.
- [ ] AC6 — Supprimer un examen demande une confirmation, puis le retire du cours avec ses questions.

### Dependencies
s09-write-quiz

### Agentic notes
- Mêmes types de questions que les quiz : réutiliser, ne pas dupliquer.

## Story s12-take-exam — Passer un examen noté sur 20
Source: docs/prd.md (fonctionnalité 7)

**As a** apprenant **I want** passer un examen et obtenir une note **so that** je sache si je maîtrise le cours.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Pendant l'examen, aucune correction n'est affichée.
- [ ] AC2 — Terminer l'examen affiche une note sur 20, calculée selon les points des questions ; une question sans réponse compte zéro.
- [ ] AC3 — Le corrigé est visible une fois l'examen terminé.
- [ ] AC4 — Quitter puis revenir reprend l'examen avec les réponses déjà données.
- [ ] AC5 — Repasser l'examen ajoute un passage ; tous les passages restent visibles avec leur date et leur note.
- [ ] AC6 — Modifier un examen déjà passé ne change pas les notes existantes.
- [ ] AC7 — Supprimer un examen garde la note et la date des passages déjà faits.

### Dependencies
s11-write-exam

### Agentic notes
- Servira au test avant et après de l'hypothèse. Fixer la règle d'arrondi de la note.
- Arrondi de la note : au dixième (proposition).
- Garder les notes d'un examen supprimé est une proposition, sur le modèle de s61-delete-account (AC8).

## Story s13-review-reminder — Recevoir un rappel de révision
Source: docs/prd.md (fonctionnalité 20)

**As a** apprenant **I want** être prévenu quand des cartes sont à revoir **so that** je n'oublie pas de réviser.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Si des cartes sont à revoir, un rappel apparaît dans l'application à l'heure prévue.
- [ ] AC2 — Le même rappel est envoyé par e-mail.
- [ ] AC3 — Sans carte à revoir, aucun rappel n'est envoyé.
- [ ] AC4 — Un seul rappel part par jour, même si l'envoi est relancé.
- [ ] AC5 — Ouvrir une notification la marque comme lue et mène à la révision.

### Dependencies
s06-review-flashcards

### Agentic notes
- Risque : envoi programmé et service externe ; éviter les doublons et tenir compte du fuseau horaire.
- Pose le centre de notifications que les stories suivantes réutilisent. L'heure par défaut est configurable.

## Story s14-notification-settings — Régler ses notifications
Source: docs/prd.md (fonctionnalité 20)

**As a** personne inscrite **I want** choisir quelles notifications je reçois et par quel canal **so that** je ne sois pas dérangé.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Couper le rappel de révision arrête ses envois.
- [ ] AC2 — Choisir l'application ou l'e-mail pour un type respecte ce canal.
- [ ] AC3 — Un type déclaré « ne peut pas être coupé » est affiché comme tel, et une tentative de le couper est refusée.
- [ ] AC4 — Un nouveau compte reçoit les réglages par défaut.
- [ ] AC5 — Pour un type « canal au choix », couper le dernier canal actif est refusé.

### Dependencies
s13-review-reminder

### Agentic notes
- La liste de ce qui peut être coupé est dans le PRD, « Règles : notifications ». Chaque story suivante déclare son type ici.

## Story s15-share-read — Partager un deck ou un cours en lecture
Source: docs/prd.md (fonctionnalités 8, 20)

**As a** auteur **I want** partager un deck ou un cours avec une personne **so that** je l'aide à apprendre.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Partager avec l'adresse d'une personne inscrite lui donne accès en lecture et lui envoie une notification.
- [ ] AC2 — Partager un cours donne accès à ses leçons, decks associés, quiz et examens.
- [ ] AC3 — Le destinataire révise avec son propre avancement, sans changer celui de l'auteur.
- [ ] AC4 — Le destinataire ne peut ni modifier, ni supprimer, ni repartager.
- [ ] AC5 — Retirer le partage ferme l'accès aussitôt.

### Dependencies
s08-link-flashcards, s10-take-quiz, s12-take-exam, s14-notification-settings

### Agentic notes
- Risque : contrôle des droits sur chaque lecture, y compris sur les contenus liés au cours.
- Tout le monde peut partager, y compris entre élèves.
- Une adresse sans compte est traitée par s16-share-invite ; en attendant, l'écran affiche la même confirmation dans tous les cas.
- À livrer avec s16-share-invite dans le même lot : d'ici là, une adresse sans compte ne reçoit rien.

## Story s16-share-invite — Partager avec une personne sans compte
Source: docs/prd.md (fonctionnalité 8)

**As a** auteur **I want** partager avec quelqu'un qui n'a pas encore de compte **so that** il puisse nous rejoindre et apprendre.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Partager avec une adresse sans compte envoie une invitation par e-mail.
- [ ] AC2 — L'accès s'ouvre quand un compte est créé et vérifié avec cette adresse.
- [ ] AC3 — Un compte créé avec une autre adresse n'ouvre pas l'accès.
- [ ] AC4 — Retirer le partage avant l'inscription annule l'invitation.
- [ ] AC5 — L'écran affiche la même confirmation, que l'adresse ait un compte ou non.

### Dependencies
s15-share-read

### Agentic notes
- Le droit choisi (lecture) est conservé jusqu'à l'inscription. Éviter l'envoi en masse : limiter le nombre d'invitations par jour, par configuration.
- Inviter une adresse sans compte à un partage est une proposition : le PRD ne le prévoit que pour les classes.

## Story s17-share-edit — Partager en modification
Source: docs/prd.md (fonctionnalité 8)

**As a** auteur **I want** autoriser une personne à modifier mon deck ou mon cours **so that** nous l'améliorions ensemble.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Une personne autorisée en modification peut ajouter, modifier et retirer du contenu.
- [ ] AC2 — Elle ne peut ni supprimer le deck ou le cours, ni gérer ses partages.
- [ ] AC3 — Passer un partage de modification à lecture bloque aussitôt ses modifications.
- [ ] AC4 — Enregistrer à partir d'une version dépassée affiche un avertissement et n'écrase pas le travail de l'autre.
- [ ] AC5 — Partager en modification avec une adresse sans compte ouvre le droit de modifier après l'inscription.

### Dependencies
s15-share-read, s16-share-invite

### Agentic notes
- Risque : écrasement du travail d'autrui. La modification simultanée est hors périmètre : détecter le conflit suffit.

## Story s18-class-email-invite — Créer une classe et inviter par e-mail
Source: docs/prd.md (fonctionnalités 9, 20)

**As a** professeur **I want** créer une classe et inviter mes élèves par e-mail **so that** je les réunisse avec leur accord.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Créer une classe fait de son créateur le professeur de cette classe.
- [ ] AC2 — Inviter une adresse envoie un e-mail, et, si un compte existe, une notification qui ne peut pas être coupée.
- [ ] AC3 — Avant de répondre, l'élève voit qui verra quelles données, selon le tableau du PRD.
- [ ] AC4 — Accepter ajoute l'élève à la classe ; refuser ne l'ajoute pas.
- [ ] AC5 — Tant que l'élève n'a pas accepté, le professeur ne voit de lui que l'adresse invitée.
- [ ] AC6 — Une personne sans compte retrouve l'invitation après avoir créé et vérifié son compte.
- [ ] AC7 — Le professeur voit la liste des élèves qui ont accepté, avec leur nom et leur adresse e-mail.
- [ ] AC8 — Créer une classe ou accepter une invitation demande un nom à une personne qui n'en a pas encore ; sans nom, l'action n'aboutit pas.
- [ ] AC9 — La personne peut modifier son nom, et les classes affichent le nouveau.

### Dependencies
s14-notification-settings

### Agentic notes
- Risque : consentement et rôles ; l'accord est enregistré avec sa date et le texte affiché.
- Le nom est demandé une seule fois, puis réutilisé dans les classes suivantes (D-34). Neuf critères : si le plan déborde, séparer la gestion du nom (AC8, AC9).

## Story s19-class-code — Rejoindre une classe par code ou lien
Source: docs/prd.md (fonctionnalité 9)

**As a** professeur **I want** partager un code ou un lien d'invitation **so that** ma classe entre sans que je saisisse chaque adresse.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Créer une invitation donne un code et un lien qui mènent à la même classe.
- [ ] AC2 — Une limite d'utilisations atteinte refuse la personne suivante avec un message.
- [ ] AC3 — Une invitation dont la durée est dépassée est refusée avec un message.
- [ ] AC4 — Sans limite ni durée, l'invitation reste valable jusqu'à sa désactivation par le professeur.
- [ ] AC5 — La personne voit quelles données seront communiquées, puis accepte ou refuse ; seul un accord compte comme une utilisation.
- [ ] AC6 — Une personne sans compte retrouve l'invitation après avoir créé et vérifié son compte.

### Dependencies
s18-class-email-invite

### Agentic notes
- Deux personnes sur la dernière place : une seule entre. Limiter les essais de codes au hasard.
- Accepter demande le nom s'il manque, comme dans s18-class-email-invite (D-34).

## Story s20-class-course — Donner un cours à une classe
Source: docs/prd.md (fonctionnalité 9)

**As a** professeur **I want** mettre un de mes cours à disposition de ma classe **so that** mes élèves apprennent avec.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Un cours donné à la classe apparaît chez chaque élève de la classe.
- [ ] AC2 — L'élève peut lire les leçons, réviser les decks et faire les quiz et examens du cours.
- [ ] AC3 — L'élève ne peut pas modifier le cours.
- [ ] AC4 — Une personne hors de la classe ne peut pas ouvrir le cours.
- [ ] AC5 — Retirer le cours ferme l'accès des élèves et conserve leurs résultats.

### Dependencies
s15-share-read, s18-class-email-invite

### Agentic notes
- Risque : un nouveau chemin d'accès aux contenus ; réutiliser le contrôle de droits du partage.

## Story s21-class-contributions — Autoriser les élèves à ajouter du contenu
Source: docs/prd.md (fonctionnalité 9)

**As a** professeur **I want** choisir si mes élèves peuvent ajouter leurs cours à la classe **so that** je garde la main sur le contenu.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Par défaut, un élève ne peut rien ajouter.
- [ ] AC2 — Autorisation active : un élève ajoute un de ses cours, visible par toute la classe.
- [ ] AC3 — Autorisation retirée : l'ajout est refusé, et les cours déjà ajoutés restent visibles.
- [ ] AC4 — Le professeur peut retirer de la classe un cours ajouté par un élève.

### Dependencies
s20-class-course

### Agentic notes
- Risque : droits croisés élève, professeur et classe. Le même réglage vaudra pour le dépôt de documents.
- Un cours généré puis ajouté ici devra aussi attendre l'approbation du professeur, si elle est activée : voir s36-approve-generated (D-41).

## Story s22-student-progress — Suivre la progression de ses élèves
Source: docs/prd.md (fonctionnalité 11)

**As a** professeur **I want** voir où en est chaque élève **so that** j'aide ceux qui bloquent.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — La liste de la classe montre, par élève, les leçons lues, les cartes révisées, les quiz faits et les notes d'examens.
- [ ] AC2 — Ouvrir un élève montre le détail par cours de la classe.
- [ ] AC3 — L'activité hors des cours de la classe n'apparaît jamais.
- [ ] AC4 — Un professeur ne peut pas ouvrir la progression d'une classe qui n'est pas la sienne.
- [ ] AC5 — Un élève ne peut pas voir la progression d'un autre.

### Dependencies
s20-class-course

### Agentic notes
- Risque : le professeur voit les données d'autrui ; filtrer par classe à chaque lecture.
- La définition de la progression est une proposition : la revue du PRD l'a laissée ouverte.

## Story s23-course-feedback — Donner son retour sur un cours
Source: docs/prd.md (fonctionnalité 10)

**As a** élève **I want** dire ce qui m'aide ou me bloque dans un cours **so that** le professeur l'améliore.

### Complexity
2

### Acceptance criteria
- [ ] AC1 — Envoyer un retour sur une leçon l'enregistre et le confirme.
- [ ] AC2 — Le professeur voit la liste des retours de son cours, avec la leçon et l'auteur.
- [ ] AC3 — Un autre élève ne voit pas ce retour.

### Dependencies
s20-class-course

### Agentic notes
- À distinguer du signalement d'un problème de l'application (s41-report-problem).

## Story s24-leave-class — Quitter une classe
Source: docs/prd.md (fonctionnalité 9)

**As a** élève **I want** quitter une classe quand je veux **so that** j'arrête de communiquer mes données.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Quitter demande une confirmation qui annonce que le professeur garde les résultats d'avant le départ, que les cours ajoutés sont retirés et qu'il faudra une nouvelle invitation pour revenir.
- [ ] AC2 — Après le départ, l'élève n'accède plus aux cours de la classe.
- [ ] AC3 — Ce que l'élève fait après son départ n'est jamais visible du professeur.
- [ ] AC4 — L'élève peut revenir seulement par une nouvelle invitation, avec un nouvel accord.
- [ ] AC5 — Le professeur voit toujours les résultats obtenus avant le départ.
- [ ] AC6 — Les cours que l'élève avait ajoutés sont retirés de la classe.

### Dependencies
s22-student-progress, s21-class-contributions

### Agentic notes
- Les résultats antérieurs restent visibles du professeur (D-20).
- Le retrait des cours ajoutés (AC6) est une proposition.

## Story s25-personal-api-key — Déposer sa clé d'API
Source: docs/prd.md (fonctionnalité 16)

**As a** apprenant **I want** déposer ma propre clé d'API **so that** je paie directement mon utilisation de l'IA.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Une clé valide est vérifiée auprès du service, puis enregistrée.
- [ ] AC2 — Une clé refusée par le service affiche une erreur et n'est pas enregistrée.
- [ ] AC3 — Après l'enregistrement, seule une partie de la clé est affichée.
- [ ] AC4 — Supprimer une clé la retire de l'application, sans toucher aux autres.
- [ ] AC5 — Aucun autre compte ne peut voir cette clé.
- [ ] AC6 — Une personne peut enregistrer plusieurs clés, chacune avec un nom, et choisit celle qui paie son utilisation personnelle.

### Dependencies
s02-sign-in

### Agentic notes
- Risque : un secret appartenant à un tiers ; protégé au repos, jamais dans les journaux, les erreurs ou un signalement.
- Plusieurs clés par personne (D-38). Le plafond de chacune arrive avec s33-key-usage-cap.

## Story s26-course-from-markdown — Transformer un document Markdown en cours
Source: docs/prd.md (fonctionnalité 14)

**As a** apprenant **I want** déposer un document Markdown et obtenir un cours en leçons **so that** je comprenne mieux qu'avec le document seul.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Déposer un fichier lance la génération, et la personne peut continuer à utiliser l'application.
- [ ] AC2 — L'état affiché passe de « en cours » à « terminé » ou « échoué ».
- [ ] AC3 — Une génération terminée crée un brouillon de cours en leçons, visible de son seul auteur.
- [ ] AC4 — Un échec affiche sa raison et ne laisse aucun brouillon incomplet.
- [ ] AC5 — Un fichier trop gros, vide ou d'un autre format est refusé avant tout appel à l'IA.
- [ ] AC6 — Sans moyen de payer l'IA, le dépôt est refusé avec une explication, et la page propose d'écrire son cours soi-même.
- [ ] AC7 — Avant le dépôt, l'écran rappelle de ne déposer que ce qu'on a le droit d'utiliser.

### Dependencies
s07-write-course, s25-personal-api-key

### Agentic notes
- Risque : service externe lent et payant, travail en arrière-plan ; aucune relance automatique illimitée.
- Le contenu du document est une donnée, jamais une consigne pour l'IA. Taille maximale configurable.
- La notification et la relance arrivent avec s27-generation-alert.
- Premier morceau de la fonctionnalité 14, notée 5 : le format le plus simple d'abord.
- Sans IA, tout le reste fonctionne : écrire ses leçons, flashcards, quiz et examens, et recevoir des partages (D-33).

## Story s27-generation-alert — Être prévenu et relancer une génération
Source: docs/prd.md (fonctionnalités 14, 20)

**As a** apprenant **I want** être prévenu quand mon cours est prêt ou a échoué **so that** je n'aie pas à surveiller la page.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Une génération terminée envoie une notification qui mène au brouillon.
- [ ] AC2 — Une génération échouée envoie une notification qui donne la raison.
- [ ] AC3 — Relancer après un échec refait la génération à partir du même document.
- [ ] AC4 — Relancer deux fois de suite ne lance qu'une seule génération.
- [ ] AC5 — Couper ce type de notification arrête ses envois.

### Dependencies
s14-notification-settings, s26-course-from-markdown

### Agentic notes
- Chaque relance coûte de l'argent : jamais de relance automatique illimitée.

## Story s28-review-generated — Relire puis publier un cours généré
Source: docs/prd.md (fonctionnalité 15)

**As a** auteur **I want** relire et corriger un cours généré avant de le publier **so that** personne n'apprenne une erreur.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Un brouillon affiche clairement qu'il a été généré et n'est pas relu.
- [ ] AC2 — L'auteur peut modifier ou retirer chaque leçon du brouillon.
- [ ] AC3 — Un brouillon ne peut être ni partagé, ni donné à une classe.
- [ ] AC4 — Publier transforme le brouillon en cours ordinaire.
- [ ] AC5 — Rejeter le brouillon le supprime après confirmation.

### Dependencies
s20-class-course, s26-course-from-markdown

### Agentic notes
- Dans une classe, l'approbation du professeur peut s'ajouter à la relecture : voir s36-approve-generated.

## Story s29-course-from-pdf-word — Partir d'un PDF ou d'un Word
Source: docs/prd.md (fonctionnalité 14)

**As a** apprenant **I want** déposer un PDF ou un Word **so that** j'utilise les documents que j'ai déjà.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Un PDF avec du texte produit un brouillon de cours.
- [ ] AC2 — Un document Word produit un brouillon de cours.
- [ ] AC3 — Un PDF scanné, sans texte, est refusé avec une explication.
- [ ] AC4 — Un fichier protégé ou abîmé est refusé avec une explication.
- [ ] AC5 — Un fichier dont le contenu ne correspond pas à son extension est refusé.

### Dependencies
s28-review-generated

### Agentic notes
- Les PDF scannés sont hors périmètre. Un fichier déposé est non fiable : limiter la taille, la durée et les ressources du traitement.

## Story s30-generate-flashcards — Générer les flashcards d'un document
Source: docs/prd.md (fonctionnalités 14, 15)

**As a** apprenant **I want** obtenir des flashcards à partir de mon document **so that** je n'aie plus à les écrire à la main.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Une génération produit des flashcards associées aux leçons du brouillon.
- [ ] AC2 — L'auteur peut modifier ou retirer chaque flashcard avant de publier.
- [ ] AC3 — Publier le cours rend ses flashcards révisables.
- [ ] AC4 — Si les flashcards échouent, les leçons restent utilisables et l'échec est affiché.

### Dependencies
s08-link-flashcards, s28-review-generated

### Agentic notes
- Risque : qualité variable de l'IA ; valider la forme de chaque réponse avant de l'enregistrer.

## Story s31-generate-tests — Générer les quiz et examens d'un document
Source: docs/prd.md (fonctionnalités 14, 15)

**As a** apprenant **I want** obtenir des quiz et un examen à partir de mon document **so that** je vérifie que je le connais.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Une génération produit au moins un quiz et un examen rattachés au brouillon.
- [ ] AC2 — Une question mal formée, sans type accepté ou sans bonne réponse, est écartée et n'apparaît pas dans le brouillon.
- [ ] AC3 — L'auteur peut modifier ou retirer chaque question avant de publier.
- [ ] AC4 — Publier le cours permet de faire ses quiz et ses examens.

### Dependencies
s10-take-quiz, s12-take-exam, s28-review-generated

### Agentic notes
- Risque : une bonne réponse fausse trompe l'apprenant ; la relecture la montre clairement.

## Story s32-web-sources — Compléter un cours avec Internet
Source: docs/prd.md (fonctionnalité 14)

**As a** apprenant **I want** que l'IA complète et vulgarise mon document avec Internet **so that** je comprenne mieux les points difficiles.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Un passage venu d'Internet affiche sa source avec un lien.
- [ ] AC2 — Un passage venu du document se distingue d'un ajout venu d'Internet.
- [ ] AC3 — Un ajout sans source n'apparaît pas dans le brouillon.
- [ ] AC4 — Si la recherche échoue, le cours est généré avec le document seul et le signale.

### Dependencies
s28-review-generated

### Agentic notes
- Risque : pages externes non fiables ; leur texte est une donnée, jamais une consigne. Ne pas recopier de longs extraits.
- Le document reste la base.

## Story s33-key-usage-cap — Suivre et plafonner la dépense d'une clé
Source: docs/prd.md (fonctionnalités 17, 20)

**As a** propriétaire d'une clé **I want** voir ma consommation et fixer un plafond mensuel **so that** j'évite une mauvaise surprise.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — La page affiche la consommation du mois pour la clé.
- [ ] AC2 — Fixer un plafond l'enregistre et affiche ce qui reste.
- [ ] AC3 — Approcher du plafond envoie une seule alerte, par le canal choisi.
- [ ] AC4 — Une fois le plafond atteint, une nouvelle demande à l'IA est refusée avec une explication.
- [ ] AC5 — Le mois suivant, l'IA est de nouveau disponible.

### Dependencies
s14-notification-settings, s26-course-from-markdown

### Agentic notes
- Seuil d'alerte configurable, 80 % par défaut (proposition). Le coût est une estimation, affichée comme telle.
- Des demandes simultanées ne doivent pas dépasser le plafond : réserver le coût avant l'appel.

## Story s62-class-document — Déposer un document dans une classe
Source: docs/prd.md (fonctionnalités 9, 14)

**As a** membre d'une classe **I want** déposer un document dans la classe **so that** toute la classe profite du cours qui en est tiré.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Un élève autorisé à ajouter du contenu dépose un document dans la classe en choisissant de payer lui-même : un brouillon de cours lié à cette classe est créé.
- [ ] AC2 — Sans cette autorisation, le dépôt d'un élève est refusé avant tout appel à l'IA.
- [ ] AC3 — Le brouillon n'est visible que de son auteur, ni du professeur, ni des autres élèves.
- [ ] AC4 — Publier le brouillon le rend visible de toute la classe.
- [ ] AC5 — Le professeur n'a pas besoin de cette autorisation ; tant que la classe n'a aucun moyen de payer, son dépôt est refusé avec une explication.
- [ ] AC6 — Une personne qui n'est pas dans la classe ne peut rien y déposer.

### Dependencies
s21-class-contributions, s28-review-generated

### Agentic notes
- Le réglage d'autorisation est celui de s21-class-contributions, à réutiliser. Les contrôles du fichier et le rappel sur le droit d'auteur sont ceux de s26-course-from-markdown.
- Le moyen de paiement de la classe arrive avec s34-class-api-key. D'ici là, seul un élève qui paie lui-même peut déposer.
- L'approbation par le professeur arrive avec s36-approve-generated.
- Un brouillon visible de son seul auteur, même du professeur : proposition.

## Story s34-class-api-key — Affecter une clé à sa classe
Source: docs/prd.md (fonctionnalités 9, 16)

**As a** professeur **I want** affecter une de mes clés à ma classe **so that** mes élèves n'aient rien à payer.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Affecter une clé à la classe la fait payer les documents déposés dans la classe.
- [ ] AC2 — L'élève qui choisit de payer lui-même consomme son propre moyen, pas celui de la classe.
- [ ] AC3 — Un élève ne voit jamais la clé, même en partie.
- [ ] AC4 — Un document déposé hors de la classe ne consomme jamais la clé de la classe.
- [ ] AC5 — Une clé personnelle que le professeur n'a pas affectée à la classe n'y est jamais utilisée.
- [ ] AC6 — Retirer la clé d'une classe sans établissement ferme l'IA avec une explication, sauf si l'élève paie.
- [ ] AC7 — Supprimer une clé affectée à une classe demande une confirmation qui nomme la classe, puis y arrête l'IA avec une explication, jusqu'au choix d'un autre moyen.

### Dependencies
s62-class-document, s33-key-usage-cap

### Agentic notes
- Risque : dépenser l'argent de la mauvaise personne ; la règle de paiement est isolée et testée cas par cas.
- L'approbation par le professeur arrive avec s36-approve-generated.
- C'est le montage prévu pour la phase de test.
- L'établissement n'existe pas encore ici : sa clé par défaut arrive avec s56-school-api-key, et la clé imposée avec s63-impose-class-key.
- Le plafond de la classe arrive avec s35-class-key-cap : livrer les deux dans le même lot. D'ici là, le plafond général de la clé (s33-key-usage-cap) protège le budget.

## Story s35-class-key-cap — Suivre et plafonner la dépense d'une classe
Source: docs/prd.md (fonctionnalités 17, 20)

**As a** professeur **I want** suivre la dépense de ma classe et la plafonner **so that** je garde mon budget sous contrôle.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Le professeur fixe le plafond mensuel de la classe, et voit la dépense de la classe et ce qui reste.
- [ ] AC2 — Approcher du plafond de la classe envoie une seule alerte au professeur, par le canal choisi.
- [ ] AC3 — Plafond de la classe atteint, l'IA s'arrête dans la classe, sans passer à une autre clé et sans bloquer l'usage personnel du professeur.
- [ ] AC4 — La dépense de la classe compte aussi dans le plafond général de la clé : ce plafond atteint, l'IA s'arrête pour la classe et pour le professeur.
- [ ] AC5 — Un élève ne voit pas la dépense de la classe.

### Dependencies
s34-class-api-key

### Agentic notes
- Étendre le plafond de s33-key-usage-cap, ne pas le dupliquer. Deux plafonds s'appliquent à une même dépense (D-29) : réserver le coût dans les deux avant l'appel.

## Story s36-approve-generated — Approuver les cours générés par les élèves
Source: docs/prd.md (fonctionnalités 9, 15)

**As a** professeur **I want** choisir si les cours générés par mes élèves attendent mon approbation **so that** je contrôle ce que la classe apprend.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Approbation activée : un cours généré par un élève est, dès qu'il entre dans la classe, qu'il y ait été déposé ou qu'il ait été généré ailleurs puis ajouté, « en attente » et invisible des autres élèves.
- [ ] AC2 — Approuver le rend visible de toute la classe.
- [ ] AC3 — Refuser le laisse à son auteur seul, qui voit le refus.
- [ ] AC4 — Approbation désactivée : le cours est visible de la classe dès que son auteur l'a relu et publié.
- [ ] AC5 — Un élève ne peut pas changer ce réglage.
- [ ] AC6 — Modifier un cours approuvé le remet « en attente » et le retire aux autres élèves jusqu'à une nouvelle approbation.

### Dependencies
s62-class-document

### Agentic notes
- Réglage propre à chaque classe (D-21). Activé par défaut (proposition).
- La relecture par l'auteur (s28-review-generated) reste obligatoire dans les deux cas.
- L'origine générée d'un cours est conservée après sa publication, pour que l'approbation ne soit pas contournée (D-41). L'ajout par s21-class-contributions passe par ce contrôle.

## Story s37-ai-chat — Discuter avec l'IA sur une leçon
Source: docs/prd.md (fonctionnalité 18)

**As a** apprenant **I want** demander à l'IA de clarifier ou reformuler une leçon **so that** je débloque ce que je n'ai pas compris.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Poser une question depuis une leçon envoie à l'IA la question et le contenu de cette leçon, puis affiche la réponse.
- [ ] AC2 — Demander une reformulation ne modifie pas le cours.
- [ ] AC3 — La conversation est retrouvée en revenant sur la leçon, par son seul auteur.
- [ ] AC4 — Sur un cours de classe, la classe paie ; ailleurs, la personne paie.
- [ ] AC5 — Sans clé disponible ou plafond atteint, la discussion explique pourquoi elle est fermée.

### Dependencies
s34-class-api-key

### Agentic notes
- Risque : coût qui grandit avec la conversation ; limiter sa longueur par configuration.
- Cette story livre le mode privé (D-23). Les modes de classe arrivent avec s38-class-ai-chat et s39-anonymous-question.
- L'IA qui améliore seule le cours est hors périmètre.

## Story s38-class-ai-chat — Discuter avec l'IA devant la classe
Source: docs/prd.md (fonctionnalité 18)

**As a** élève **I want** poser ma question à l'IA dans une discussion que toute la classe voit **so that** les autres profitent de la réponse.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Avant l'envoi, l'élève choisit entre une discussion privée et une discussion de classe.
- [ ] AC2 — Une question posée dans la classe, sa réponse et le nom de son auteur sont visibles de la classe et du professeur.
- [ ] AC3 — Un autre élève de la classe peut poursuivre la même discussion.
- [ ] AC4 — Une personne hors de la classe ne peut pas ouvrir la discussion.
- [ ] AC5 — Une discussion privée n'apparaît ni à la classe ni au professeur.
- [ ] AC6 — La discussion consomme le moyen de paiement de la classe.

### Dependencies
s37-ai-chat

### Agentic notes
- Risque : publier par erreur une question privée ; le mode choisi reste visible pendant la saisie, et le mode privé est celui par défaut.
- Seules des questions à l'IA y sont possibles : la messagerie entre utilisateurs est hors périmètre.
- Qu'un autre élève puisse poursuivre la discussion (AC3) est une proposition.

## Story s39-anonymous-question — Poser une question anonyme dans la classe
Source: docs/prd.md (fonctionnalité 18)

**As a** élève **I want** poser une question à l'IA devant la classe sans montrer mon nom **so that** j'ose demander ce que je n'ai pas compris.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Une question anonyme apparaît à la classe sans le nom de son auteur.
- [ ] AC2 — Avant l'envoi, l'élève lit que le professeur peut révéler son identité.
- [ ] AC3 — Le professeur voit la question comme anonyme, et peut en révéler l'auteur par une action.
- [ ] AC4 — L'auteur révélé n'est visible que du professeur.
- [ ] AC5 — Aucune donnée reçue par le navigateur d'un autre élève ne permet de retrouver l'auteur.

### Dependencies
s38-class-ai-chat

### Agentic notes
- Risque : un identifiant, une image de profil ou un ordre d'affichage peut trahir l'auteur : vérifier la réponse du serveur, pas seulement l'écran.

## Story s40-close-class-chat — Fermer une discussion de la classe
Source: docs/prd.md (fonctionnalité 18)

**As a** professeur **I want** fermer une discussion de classe avec l'IA **so that** elle ne devienne ni trop longue ni trop coûteuse.

### Complexity
2

### Acceptance criteria
- [ ] AC1 — Fermer une discussion empêche toute nouvelle question, et chacun la voit « fermée ».
- [ ] AC2 — Une discussion fermée reste lisible par la classe.
- [ ] AC3 — Une nouvelle discussion ne reprend pas le contenu de celle qui est fermée.
- [ ] AC4 — Un élève ne peut pas fermer une discussion de classe.

### Dependencies
s38-class-ai-chat

### Agentic notes
- But : éviter la surcharge de contexte. La limite de longueur de s37-ai-chat reste active.

## Story s41-report-problem — Signaler un problème de l'application
Source: docs/prd.md (fonctionnalité 19)

**As a** personne inscrite **I want** signaler un problème avec des images **so that** il soit corrigé.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Envoyer une description, avec ou sans image, enregistre un signalement « nouveau » et le confirme.
- [ ] AC2 — Une quatrième image, un fichier trop gros ou d'un autre format est refusé.
- [ ] AC3 — Avant l'envoi, la page, l'heure, le navigateur et la version joints sont affichés.
- [ ] AC4 — Un rappel demande de masquer les données personnelles visibles sur les images.
- [ ] AC5 — La personne voit la liste de ses signalements et leur état.

### Dependencies
s02-sign-in

### Agentic notes
- Retirer les données cachées des images, comme le lieu de prise de vue. Aucune clé d'API dans le contexte joint.

## Story s42-handle-reports — Traiter les signalements
Source: docs/prd.md (fonctionnalité 19)

**As a** administrateur **I want** voir et suivre les signalements **so that** je corrige les problèmes.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — L'administrateur voit tous les signalements, avec description, images et contexte.
- [ ] AC2 — Passer un signalement à « en cours » ou « résolu » change l'état vu par son auteur.
- [ ] AC3 — Filtrer par état n'affiche que les signalements concernés.
- [ ] AC4 — Une personne qui n'est pas administrateur reçoit un refus, y compris sur l'adresse directe d'une image.

### Dependencies
s41-report-problem

### Agentic notes
- Risque : premier rôle global de l'application. L'administrateur est désigné par configuration, jamais depuis un écran public.

## Story s43-admin-view-as — Voir l'application comme la personne la voit
Source: docs/prd.md (fonctionnalités 20, 21)

**As a** administrateur **I want** ouvrir l'application comme la personne qui a un problème **so that** je reproduise l'erreur.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — L'accès s'ouvre depuis un signalement ou après la saisie d'un motif ; sans l'un des deux, il est refusé.
- [ ] AC2 — Pendant l'accès, un bandeau indique quel compte est ouvert et permet d'en sortir.
- [ ] AC3 — L'ouverture de l'accès envoie à la personne une notification qui ne peut pas être coupée.
- [ ] AC4 — L'accès et chaque action faite sont enregistrés avec l'administrateur, la date et le motif.
- [ ] AC5 — Les clés d'API de la personne restent masquées.
- [ ] AC6 — Une personne qui n'est pas administrateur ne peut pas ouvrir cet accès.

### Dependencies
s14-notification-settings, s25-personal-api-key, s42-handle-reports

### Agentic notes
- Risque : accès complet à des données personnelles ; la trace ne peut pas être modifiée depuis l'application.
- L'administrateur n'a pas d'accord à demander, et peut agir si le débogage l'exige (D-05).

## Story s44-beta-testers — Ouvrir une fonctionnalité à des bêta-testeurs
Source: docs/prd.md (fonctionnalité 24)

**As a** administrateur **I want** choisir qui essaie une fonctionnalité avant les autres **so that** je la vérifie avant de l'ouvrir à tous.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Passer la discussion avec l'IA à « désactivée » la retire à tout le monde.
- [ ] AC2 — Passée à « ouverte aux bêta-testeurs », seules les personnes choisies pour cette fonctionnalité la voient et l'utilisent.
- [ ] AC3 — Une personne non choisie reçoit un refus, même par l'adresse directe.
- [ ] AC4 — Passée à « ouverte à tous », tout le monde la voit.
- [ ] AC5 — Retirer un bêta-testeur lui ferme aussitôt la fonctionnalité.

### Dependencies
s37-ai-chat, s42-handle-reports

### Agentic notes
- Risque : masquer un bouton ne suffit pas, le refus se vérifie côté serveur.
- La discussion avec l'IA sert de premier cas réel et reste ouverte à tous par défaut. Les forfaits utiliseront ce mécanisme, avec une exception pour un forfait déjà payé, livrée par s46-manage-plan.

## Story s45-personal-plan — Prendre un forfait personnel
Source: docs/prd.md (fonctionnalité 17)

**As a** bêta-testeur **I want** prendre un forfait mensuel **so that** j'utilise l'IA sans clé d'API.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Une personne qui n'est pas bêta-testeur des forfaits n'en voit aucun et ne peut pas en prendre.
- [ ] AC2 — Un paiement fictif accepté active le forfait.
- [ ] AC3 — Un paiement refusé n'active pas le forfait et affiche l'erreur.
- [ ] AC4 — Avec le forfait choisi comme moyen de paiement, l'IA consomme le forfait et non la clé de la personne.
- [ ] AC5 — Forfait épuisé, l'IA s'arrête sans passer à la clé de la personne.
- [ ] AC6 — Forfaits « désactivés », personne n'en voit ; « ouverts à tous », tout le monde en voit.
- [ ] AC7 — Dans une classe, l'élève qui choisit de payer lui-même peut utiliser son forfait.

### Dependencies
s33-key-usage-cap, s44-beta-testers

### Agentic notes
- Risque : retour du service de paiement tardif, doublé ou dans le désordre ; le traiter une seule fois.
- Paiement fictif pendant le test (D-12), forfaits réservés aux bêta-testeurs (D-18). Prix et quantités en configuration, non fixés.
- Ne choisir aucun bêta-testeur des forfaits avant la livraison de s46-manage-plan et de s47-global-ai-cap.
- Forfait et clé présents : la personne choisit lequel sert (proposition).
- À livrer dans le même lot que s46-manage-plan et s47-global-ai-cap. État de départ des forfaits : ouverts aux bêta-testeurs.

## Story s46-manage-plan — Suivre, renouveler et résilier son forfait
Source: docs/prd.md (fonctionnalités 17, 20)

**As a** bêta-testeur **I want** savoir où en est mon forfait et pouvoir l'arrêter **so that** je ne sois jamais surpris.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — La page affiche ce qui est consommé, ce qui reste et la date de renouvellement.
- [ ] AC2 — Approcher de la fin du forfait envoie une seule alerte, par le canal choisi.
- [ ] AC3 — À la date prévue, un paiement accepté renouvelle le forfait et remet la consommation à zéro.
- [ ] AC4 — Un renouvellement refusé arrête le forfait et prévient la personne.
- [ ] AC5 — Résilier garde le forfait jusqu'à la fin du mois payé, puis l'arrête sans nouveau paiement.
- [ ] AC6 — Une personne retirée des bêta-testeurs garde son forfait jusqu'à la fin du mois payé, sans renouvellement.

### Dependencies
s45-personal-plan

### Agentic notes
- Risque : échéance programmée et retours du service de paiement ; une échéance ne se paie qu'une fois.
- Paiement fictif pendant le test (D-12).
- Le forfait déjà payé survit au retrait du bêta-testeur jusqu'à la fin du mois (D-32).

## Story s47-global-ai-cap — Plafonner la dépense d'IA de l'application
Source: docs/prd.md (fonctionnalité 17)

**As a** administrateur **I want** fixer un plafond mensuel global sur l'IA payée par l'application **so that** je tienne mon budget.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — La page affiche la dépense d'IA du mois payée par l'application, tous forfaits réunis.
- [ ] AC2 — Plafond global atteint, une demande payée par un forfait est refusée avec une explication.
- [ ] AC3 — Plafond global atteint, une demande payée par une clé personnelle ou de classe fonctionne toujours.
- [ ] AC4 — Changer le plafond prend effet à la demande suivante.

### Dependencies
s45-personal-plan

### Agentic notes
- Budget de test : 50 € par mois, hébergement compris ; le plafond se règle en dessous.

## Story s48-class-plan — Prendre un forfait pour sa classe
Source: docs/prd.md (fonctionnalités 17, 20)

**As a** professeur bêta-testeur **I want** prendre un forfait pour ma classe **so that** mes élèves utilisent l'IA sans clé.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Un paiement fictif accepté active le forfait, et un document déposé dans la classe ou une discussion avec l'IA sur un cours de classe le consomme.
- [ ] AC2 — Un document déposé ou une discussion hors de la classe ne le consomme pas.
- [ ] AC3 — Forfait de classe épuisé, l'IA s'arrête dans la classe, sans passer à un autre moyen de paiement.
- [ ] AC4 — Le professeur voit la consommation de la classe.
- [ ] AC5 — Le professeur reçoit une seule alerte avant l'épuisement.
- [ ] AC6 — Un paiement refusé n'active pas le forfait et affiche l'erreur.
- [ ] AC7 — Un professeur qui n'est pas bêta-testeur des forfaits n'en voit aucun.
- [ ] AC8 — Résilier, ou être retiré des bêta-testeurs, garde le forfait de classe jusqu'à la fin du mois payé, puis l'arrête sans nouveau paiement.
- [ ] AC9 — À la date prévue, un paiement accepté renouvelle le forfait ; un paiement refusé l'arrête et prévient le professeur.

### Dependencies
s34-class-api-key, s38-class-ai-chat, s46-manage-plan, s47-global-ai-cap

### Agentic notes
- Clé et forfait présents pour la classe : le professeur choisit lequel sert (proposition). Renouvellement et résiliation : comme s46-manage-plan (D-22, D-32).
- Risque : règle de paiement à plusieurs niveaux ; étendre celle de s34-class-api-key, ne pas la dupliquer.
- Neuf critères : si le plan déborde, séparer le renouvellement et la résiliation (AC8, AC9).

## Story s49-create-school — Créer un établissement et son responsable
Source: docs/prd.md (fonctionnalité 12)

**As a** administrateur **I want** créer un établissement et nommer son responsable **so that** il ait son espace séparé.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Créer un établissement avec un nom et un responsable l'ajoute à la liste.
- [ ] AC2 — Le responsable voit l'espace de son établissement.
- [ ] AC3 — Il ne peut ouvrir aucune donnée d'un autre établissement.
- [ ] AC4 — Une personne qui n'est pas administrateur ne peut pas créer d'établissement.
- [ ] AC5 — Remplacer le responsable donne l'accès au nouveau et le retire à l'ancien.
- [ ] AC6 — Nommer un responsable, ou son remplaçant, avec une adresse sans compte affiche une erreur et ne change rien.

### Dependencies
s42-handle-reports

### Agentic notes
- Risque : séparation des données entre établissements, à vérifier sur chaque lecture.
- Aucun vrai établissement avant la vérification du RGPD.

## Story s50-attach-teacher — Rattacher un professeur à un établissement
Source: docs/prd.md (fonctionnalités 12, 20)

**As a** responsable d'établissement **I want** proposer à un professeur de rejoindre l'établissement **so that** je réunisse mes professeurs.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Proposer un rattachement envoie au professeur une notification qui ne peut pas être coupée.
- [ ] AC2 — Accepter ajoute le professeur à l'établissement ; refuser ne l'ajoute pas.
- [ ] AC3 — Accepter ne donne accès à aucune classe ni à aucun élève.
- [ ] AC4 — Une adresse sans compte reçoit une invitation par e-mail, et la proposition attend la personne après la création et la vérification de son compte.
- [ ] AC5 — L'écran du responsable affiche la même confirmation, que l'adresse ait un compte ou non.

### Dependencies
s18-class-email-invite, s49-create-school

### Agentic notes
- Risque : un rôle qui dépend de l'établissement. Rattacher une classe est une autre décision : voir s51-attach-class.
- L'invitation d'une adresse sans compte (AC4, AC5) est une proposition, sur le modèle de s16-share-invite.

## Story s51-attach-class — Rattacher une classe avec l'accord des élèves
Source: docs/prd.md (fonctionnalités 9, 12, 20)

**As a** professeur **I want** rattacher une de mes classes à mon établissement **so that** ses résultats soient partagés avec l'accord des élèves.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Rattacher une classe demande à chaque élève un nouvel accord, par une notification qui ne peut pas être coupée ; elle annonce, avant la réponse, tout ce que l'établissement pourra voir selon le tableau du PRD : son nom et son adresse e-mail, les résultats de la classe, le détail d'un élève avec l'accord du professeur, et les notes d'examens si le professeur ouvre l'accès par API.
- [ ] AC2 — Le responsable voit le nom et l'adresse e-mail des élèves qui ont accepté, sans aucun résultat.
- [ ] AC3 — Un élève qui refuse ou ne répond pas reste dans la classe, et l'établissement ne voit ni son nom ni son adresse.
- [ ] AC4 — Un élève invité après le rattachement voit l'établissement et la même annonce dans l'invitation, et donne deux réponses : il peut accepter la classe et refuser l'établissement.
- [ ] AC5 — Avant de rattacher, le professeur est averti que c'est définitif ; ensuite, aucune action ne permet de détacher la classe.
- [ ] AC6 — Un élève qui quitte la classe disparaît de l'espace de l'établissement ; l'accès par API suit la règle de s54-grades-api.

### Dependencies
s19-class-code, s50-attach-teacher, s24-leave-class

### Agentic notes
- Risque : consentement rétroactif ; l'accord donné au professeur ne vaut pas pour l'établissement.
- Une classe rattachée ne se détache pas (D-31). Le partage s'arrête quand l'élève quitte la classe ou quand la classe ferme.
- Refuser l'établissement a le même effet avant ou après l'entrée dans la classe (D-37).

## Story s52-school-class-results — Voir les résultats par classe
Source: docs/prd.md (fonctionnalité 13)

**As a** responsable d'établissement **I want** voir les résultats de chaque classe **so that** je suive leur niveau.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Chaque classe rattachée affiche sa moyenne aux examens et son taux de participation.
- [ ] AC2 — Aucun résultat individuel n'est affiché.
- [ ] AC3 — Un élève sans accord n'entre pas dans le calcul.
- [ ] AC4 — Sous un nombre minimal d'élèves, la moyenne est masquée.
- [ ] AC5 — Une classe d'un autre établissement ne peut pas être ouverte.

### Dependencies
s12-take-exam, s51-attach-class

### Agentic notes
- Risque : la moyenne d'une très petite classe révèle une note. Minimum configurable, 5 par défaut (proposition).

## Story s53-student-detail — Demander à voir le détail d'un élève
Source: docs/prd.md (fonctionnalités 13, 20)

**As a** responsable d'établissement **I want** demander au professeur le détail d'un élève **so that** je prépare son bulletin.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Choisir un élève de la liste et donner un motif envoie au professeur une demande qui ne peut pas être coupée ; sans réponse, l'accès reste fermé.
- [ ] AC2 — Le professeur accepte avec une date de fin, ou refuse ; le demandeur reçoit la réponse.
- [ ] AC3 — Accès accepté, le responsable voit le détail de cet élève seulement, pour les cours de la classe.
- [ ] AC4 — Chaque consultation est enregistrée et envoie à l'élève une notification qui ne peut pas être coupée.
- [ ] AC5 — Date dépassée ou accord retiré, l'accès est refusé.
- [ ] AC6 — Un élève sans accord pour l'établissement ne peut pas faire l'objet d'une demande.

### Dependencies
s22-student-progress, s52-school-class-results

### Agentic notes
- Risque : donnée personnelle, peut-être d'un mineur. L'accord porte sur un élève et une durée (proposition).

## Story s54-grades-api — Récupérer les notes d'une classe par API
Source: docs/prd.md (fonctionnalités 20, 22)

**As a** responsable d'établissement **I want** récupérer les notes d'examens automatiquement **so that** je prépare mes bulletins sans recopier.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Le responsable crée un accès technique, affiché une seule fois, et peut le révoquer.
- [ ] AC2 — Sans l'accord du professeur pour la classe, après la date de fin de l'accès, ou une fois l'accord retiré ou l'accès révoqué, l'API refuse la demande.
- [ ] AC3 — Le professeur donne son accord pour une classe, avec la période des examens concernés et la date de fin de l'accès : l'API renvoie les notes des examens passés pendant cette période, et rien d'autre.
- [ ] AC4 — Un élève sans accord pour l'établissement est absent de la réponse.
- [ ] AC5 — Les élèves sont prévenus à l'ouverture de l'accès, par une notification qui ne peut pas être coupée, et non à chaque récupération ; un élève qui accepte le rattachement ensuite l'apprend dans la demande d'accord.
- [ ] AC6 — Avant de confirmer son départ, un élève qui a accepté l'établissement est averti que l'API donnera encore ses notes d'avant le départ, avec la date de fin de l'accès.
- [ ] AC7 — Une tentative d'écriture par l'API est refusée.
- [ ] AC8 — Après le départ d'un élève qui avait accepté l'établissement, l'API renvoie encore ses notes d'avant le départ jusqu'à la fin de l'accès, et aucune note plus récente ; un élève parti avant l'ouverture de l'accès est absent de la réponse.

### Dependencies
s52-school-class-results

### Agentic notes
- Risque : sortie de données personnelles hors de l'application ; chaque récupération est enregistrée.
- Deux dates distinctes : la période des examens concernés et la fin de l'accès (D-35). Tous les passages sont renvoyés avec leur date (proposition).
- Deux acteurs et huit critères : si le plan déborde, séparer le départ d'un élève (AC6, AC8).
- La confirmation de départ de s24-leave-class est complétée ici (AC6, D-36).
- Un élève parti avant l'ouverture n'a pas pu être averti : ses notes ne sortent pas (D-42).

## Story s55-grades-access-history — Consulter l'historique des accès à ses notes
Source: docs/prd.md (fonctionnalité 22)

**As a** élève **I want** voir qui a consulté mes notes et quand **so that** je garde un regard sur mes données.

### Complexity
2

### Acceptance criteria
- [ ] AC1 — Chaque récupération par API qui contient mes notes apparaît avec sa date et l'établissement.
- [ ] AC2 — Chaque consultation de mon détail dans l'application apparaît avec sa date et son auteur.
- [ ] AC3 — Un élève ne voit que l'historique de ses propres données.
- [ ] AC4 — Sans accès, la page indique qu'il n'y en a eu aucun.

### Dependencies
s53-student-detail, s54-grades-api

### Agentic notes
- L'enregistrement commence avec s53-student-detail et s54-grades-api ; ici, on l'affiche.

## Story s56-school-api-key — Payer l'IA avec la clé de l'établissement
Source: docs/prd.md (fonctionnalité 16)

**As a** responsable d'établissement **I want** déposer des clés et choisir celle utilisée par défaut dans mes classes **so that** mes professeurs n'aient pas à payer.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Une clé valide est vérifiée auprès du service, puis enregistrée ; une clé refusée affiche une erreur et n'est pas enregistrée.
- [ ] AC2 — Dans une classe rattachée sans moyen de paiement propre, l'IA consomme la clé de l'établissement.
- [ ] AC3 — Si une clé ou un forfait est affecté à la classe, ce moyen remplace la clé de l'établissement.
- [ ] AC4 — Si le moyen de la classe est épuisé, l'IA s'arrête sans passer à la clé de l'établissement.
- [ ] AC5 — Une classe non rattachée ne consomme jamais cette clé.
- [ ] AC6 — Après l'enregistrement, le responsable ne voit qu'une partie de la clé ; les professeurs et les élèves n'en voient rien.
- [ ] AC7 — Supprimer la clé par défaut arrête l'IA dans les classes qui l'utilisaient, avec une explication.
- [ ] AC8 — Le responsable peut enregistrer plusieurs clés, chacune avec un nom, et une seule est la clé par défaut.

### Dependencies
s48-class-plan, s51-attach-class

### Agentic notes
- Risque : « sinon, l'établissement » veut dire « la classe n'a aucun moyen affecté », jamais « son moyen est épuisé ».
- Une clé personnelle du professeur, non affectée à la classe, ne compte pas comme un moyen de la classe.
- Plusieurs clés par établissement (D-38). Le plafond arrive avec s57-school-key-cap : livrer les deux dans le même lot.

## Story s57-school-key-cap — Suivre et plafonner la clé de l'établissement
Source: docs/prd.md (fonctionnalités 17, 20)

**As a** responsable d'établissement **I want** suivre la dépense de notre clé et la plafonner **so that** l'établissement tienne son budget.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Le responsable fixe le plafond mensuel de chaque clé, et voit la consommation du mois, au total et par classe.
- [ ] AC2 — Approcher du plafond mensuel envoie une seule alerte au responsable, par le canal choisi.
- [ ] AC3 — Plafond atteint, l'IA s'arrête dans les classes qui utilisent cette clé, avec une explication.
- [ ] AC4 — Une classe qui a son propre moyen de paiement continue de fonctionner.
- [ ] AC5 — Un professeur ne voit pas la dépense des autres classes.

### Dependencies
s33-key-usage-cap, s56-school-api-key

### Agentic notes
- Étendre le plafond de s33-key-usage-cap, ne pas le dupliquer.

## Story s58-school-class-key — Fournir une clé à une classe qui la demande
Source: docs/prd.md (fonctionnalités 16, 20)

**As a** responsable d'établissement **I want** fournir une clé propre à une classe quand son professeur la demande **so that** je suive ce que cette classe consomme.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Un professeur demande une clé propre à sa classe rattachée, et le responsable reçoit la demande par une notification qui ne peut pas être coupée.
- [ ] AC2 — Accepter affecte à la classe une clé de l'établissement, avec un plafond propre à la classe fixé par le responsable, et le professeur reçoit la réponse.
- [ ] AC3 — Refuser ne change rien au moyen de paiement de la classe, et le professeur reçoit la réponse.
- [ ] AC4 — Le professeur ne voit jamais la clé fournie, même en partie.
- [ ] AC5 — Pour une classe non rattachée, la demande est refusée.
- [ ] AC6 — Le responsable reçoit l'alerte avant le plafond ; le professeur voit la dépense de sa classe et ne peut pas changer le plafond.
- [ ] AC7 — Supprimer une clé fournie à une classe demande une confirmation qui nomme la classe, puis y arrête l'IA avec une explication, jusqu'au choix d'un autre moyen.

### Dependencies
s35-class-key-cap, s57-school-key-cap

### Agentic notes
- La clé fournie devient le moyen affecté à la classe : étendre la règle de s34-class-api-key, ne pas la dupliquer.
- Le calcul du plafond et du suivi est celui de s35-class-key-cap ; seuls changent celui qui le fixe et celui qui est alerté (D-43).
- La clé est choisie parmi celles déjà déposées par l'établissement dans s56-school-api-key (D-38).
- Imposer une clé sans demande est un autre parcours : voir s63-impose-class-key.

## Story s63-impose-class-key — Imposer une clé à une classe
Source: docs/prd.md (fonctionnalités 16, 20)

**As a** responsable d'établissement **I want** remplacer le moyen de paiement d'une classe par une clé de l'établissement **so that** je maîtrise ce que chaque classe consomme.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Imposer une clé à une classe rattachée la fait payer à la place du moyen choisi par le professeur, qui est prévenu.
- [ ] AC2 — Tant qu'une clé est imposée, le professeur ne peut pas la changer.
- [ ] AC3 — Plafond de la clé imposée atteint, l'IA s'arrête sans revenir au moyen du professeur.
- [ ] AC4 — Retirer la clé imposée rétablit le moyen de paiement précédent.
- [ ] AC5 — Le responsable ne voit jamais la clé du professeur, et le professeur ne voit jamais celle de l'établissement.
- [ ] AC6 — Une classe non rattachée ne peut pas recevoir de clé imposée.
- [ ] AC7 — Le responsable fixe le plafond de la classe et reçoit l'alerte ; le professeur voit la dépense de sa classe et ne peut pas changer le plafond.
- [ ] AC8 — Supprimer une clé imposée demande une confirmation qui nomme les classes, puis y arrête l'IA avec une explication, jusqu'au choix d'un autre moyen.

### Dependencies
s58-school-class-key

### Agentic notes
- Risque : quatre moyens possibles pour une même classe. Ordre : clé imposée, puis moyen affecté à la classe, puis moyen par défaut de l'établissement, sinon l'IA est fermée.
- Le professeur ne peut pas changer une clé imposée : proposition.
- La clé imposée est choisie parmi celles déjà déposées par l'établissement dans s56-school-api-key (D-28, D-38). Le plafond et l'alerte suivent s58-school-class-key (D-43).

## Story s59-school-plan — Prendre un forfait pour l'établissement
Source: docs/prd.md (fonctionnalités 17, 20)

**As a** responsable d'établissement bêta-testeur **I want** prendre un forfait pour mes professeurs et leurs élèves **so that** je gère un seul paiement.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Un paiement fictif accepté active le forfait, et une classe rattachée sans moyen propre le consomme.
- [ ] AC2 — Un forfait ou une clé de classe reste prioritaire sur celui de l'établissement.
- [ ] AC3 — Forfait de l'établissement épuisé, l'IA s'arrête dans les classes qui l'utilisent.
- [ ] AC4 — Le responsable voit la consommation par classe.
- [ ] AC5 — Le responsable reçoit une seule alerte avant l'épuisement.
- [ ] AC6 — Un paiement refusé n'active pas le forfait et affiche l'erreur.
- [ ] AC7 — Un responsable qui n'est pas bêta-testeur des forfaits n'en voit aucun.
- [ ] AC8 — À la date prévue, un paiement accepté renouvelle le forfait ; un paiement refusé l'arrête et prévient le responsable.
- [ ] AC9 — Résilier, être retiré des bêta-testeurs ou être remplacé par un responsable qui n'en est pas un, garde le forfait jusqu'à la fin du mois payé, puis l'arrête sans nouveau paiement.

### Dependencies
s46-manage-plan, s48-class-plan, s63-impose-class-key

### Agentic notes
- Risque : même règle de paiement que s48-class-plan et s56-school-api-key, à étendre sans la dupliquer.
- Clé et forfait présents pour l'établissement : le responsable choisit lequel sert par défaut (proposition). Renouvellement et résiliation : comme s46-manage-plan (D-39).
- Neuf critères : si le plan déborde, séparer le renouvellement et la résiliation (AC8, AC9).

## Story s60-close-class — Fermer une classe
Source: docs/prd.md (fonctionnalités 9, 20)

**As a** professeur **I want** fermer une classe terminée **so that** elle ne reçoive plus d'élèves et ne partage plus rien.

### Complexity
3

### Acceptance criteria
- [ ] AC1 — Fermer demande une confirmation qui annonce que les élèves perdent l'accès aux cours de la classe, que plus personne ne peut la rejoindre et que son forfait est résilié.
- [ ] AC2 — Chaque élève est prévenu et n'accède plus aux cours de la classe.
- [ ] AC3 — Chaque élève retrouve ses propres résultats.
- [ ] AC4 — Une invitation, un code ou un lien de la classe est refusé.
- [ ] AC5 — La classe disparaît aussitôt de l'espace de l'établissement ; son API renvoie encore les notes jusqu'à la date de fin de l'accès, sauf si le professeur retire son accord.
- [ ] AC6 — Un élève ne peut pas fermer la classe.
- [ ] AC7 — Le forfait de la classe est résilié : aucun nouveau paiement n'a lieu.

### Dependencies
s24-leave-class, s54-grades-api, s48-class-plan

### Agentic notes
- Le moyen de paiement affecté à la classe n'est plus utilisé après la fermeture.
- Le professeur garde les résultats de la classe fermée en lecture (proposition).
- Les discussions de la classe sont fermées et restent lisibles par leurs participants (proposition).

## Story s61-delete-account — Supprimer son compte
Source: docs/prd.md (fonctionnalité 23)

**As a** personne inscrite **I want** supprimer mon compte **so that** je reprenne le contrôle de mes données.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — La suppression demande de confirmer son identité, après avoir annoncé que les contenus et les résultats sont effacés, que les partages se ferment et que c'est définitif.
- [ ] AC2 — Compte supprimé, la connexion est refusée et ses contenus, ses clés et ses résultats sont supprimés.
- [ ] AC3 — Ses partages se ferment, et les destinataires n'y ont plus accès.
- [ ] AC4 — L'élève disparaît de ses classes et de ce que voient le professeur et l'établissement, y compris par l'API, aussitôt.
- [ ] AC5 — Un professeur qui a une classe ouverte, ou une classe fermée dont l'accès par API court encore, reçoit un refus qui nomme ces classes.
- [ ] AC6 — Un responsable d'établissement reçoit un refus qui lui dit de demander d'abord son remplacement à l'administrateur.
- [ ] AC7 — Un forfait en cours est résilié.
- [ ] AC8 — Un élève garde la note et la date de ses examens, même si le cours est supprimé avec le compte de son auteur.

### Dependencies
s17-share-edit, s39-anonymous-question, s24-leave-class, s55-grades-access-history, s46-manage-plan, s23-course-feedback, s36-approve-generated, s40-close-class-chat, s43-admin-view-as, s60-close-class, s04-google-sign-in

### Agentic notes
- Risque : suppression définitive qui touche tous les rôles et le paiement ; aucun reste visible par une autre personne.
- Placée en dernier car elle touche toutes les données. Si l'application ouvre avant, prévoir une suppression à la main.
- Dans une discussion de classe, le nom de l'auteur supprimé est retiré.
- Durées de conservation légales non vérifiées.
- Un compte Google sans mot de passe confirme son identité en repassant par Google.
- Le refus opposé au professeur (AC5) est provisoire : s64-delete-teacher-account le remplace par la fermeture de ses classes.
- Le refus opposé au responsable (AC6) et la note gardée par l'élève (AC8) sont des propositions.
- Les signalements et les traces d'accès sont gardés sans le nom de la personne (proposition, à vérifier avec le RGPD).
- Supprimer son compte retire aussi l'élève de l'API aussitôt, contrairement à un simple départ de la classe (D-40).

## Story s64-delete-teacher-account — Supprimer un compte qui a des classes
Source: docs/prd.md (fonctionnalités 20, 23)

**As a** professeur **I want** supprimer mon compte même si j'ai des classes **so that** je reprenne le contrôle de mes données sans laisser de classe à l'abandon.

### Complexity
4

### Acceptance criteria
- [ ] AC1 — Avant la confirmation, un avertissement nomme chaque classe ouverte et annonce sa fermeture.
- [ ] AC2 — Annuler ne ferme aucune classe et ne supprime rien.
- [ ] AC3 — Confirmer ferme les classes, avec les mêmes effets que s60-close-class, puis supprime le compte.
- [ ] AC4 — Chaque élève des classes fermées est prévenu de la fermeture.
- [ ] AC5 — L'API renvoie encore les notes des classes du professeur, déjà fermées ou non, jusqu'à la date de fin de l'accès.

### Dependencies
s60-close-class, s61-delete-account

### Agentic notes
- Remplace le refus provisoire de s61-delete-account (AC5).
- Risque : suppression définitive qui touche plusieurs classes et leurs élèves. La fermeture et la suppression aboutissent ensemble ou pas du tout : aucune classe ouverte sans professeur.
- L'accord donné pour l'API survit au compte du professeur (D-24, D-30), et s'arrête à la date de fin de l'accès.
