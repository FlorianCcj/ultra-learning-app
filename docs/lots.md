# Lots · Ultra Learning App

> Ce qu'on livre, et dans quel ordre. Sources : [prd.md](prd.md) version 1.10, [stories.md](stories.md), [chiffrage.md](chiffrage.md). En jours-homme.

**Prérequis** : la fondation (architecture, setup, CI, design system), posée au jalon 04. Elle ne fait partie d'aucun lot.

## Lot initial : apprendre à sa façon et se tester

| Story | Ce qu'elle apporte | Complexité | Sans IA | Avec IA |
|---|---|---|---|---|
| s01-sign-up | Créer un compte et vérifier son e-mail | 4 | 4 | 1,5 |
| s02-sign-in | Se connecter et se déconnecter | 3 | 2 | 0,75 |
| s03-reset-password | Réinitialiser un mot de passe oublié | 4 | 4 | 1,5 |
| s05-create-flashcards | Créer un deck et ses flashcards | 2 | 1 | 0,5 |
| s06-review-flashcards | Réviser ses flashcards en répétition espacée | 3 | 2 | 0,75 |
| s07-write-course | Écrire un cours en leçons | 2 | 1 | 0,5 |
| s08-link-flashcards | Associer des flashcards à une leçon | 2 | 1 | 0,5 |
| s09-write-quiz | Écrire un quiz pour un cours | 2 | 1 | 0,5 |
| s10-take-quiz | S'entraîner avec un quiz | 3 | 2 | 0,75 |
| s11-write-exam | Écrire un examen pour un cours | 2 | 1 | 0,5 |
| s12-take-exam | Passer un examen noté sur 20 | 3 | 2 | 0,75 |
| s13-review-reminder | Recevoir un rappel de révision | 4 | 4 | 1,5 |
| s14-notification-settings | Régler ses notifications | 3 | 2 | 0,75 |
| s15-share-read | Partager un deck ou un cours en lecture | 4 | 4 | 1,5 |
| s16-share-invite | Partager avec une personne sans compte | 3 | 2 | 0,75 |
| **Total** | 15 stories | | **33** | **13** |

### Pourquoi

Pourquoi ce lot en particulier ? Parce qu'on peut l'utiliser tel quel, sans avoir besoin des fonctionnalités supplémentaires. Il répond aux besoins primaires : permettre d'apprendre, permettre de réviser. Il est utile pour les premiers testeurs.

Il couvre quasiment toutes les fonctionnalités minimum pour pouvoir travailler. Il permet de ne pas avoir de gros coûts, donc pas de dépenses d'IA au tout début.

C'est le socle qui va permettre ensuite de faire évoluer l'application. C'est le MVP : les premières fonctionnalités nécessaires.

### Sortie

Une fois en production, l'administrateur, c'est-à-dire moi, crée une leçon. Vu mes testeurs, ce sera une leçon sur le droit, a priori sur l'AI Act.

Mes testeurs s'inscrivent et me préviennent qu'ils sont inscrits. Je leur partage le cours. Ensuite, à eux de travailler mon cours.

### Contrôles avant de le dire fini

- [ ] Les stories du lot sont en production, avec leurs critères validés et le test de production au vert.
- [ ] Aucun compte ne peut ouvrir un contenu qui ne lui est pas partagé.
- [ ] Une suppression de compte à la main est écrite et essayée, car s61-delete-account arrive au dernier lot.

## Lots supplémentaires (optionnels)

| Lot | Ce qu'on peut faire de plus | Stories | Nombre | Sans IA | Avec IA |
|---|---|---|---|---|---|
| 2 · Classes | Se connecter avec Google, partager en modification, créer et suivre une classe | s04, s17 à s24 | 9 | 29 | 11 |
| 3 · L'IA prépare le cours | Transformer un document en cours, avec une clé et des plafonds | s25 à s35, s62 | 12 | 36 | 13,5 |
| 4 · Discuter et administrer | Discuter avec l'IA, signaler un problème, choisir des bêta-testeurs | s36 à s44 | 9 | 29 | 11 |
| 5 · Forfaits | Utiliser l'IA sans clé, seul ou en classe | s45 à s48 | 4 | 14 | 5,25 |
| 6 · Établissements | Regrouper professeurs et classes, récupérer les notes, supprimer son compte | s49 à s61, s63, s64 | 15 | 51 | 19,25 |

Tous les lots : 64 stories, 192 jours-homme sans IA et 73 avec. La fondation ajoute 10 et 4 jours.

### Ce qui fixe l'ordre

- Chaque lot ne dépend que des précédents.
- s15 et s16 se livrent ensemble : sinon, une personne sans compte ne reçoit rien.
- s34 et s35 se livrent ensemble : une clé affectée à une classe a tout de suite son plafond.
- s62 passe avant s34 : on dépose dans une classe avant de lui affecter une clé.
- s45, s46 et s47 se livrent ensemble : aucun forfait n'est ouvert sans suivi ni plafond global.
- s56 et s57 se livrent ensemble : une clé d'établissement a tout de suite son plafond.
- s63 passe après s58, et s64 après s61.
- Aucun vrai établissement avant la vérification du RGPD : le lot 6 en dépend.

L'ordre des lots supplémentaires sera revu après chaque livraison, selon les besoins des utilisateurs.
