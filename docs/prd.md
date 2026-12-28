# PRD — Ultra Learning App

> Le quoi et le pourquoi, jamais le comment. Source : [brief.md](brief.md).

« Tu apportes ton document, l'application en fait un cours que tu apprends à ta façon, et tu vérifies que tu le sais vraiment. »

## Idea validation

### Problem

L'enseignement suit la méthode du professeur et ne convient pas à tout le monde, alors que chacun apprend différemment. Aujourd'hui, les premiers utilisateurs, des juristes, cherchent dans les textes de loi et apprennent par la pratique, sans méthode. Ils connaissent mal les textes et prennent du retard sur leurs confrères. Ceux qui font leurs cartes à la main y passent du temps et oublient des notions sans le savoir. Le temps perdu n'est pas mesuré.

### Target users

1. **L'adulte qui apprend seul**, en premier : l'auteur du projet et des amis juristes, qui apprennent des textes légaux et préparent des tests.
2. **Le professeur et sa classe** : il met un cours à disposition, suit ses élèves et améliore son cours selon leurs retours.
3. **L'établissement** : il regroupe plusieurs professeurs et plusieurs classes.

Un quatrième rôle fait fonctionner le produit : **l'administrateur de l'application**, qui traite les problèmes signalés.

### Hypothesis to verify

On peut apprendre de multiples manières, et l'application aide chacun, quelle que soit sa façon préférée d'apprendre.

**Pas vérifiée avant de construire.** Le signal :

- 5 personnes, dont les amis juristes, apprennent chacune un texte avec l'application, à leur façon : cours, flashcards ou quiz.
- Elles passent le même test avant, puis un mois après ce premier test.
- Chacune déclare la façon d'apprendre qu'elle a le plus utilisée. L'auteur ne compte pas parmi les 5 : son avis serait biaisé.
- C'est réussi si au moins 4 sur 5 ont une meilleure note, avec au moins 2 façons d'apprendre différentes parmi celles qui progressent.

Un groupe aussi petit donne un indice, pas une preuve.

**Déroulé prévu** : l'auteur crée une classe avec sa propre clé d'API, y autorise le dépôt de documents et invite les testeurs. Les forfaits sont ouverts aux bêta-testeurs choisis par l'administrateur, avec un paiement fictif.

## Starting point

- Situation: replacement of an existing product (réécriture de `learning-app`, code repris de zéro)
- Product type: web application, utilisable sur ordinateur et téléphone

## Reference

`learning-app` : créer, réviser et partager des decks de flashcards. On ne reprend que ce que dit le brief. Tout le reste est hors périmètre et sera réévalué selon les besoins des utilisateurs.

## Perimeter

### In scope (core loop)

Boucle principale : un contenu (écrit ou généré depuis un document) → apprendre à sa façon → s'entraîner → valider par un examen.

| # | Feature | Complexity (1-5) | Why this score |
|---|---|---|---|
| 1 | Créer un compte (inscription ouverte à tous), vérifier son e-mail, se connecter, réinitialiser un mot de passe oublié | 4 | envoi d'e-mails par un service externe |
| 2 | Se connecter avec Google, en alternative à l'e-mail et au mot de passe | 4 | service externe |
| 3 | Créer des decks et des flashcards | 2 | formulaire et liste |
| 4 | Réviser ses flashcards en répétition espacée | 3 | l'application calcule quand chaque carte revient |
| 5 | Écrire un cours en leçons et y associer des flashcards | 2 | formulaire et liste |
| 6 | Questionnaires et quiz, pour s'entraîner, avec correction immédiate | 3 | types de questions, correction |
| 7 | Examens, pour valider ses acquis, avec une note à la fin | 3 | déroulé, note, résultat |
| 8 | Partager un deck ou un cours, en lecture ou en modification | 4 | droits |
| 9 | Classes : inviter des élèves par e-mail, code ou lien, qui acceptent ou refusent ; donner un cours, autoriser ou non leurs ajouts | 4 | rôles, consentement |
| 10 | Retours des élèves sur un cours | 2 | formulaire et liste |
| 11 | Progression de chaque élève, vue par le professeur | 3 | calculs par élève |
| 12 | Établissement : ses professeurs et ses classes, données séparées | 4 | multi-tenant, rôles |
| 13 | Résultats par classe pour l'établissement ; détail d'un élève sur accord du professeur | 4 | droits, demande et accord |
| 14 | Un PDF, un Word ou un Markdown devient un cours en leçons, avec ses flashcards, ses quiz et ses examens | 5 | IA, recherche Internet, arrière-plan ; gardé car c'est le cœur de la valeur |
| 15 | Relire le contenu généré avant de le publier | 3 | plusieurs états |
| 16 | Clés d'API par personne, classe et établissement | 4 | intégration, règle de qui paie |
| 17 | Suivi de la consommation et forfaits par personne, classe et établissement, avec alerte et arrêt ; plafond mensuel par clé d'API, et plafond global sur les dépenses d'IA de l'application. Les forfaits s'activent ou se désactivent par configuration | 4 | paiement |
| 18 | Discuter avec l'IA pour clarifier ou reformuler | 4 | intégration |
| 19 | Signaler un problème de l'application, avec description et jusqu'à 3 images ; l'administrateur suit chaque signalement | 4 | rôle administrateur, plusieurs états |
| 20 | Notifications dans l'application et par e-mail, réglables par type, sauf celles qu'on ne peut pas couper | 4 | envois programmés, e-mail externe |
| 21 | L'administrateur ouvre l'application comme la personne la voit, depuis un signalement ou avec un motif écrit | 4 | droits, données personnelles |
| 22 | L'établissement récupère les notes d'examens par API, en lecture seule | 4 | intégration, droits, données personnelles |
| 23 | Supprimer son compte | 3 | effets sur les classes, les partages et les données |
| 24 | Bêta-testeurs : l'administrateur choisit les personnes qui essaient une fonctionnalité avant les autres | 4 | droits par personne et par fonctionnalité |

