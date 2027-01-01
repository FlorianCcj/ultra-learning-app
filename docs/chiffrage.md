# Chiffrage · Ultra Learning App

> Une ligne par story, recalculable depuis [stories.md](stories.md). En jours-homme.

## Grille

Valeurs de référence de la formation, reprises telles quelles. **Elles ne sont pas encore calibrées** : aucune story du projet n'a été livrée.

| Complexité | Jours-homme sans IA | Jours-homme avec IA | Pourquoi |
|---|---|---|---|
| 1 | 0,5 | 0,25 | Un CRUD simple : une demi-journée, tests compris. Aucune story du projet |
| 2 | 1 | 0,5 | Un formulaire, un enregistrement, une liste : une journée. L'agent écrit vite, la relecture reste |
| 3 | 2 | 0,75 | Des règles et des états : le double, surtout pour les cas limites. Bien décrits par les critères, l'agent les traite vite |
| 4 | 4 | 1,5 | Une intégration, un paiement ou des droits : comptes externes, erreurs, sécurité. L'humain relit et teste davantage |
| 5 | Interdite : à découper avant de chiffrer (règle de Zero to Prod) | — | — |

« Avec IA » compte le temps humain avec les agents : plans à valider, relectures, tests à la main et mise en production.

Forfaits : aucun. Une seule ligne hors grille, la fondation.

Écart toléré au recalcul : 5 % · La grille fixe chaque valeur : un écart plus grand signale une note mal lue ou une story oubliée.

### La fondation, hors grille

| Partie | Sans IA | Avec IA | Raison |
|---|---|---|---|
| Architecture et décisions | 2 | 1 | Choix de la stack, de l'e-mail, de l'IA et du paiement ; droits et séparation des données |
| Socle, CI et déploiement | 3 | 1 | Projet de départ, environnements, mise en production et retour arrière |
| Design system | 5 | 2 | Composants pour ordinateur et téléphone, trois à quatre directions à comparer |
| **Total** | **10** | **4** | Estimation, sans mesure |

## Stories

| Story | Complexité | Jours-homme sans IA | Jours-homme avec IA |
|---|---|---|---|
| Fondation | hors grille | 10 | 4 |
| s01-sign-up | 4 | 4 | 1,5 |
| s02-sign-in | 3 | 2 | 0,75 |
| s03-reset-password | 4 | 4 | 1,5 |
| s04-google-sign-in | 4 | 4 | 1,5 |
| s05-create-flashcards | 2 | 1 | 0,5 |
| s06-review-flashcards | 3 | 2 | 0,75 |
| s07-write-course | 2 | 1 | 0,5 |
| s08-link-flashcards | 2 | 1 | 0,5 |
| s09-write-quiz | 2 | 1 | 0,5 |
| s10-take-quiz | 3 | 2 | 0,75 |
| s11-write-exam | 2 | 1 | 0,5 |
| s12-take-exam | 3 | 2 | 0,75 |
| s13-review-reminder | 4 | 4 | 1,5 |
| s14-notification-settings | 3 | 2 | 0,75 |
| s15-share-read | 4 | 4 | 1,5 |
| s16-share-invite | 3 | 2 | 0,75 |
| s17-share-edit | 4 | 4 | 1,5 |
| s18-class-email-invite | 4 | 4 | 1,5 |
| s19-class-code | 3 | 2 | 0,75 |
| s20-class-course | 4 | 4 | 1,5 |
| s21-class-contributions | 4 | 4 | 1,5 |
| s22-student-progress | 4 | 4 | 1,5 |
| s23-course-feedback | 2 | 1 | 0,5 |
| s24-leave-class | 3 | 2 | 0,75 |
| s25-personal-api-key | 4 | 4 | 1,5 |
| s26-course-from-markdown | 4 | 4 | 1,5 |
| s27-generation-alert | 3 | 2 | 0,75 |
| s28-review-generated | 3 | 2 | 0,75 |
| s29-course-from-pdf-word | 3 | 2 | 0,75 |
| s30-generate-flashcards | 4 | 4 | 1,5 |
| s31-generate-tests | 4 | 4 | 1,5 |
| s32-web-sources | 4 | 4 | 1,5 |
| s33-key-usage-cap | 3 | 2 | 0,75 |
| s62-class-document | 3 | 2 | 0,75 |
| s34-class-api-key | 4 | 4 | 1,5 |
| s35-class-key-cap | 3 | 2 | 0,75 |
| s36-approve-generated | 3 | 2 | 0,75 |
| s37-ai-chat | 4 | 4 | 1,5 |
| s38-class-ai-chat | 4 | 4 | 1,5 |
| s39-anonymous-question | 4 | 4 | 1,5 |
| s40-close-class-chat | 2 | 1 | 0,5 |
| s41-report-problem | 3 | 2 | 0,75 |
| s42-handle-reports | 4 | 4 | 1,5 |
| s43-admin-view-as | 4 | 4 | 1,5 |
| s44-beta-testers | 4 | 4 | 1,5 |
| s45-personal-plan | 4 | 4 | 1,5 |
| s46-manage-plan | 4 | 4 | 1,5 |
| s47-global-ai-cap | 3 | 2 | 0,75 |
| s48-class-plan | 4 | 4 | 1,5 |
| s49-create-school | 4 | 4 | 1,5 |
| s50-attach-teacher | 4 | 4 | 1,5 |
| s51-attach-class | 4 | 4 | 1,5 |
| s52-school-class-results | 4 | 4 | 1,5 |
| s53-student-detail | 4 | 4 | 1,5 |
| s54-grades-api | 4 | 4 | 1,5 |
| s55-grades-access-history | 2 | 1 | 0,5 |
| s56-school-api-key | 4 | 4 | 1,5 |
| s57-school-key-cap | 3 | 2 | 0,75 |
| s58-school-class-key | 3 | 2 | 0,75 |
| s63-impose-class-key | 4 | 4 | 1,5 |
| s59-school-plan | 4 | 4 | 1,5 |
| s60-close-class | 3 | 2 | 0,75 |
| s61-delete-account | 4 | 4 | 1,5 |
| s64-delete-teacher-account | 4 | 4 | 1,5 |
| **Total** | 64 stories | **202** | **77** |

### Contrôle

| Complexité | Stories | Sans IA | Avec IA |
|---|---|---|---|
| 2 | 8 | 8 | 4 |
| 3 | 20 | 40 | 15 |
| 4 | 36 | 144 | 54 |
| Fondation | — | 10 | 4 |
| **Total** | 64 | **202** | **77** |

Prix client (théorique) : **70 000 €**, un forfait entre les deux totaux × 500 € par jour (38 500 € avec IA, 101 000 € sans IA), arrondi au millier · Le milieu : le client paie 31 000 € de moins que sans IA, et il reste 31 500 € de marge si des stories dépassent. 500 € par jour est le tarif de la formation.

**Ce prix est théorique** : c'est un projet personnel, il ne sera pas vendu.

Recalcul par script depuis [stories.md](stories.md), le 1er janvier 2027 (jours-homme sans IA) : 202 · écart : 0 %

## À surveiller

La grille donne 4 jours à chaque story notée 4, même aux plus larges. Celles-ci risquent de dépasser : s43 (voir l'application comme la personne), s54 (notes par API) et s61 (supprimer son compte). Leur note reste juste, car aucune n'atteint les signaux d'un 5. Elles seront revues à la recherche.