Scale: 1 trivial CRUD · 2 form + persistence + list · 3 business logic / several states · 4 integrations, payments, roles · 5 real-time, migrations, external systems. A 5 is an out-of-scope candidate — keep it only if it IS the core value.

#### Règles : rôles

- Toute personne inscrite peut apprendre, créer et partager.
- Créer une classe fait de cette personne le professeur de la classe.
- L'administrateur de l'application crée un établissement et nomme son responsable.
- L'établissement propose à un professeur de le rattacher ; le professeur accepte ou refuse.
- Une même personne peut cumuler plusieurs rôles.

#### Règles : quiz et examens

- Les questions sont à correction automatique seulement.
- Un quiz corrige chaque réponse immédiatement.
- Un examen est noté sur 20. Le corrigé est visible à la fin. Plusieurs passages sont possibles, et tous sont conservés.

#### Règles : contenu généré

- Le document reste la base. Ce qui vient d'Internet cite sa source.
- Une personne relit le contenu avant de le publier.

#### Règles : rejoindre une classe

- Le professeur invite par e-mail, ou partage un **code** ou un **lien**. À la création du code ou du lien, il peut limiter le nombre d'utilisations et la durée de validité.
- Une personne sans compte en crée un, puis répond à l'invitation.
- Quel que soit le moyen, l'élève décide : il **accepte ou refuse**. S'il a déjà un compte et qu'il est invité par e-mail, il reçoit aussi une notification dans l'application. Tant qu'il n'a pas accepté, il n'est pas dans la classe et rien n'est communiqué.
- L'invitation affiche, avant la réponse, qui verra quoi :

| Qui | Ce qu'il voit |
|---|---|
| Le professeur | Le nom et l'adresse e-mail du compte ; pour les cours de la classe seulement : la progression, les résultats aux quiz, les notes d'examens, les retours sur le cours et les contenus ajoutés à la classe |
| L'établissement, si la classe en dépend | Les résultats de la classe ; le détail d'un élève seulement avec l'accord du professeur ; les notes d'examens par API si le professeur a ouvert cet accès |
| Les autres élèves | Les contenus ajoutés à la classe, jamais les résultats |
| Personne dans la classe | Les decks, cours et révisions hors de la classe, les discussions avec l'IA, la clé d'API et le forfait personnels |

- Si la classe est rattachée plus tard à un établissement, l'accord de l'élève est redemandé avant toute communication à l'établissement.
- L'élève peut quitter la classe à tout moment : plus rien de nouveau n'est communiqué.

#### Règles : accès aux données d'un élève

- **Dans l'application** : l'établissement demande, le professeur accepte ou refuse. Sans réponse, l'accès reste fermé. L'élève est prévenu à chaque consultation.
- **Par API** : le professeur donne son accord une fois, pour une classe et une période, et peut le retirer à tout moment. Les élèves sont prévenus à l'ouverture de l'accès, et chacun peut consulter l'historique des accès à ses notes.
- **Administrateur** : son accès est limité autant que possible, mais jamais bloqué quand il doit débugger. Il n'a pas d'accord à demander : il part d'un signalement ou écrit un motif. Il peut agir si le débogage l'exige, et chaque action est enregistrée. L'accès est enregistré et la personne prévenue.

#### Règles : notifications

| Notification | Peut être coupée |
|---|---|
| Rappel de révision | oui |
| Forfait ou plafond bientôt épuisé (application ou e-mail, au choix) | canal au choix |
| Invitation dans une classe | non, elle attend une réponse |
| Génération terminée ou échouée | oui |
| Partage reçu | oui |
| Réponse à une demande d'accès | oui |
| Demande d'accès reçue par le professeur | non, elle attend une réponse |
| Accès à ses données personnelles | non, elle protège la personne |

#### Règles : signaler un problème

- Tout utilisateur connecté peut signaler. L'application lui rappelle de masquer les données personnelles visibles sur ses images.
- Elle ajoute la page, l'heure, le navigateur et la version, et les montre avant l'envoi.
- Un signalement est nouveau, en cours ou résolu.

#### Règles : qui paie l'IA

| Où le document est déposé | Qui paie |
|---|---|
| Hors d'une classe | La personne : son forfait ou sa clé |
| Dans une classe | La classe, avec le forfait ou la clé du professeur ; sinon, l'établissement |
| Dans une classe, si l'élève choisit de payer lui-même | L'élève |

« Sinon » veut dire que le professeur n'a ni forfait ni clé. Forfait épuisé ou plafond atteint : l'IA s'arrête, et le niveau au-dessus ne paie jamais à la place.

- Un forfait est un abonnement mensuel. Les prix seront fixés plus tard.
- Les forfaits s'activent ou se désactivent par configuration. **Pour l'instant, ils sont ouverts aux bêta-testeurs seulement** : les autres personnes n'en voient aucun et paient l'IA avec une clé d'API.
- Pendant la phase de test, le paiement est fictif.

#### Règles : bêta-testeurs

- Une fonctionnalité en avance de phase est dans l'un de ces trois états : désactivée, ouverte aux bêta-testeurs, ouverte à tous.
- L'administrateur choisit les bêta-testeurs, fonctionnalité par fonctionnalité, et peut en retirer un.
- Une personne qui n'est pas choisie ne voit pas la fonctionnalité et ne peut pas l'utiliser.
- Les forfaits suivent ces trois états.

### Out of scope

| Hors périmètre | Raison |
|---|---|
| L'IA qui améliore seule son cours | forme ultime du brief, notée 5 ; plus tard |
| Vidéo et audio comme source d'un cours | prévu dans une future version |
| Site web comme source d'un cours | prévu dans une future version |
| Vente de cours entre utilisateurs | bonne idée, gardée en trace pour plus tard |
| Application mobile à installer | l'application web marche sur téléphone |
| Notifications push sur téléphone | l'application et l'e-mail suffisent pour commencer |
| Utilisation hors connexion | absent du brief |
| Utilisation sans compte | les données sont séparées par compte |
| Catalogue public de decks et de cours | le partage se fait entre personnes choisies |
| Import et export Anki | présent dans `learning-app`, absent du brief |
| Connexion autre que Google ou e-mail | absent du brief |
| Reprise des comptes et des decks de `learning-app` | le produit repart de zéro |
| Autres formats de document : PowerPoint, images, PDF scannés | PDF, Word et Markdown suffisent pour commencer |
| Modification à plusieurs en même temps | absent du brief |
| Messagerie entre utilisateurs | absent du brief |
| Diplômes et attestations | absent du brief |
| Interface dans d'autres langues que le français | absent du brief |
| Bulletins de notes produits par l'application | l'établissement les fait dans son outil, avec les notes de l'API |

Hors périmètre ne veut pas dire jamais : chaque ligne sera réévaluée selon les besoins des utilisateurs.

### Differentiation

| Aujourd'hui | Avec l'application |
|---|---|
| Une seule façon d'apprendre, celle du professeur | Le même contenu en cours, flashcards, quiz ou examen : chacun choisit sa façon |
| Les juristes cherchent dans les textes de loi, sans méthode | Leur document devient un cours expliqué, avec de quoi s'entraîner et se tester |
| Des cartes faites à la main : c'est long, et des notions sont oubliées sans qu'on le sache | L'IA prépare le contenu à partir du document, une personne le relit. Le risque d'oubli est réduit, pas supprimé |
| `learning-app` : créer, réviser et partager des decks | Le parcours complet : apprendre, s'entraîner, valider, seul ou en classe |

Aucune comparaison avec des produits concurrents : elle n'a pas été vérifiée.

## Constraints

| Type | Contrainte |
|---|---|
| Délai | Livrables de cadrage à rendre le 30 décembre 2026 : PRD, stories et leur revue, chiffrage, lots |
| Délai | Aucune date de mise en production : les lots suivent le rythme de la formation |
| Équipe | Une personne avec des agents IA ; elle valide les plans et les mises en production |
| Technique | Application web, sur ordinateur et téléphone |
| Budget | 50 € par mois au maximum pendant la phase de test, IA et hébergement compris ; le plafond global d'IA est réglé sous ce montant pour laisser la place à l'hébergement, et reste modifiable |
| Sécurité | Une clé d'API déposée n'est jamais réaffichée en entier, ni écrite dans les journaux ou un signalement |
| Données | Données séparées par compte et par établissement ; accès de l'établissement et de l'administrateur enregistrés |
| Réglementaire | RGPD **non vérifié**, surtout pour les mineurs : aucun vrai établissement avant cette vérification. L'inscription étant ouverte à tous, un mineur peut créer un compte : risque **non évalué** |
| Contenu | Chacun ne dépose que des documents qu'il a le droit d'utiliser ; règles sur le droit d'auteur **non vérifiées** |
| Dépendances | Un service d'e-mail, un service d'IA avec recherche Internet, un service de paiement ; Google en option : l'application marche sans lui. Choix à l'étape architecture |
| Dépôt | Public : aucun secret ni donnée personnelle |

## Success criteria

| # | Critère | Mesure |
|---|---|---|
| 1 | Périmètre livré | Les 24 fonctionnalités sont en production, même si une configuration en désactive certaines, critères de leurs stories validés et test de production au vert |
| 2 | **Hypothèse** | Au moins 4 personnes sur 5 ont une meilleure note au même test un mois après, avec au moins 2 façons d'apprendre différentes parmi celles qui progressent |
| 3 | Simple à utiliser | Au moins 4 personnes sur 5 passent de leur document à un cours publié sans aide |
| 4 | Coût maîtrisé | 50 € au maximum chaque mois du test |
| 5 | Données séparées | Des tests automatiques vérifient chaque rôle : aucun accès non autorisé ne passe |
| 6 | Accès visibles | Chaque consultation par l'établissement ou l'administrateur est enregistrée et la personne prévenue ; pour l'API, à l'ouverture de l'accès |

## Décisions

| N° | Décision |
|---|---|
| D-01 | L'adulte qui apprend seul est le premier public |
| D-02 | Le périmètre suit le brief ; rien d'autre n'est repris de `learning-app` |
| D-03 | La génération d'un cours, notée 5, reste dans le périmètre : c'est le cœur de la valeur |
| D-04 | Un quiz sert à s'entraîner, un examen donne une note |
| D-05 | L'administrateur peut accéder au compte d'une personne pour débugger, sans accord, avec trace et notification |
| D-06 | L'accès aux notes par API s'ouvre par classe et par période, pas à chaque récupération |
| D-07 | Google est une alternative, jamais une obligation |
| D-08 | Un élève accepte ou refuse de rejoindre une classe, après avoir vu quelles données seront communiquées |
| D-09 | L'IA génère aussi des flashcards, des quiz et des examens |
| D-10 | L'administrateur crée les établissements ; créer une classe rend professeur ; les rôles se cumulent |
| D-11 | Correction automatique seulement ; examen noté sur 20, tous les passages conservés |
| D-12 | Forfait mensuel ; paiement fictif pendant le test |
| D-13 | Un plafond global limite les dépenses d'IA de l'application |
| D-14 | L'inscription est ouverte à tous, y compris pendant le test |
| D-15 | Une classe se rejoint par e-mail, code ou lien, avec limite d'utilisations et durée de validité en option |
| D-16 | Les forfaits s'activent par configuration ; désactivés pour l'instant (état de départ remplacé par D-18) |
| D-17 | L'administrateur peut ouvrir une fonctionnalité à des bêta-testeurs avant les autres |
| D-18 | Les forfaits sont ouverts aux bêta-testeurs dès le départ, fermés aux autres |

## Historique

| Version | Date | Changement |
|---|---|---|
| 1.2 | 2026-12-28 | Forfaits activables par configuration et ouverts aux bêta-testeurs |
| 1.1 | 2026-12-28 | Corrections après relecture : voir [reviews/prd.md](reviews/prd.md) |
| 1.0 | 2026-12-28 | Première version |
