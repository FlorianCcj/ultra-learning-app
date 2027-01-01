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
| 11 | Progression de chaque élève, vue par le professeur | 4 | droits sur les données d'autrui, calculs par élève |
| 12 | Établissement : ses professeurs et ses classes, données séparées | 4 | multi-tenant, rôles |
| 13 | Résultats par classe pour l'établissement ; détail d'un élève sur accord du professeur | 4 | droits, demande et accord |
| 14 | Un PDF, un Word ou un Markdown devient un cours en leçons, avec ses flashcards, ses quiz et ses examens | 5 | IA, recherche Internet, arrière-plan ; gardé car c'est le cœur de la valeur |
| 15 | Relire le contenu généré avant de le publier | 3 | plusieurs états |
| 16 | Clés d'API par personne, classe et établissement | 4 | intégration, règle de qui paie |
| 17 | Suivi de la consommation et forfaits par personne, classe et établissement, avec alerte et arrêt ; plafond mensuel par clé d'API, et plafond global sur les dépenses d'IA de l'application. Les forfaits s'activent ou se désactivent par configuration | 4 | paiement |
| 18 | Discuter avec l'IA pour clarifier ou reformuler, seul ou devant la classe, avec son nom ou en anonyme | 4 | intégration |
| 19 | Signaler un problème de l'application, avec description et jusqu'à 3 images ; l'administrateur suit chaque signalement | 4 | rôle administrateur, plusieurs états |
| 20 | Notifications dans l'application et par e-mail, réglables par type, sauf celles qu'on ne peut pas couper | 4 | envois programmés, e-mail externe |
| 21 | L'administrateur ouvre l'application comme la personne la voit, depuis un signalement ou avec un motif écrit | 4 | droits, données personnelles |
| 22 | L'établissement récupère les notes d'examens par API, en lecture seule | 4 | intégration, droits, données personnelles |
| 23 | Supprimer son compte | 4 | effets sur tous les rôles, les partages, les données et le paiement |
| 24 | Bêta-testeurs : l'administrateur choisit les personnes qui essaient une fonctionnalité avant les autres | 4 | droits par personne et par fonctionnalité |

Scale: 1 trivial CRUD · 2 form + persistence + list · 3 business logic / several states · 4 integrations, payments, roles · 5 real-time, migrations, external systems. A 5 is an out-of-scope candidate — keep it only if it IS the core value.

#### Règles : rôles

- Toute personne inscrite peut apprendre, créer et partager.
- Créer une classe fait de cette personne le professeur de la classe.
- L'administrateur de l'application crée un établissement et nomme son responsable.
- L'administrateur peut remplacer le responsable d'un établissement. Le responsable, ou son remplaçant, doit déjà avoir un compte.
- L'établissement propose à un professeur de le rattacher ; le professeur accepte ou refuse.
- Une même personne peut cumuler plusieurs rôles.

#### Règles : quiz et examens

- Les questions sont à correction automatique seulement.
- Trois types de questions : choix unique, choix multiples, vrai/faux.
- Un quiz corrige chaque réponse immédiatement.
- Un examen est noté sur 20. Le corrigé est visible à la fin. Plusieurs passages sont possibles, et tous sont conservés.

#### Règles : contenu généré

- Le document reste la base. Ce qui vient d'Internet cite sa source.
- Une personne relit le contenu avant de le publier.
- Dans une classe, le professeur choisit si un cours généré par un élève attend son approbation avant d'être visible. Cela vaut pour tout cours généré, même hors de la classe ; un cours approuvé puis modifié attend une nouvelle approbation.

#### Règles : rejoindre une classe

- Le professeur invite par e-mail, ou partage un **code** ou un **lien**. À la création du code ou du lien, il peut limiter le nombre d'utilisations et la durée de validité.
- Une personne sans compte en crée un, puis répond à l'invitation.
- L'inscription ne demande pas de nom. L'application le demande quand la personne crée sa première classe ou accepte d'en rejoindre une ; il est modifiable ensuite.
- Quel que soit le moyen, l'élève décide : il **accepte ou refuse**. S'il a déjà un compte et qu'il est invité par e-mail, il reçoit aussi une notification dans l'application. Tant qu'il n'a pas accepté, il n'est pas dans la classe et rien n'est communiqué.
- L'invitation affiche, avant la réponse, qui verra quoi :

| Qui | Ce qu'il voit |
|---|---|
| Le professeur | Le nom et l'adresse e-mail du compte ; pour les cours de la classe seulement : la progression, les résultats aux quiz, les notes d'examens, les retours sur le cours, les contenus ajoutés à la classe et les discussions de classe avec l'IA, y compris l'auteur d'une question anonyme s'il choisit de le révéler |
| L'établissement, si la classe en dépend et si l'élève l'a accepté | Le nom et l'adresse e-mail de l'élève ; les résultats de la classe ; le détail d'un élève seulement avec l'accord du professeur ; les notes d'examens par API si le professeur a ouvert cet accès |
| Les autres élèves | Les contenus ajoutés à la classe et les discussions de classe avec l'IA, sans le nom de l'auteur s'il a choisi l'anonymat ; jamais les résultats |
| Personne dans la classe | Les decks, cours et révisions hors de la classe, les discussions privées avec l'IA, la clé d'API et le forfait personnels |

- Si la classe est rattachée plus tard à un établissement, l'accord de l'élève est redemandé avant toute communication à l'établissement. Ce rattachement est définitif : une classe rattachée ne peut pas être détachée.
- Si la classe est déjà rattachée à un établissement, l'élève donne deux réponses : une pour la classe, une pour l'établissement. Il peut accepter la classe et refuser l'établissement.
- L'élève peut quitter la classe à tout moment : plus rien de nouveau n'est communiqué. Le professeur garde les résultats d'avant le départ. Si l'élève avait accepté l'établissement, l'API lui donne encore ses notes d'avant le départ, jusqu'à la fin de l'accès accordé. L'élève est averti des deux. S'il supprime son compte, il disparaît aussitôt de l'API. S'il est parti avant l'ouverture de l'accès, ses notes n'y figurent pas.

#### Règles : accès aux données d'un élève

- **Dans l'application** : l'établissement demande, le professeur accepte ou refuse. Sans réponse, l'accès reste fermé. L'élève est prévenu à chaque consultation.
- **Par API** : le professeur donne son accord une fois, pour une classe, et peut le retirer à tout moment. Il fixe deux choses distinctes : la période des examens concernés, et la date de fin de l'accès. Si la classe ferme, l'accès continue jusqu'à cette date. Les élèves sont prévenus à l'ouverture de l'accès, et chacun peut consulter l'historique des accès à ses notes.
- **Administrateur** : son accès est limité autant que possible, mais jamais bloqué quand il doit débugger. Il n'a pas d'accord à demander : il part d'un signalement ou écrit un motif. Il peut agir si le débogage l'exige, et chaque action est enregistrée. L'accès est enregistré et la personne prévenue.

#### Règles : notifications

| Notification | Peut être coupée |
|---|---|
| Rappel de révision | oui |
| Forfait ou plafond bientôt épuisé (application ou e-mail, au choix) | canal au choix |
| Invitation dans une classe | non, elle attend une réponse |
| Génération terminée ou échouée | oui |
| Partage reçu | oui |
| Classe fermée | oui |
| Clé de classe imposée, ou réponse à une demande de clé | oui |
| Demande d'accord pour rattacher sa classe à un établissement | non, elle attend une réponse |
| Renouvellement d'un forfait refusé | canal au choix |
| Proposition de rattachement, ou demande de clé de classe | non, elle attend une réponse |
| Réponse à une demande d'accès | oui |
| Demande d'accès reçue par le professeur | non, elle attend une réponse |
| Accès à ses données personnelles | non, elle protège la personne |

« Canal au choix » : au moins un canal, l'application ou l'e-mail, reste actif.

#### Règles : signaler un problème

- Tout utilisateur connecté peut signaler. L'application lui rappelle de masquer les données personnelles visibles sur ses images.
- Elle ajoute la page, l'heure, le navigateur et la version, et les montre avant l'envoi.
- Un signalement est nouveau, en cours ou résolu.

#### Règles : qui paie l'IA

| Où le document est déposé | Qui paie |
|---|---|
| Hors d'une classe | La personne : son forfait ou sa clé |
| Dans une classe | Le moyen de la classe, selon l'ordre ci-dessous |
| Dans une classe, si l'élève choisit de payer lui-même | L'élève |

Dans une classe, le premier moyen présent paie :

1. La clé imposée par l'établissement à une classe qui lui est rattachée.
2. Le moyen affecté à la classe : la clé du professeur, une clé propre à la classe fournie par l'établissement à sa demande, ou un forfait de classe.
3. Le moyen par défaut de l'établissement : sa clé ou son forfait.

Une personne ou un établissement peut enregistrer plusieurs clés. Chacune a un nom et un plafond général.

Une clé affectée à une classe a un plafond propre à la classe. La dépense de la classe compte aussi dans le plafond général de cette clé. Si la clé appartient à l'établissement, son responsable fixe ce plafond et reçoit l'alerte ; le professeur voit seulement la dépense de sa classe.

Supprimer une clé encore utilisée par une classe y arrête l'IA, avec une explication, jusqu'au choix d'un autre moyen.

Sans aucun moyen, l'IA est fermée. Tout le reste fonctionne : écrire ses leçons, flashcards, quiz et examens, et recevoir des partages. La clé personnelle du professeur ne sert à la classe que s'il l'y affecte. Forfait épuisé ou plafond atteint : l'IA s'arrête, et le niveau au-dessus ne paie jamais à la place.

- Un forfait est un abonnement mensuel. Les prix seront fixés plus tard.
- Les forfaits de la personne, de la classe et de l'établissement suivent les mêmes règles de renouvellement et de résiliation : renouvelé chaque mois, et, une fois résilié, utilisable jusqu'à la fin du mois payé.
- Les forfaits s'activent ou se désactivent par configuration. **Pour l'instant, ils sont ouverts aux bêta-testeurs seulement** : les autres personnes n'en voient aucun et paient l'IA avec une clé d'API.
- Pendant la phase de test, le paiement est fictif.

- Discussion avec l'IA : la classe paie sur un cours de classe, la personne paie ailleurs.

#### Règles : discuter avec l'IA

| Mode | Qui voit la discussion |
|---|---|
| Privé | L'élève seul |
| Dans la classe | Toute la classe et le professeur, avec le nom de l'élève |
| Dans la classe, en anonyme | Toute la classe et le professeur, sans le nom. Le professeur peut révéler l'auteur, pour lui seul |

- L'élève choisit le mode avant d'envoyer, et sait que le professeur peut révéler l'auteur d'une question anonyme.
- Le professeur peut fermer une discussion de classe, pour éviter la surcharge de contexte. Elle reste lisible.

#### Règles : bêta-testeurs

- Une fonctionnalité en avance de phase est dans l'un de ces trois états : désactivée, ouverte aux bêta-testeurs, ouverte à tous.
- L'administrateur choisit les bêta-testeurs, fonctionnalité par fonctionnalité, et peut en retirer un. Un forfait déjà payé reste alors utilisable jusqu'à la fin du mois payé, sans renouvellement. Il en va de même du forfait d'un établissement dont le nouveau responsable n'est pas bêta-testeur.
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
| D-19 | Questions à choix unique, à choix multiples ou vrai/faux |
| D-20 | Après un départ, le professeur garde les résultats antérieurs ; l'élève en est averti |
| D-21 | L'approbation d'un cours généré par un élève est un réglage de la classe |
| D-22 | La classe paie la discussion avec l'IA sur un cours de classe ; la personne paie ailleurs |
| D-23 | Trois modes de discussion avec l'IA : privé, dans la classe, dans la classe en anonyme ; le professeur peut fermer une discussion de classe |
| D-24 | Supprimer le compte d'un professeur ferme ses classes, après un avertissement, et prévient les élèves |
| D-25 | L'administrateur peut remplacer le responsable d'un établissement |
| D-26 | L'établissement voit le nom et l'e-mail des élèves qui ont accepté le rattachement de leur classe, sans leurs résultats |
| D-27 | Dans une classe rattachée, la clé de l'établissement sert par défaut ; le professeur peut la remplacer par la sienne ou en demander une propre à sa classe |
| D-28 | L'établissement peut imposer sa clé à une classe qui lui est rattachée |
| D-29 | La dépense d'une classe compte dans le plafond de la classe et dans le plafond général de la clé |
| D-30 | Une classe fermée disparaît de l'espace de l'établissement ; l'API garde ses notes jusqu'à la fin de la période accordée |
| D-31 | Une classe rattachée à un établissement ne peut pas être détachée |
| D-32 | Un bêta-testeur retiré garde son forfait jusqu'à la fin du mois payé ; fermer une classe résilie son forfait |
| D-33 | Sans moyen de payer l'IA, tout le reste de l'application fonctionne |
| D-34 | Le nom est demandé à la création ou à l'entrée dans une classe, pas à l'inscription |
| D-35 | L'accord pour l'API a deux dates distinctes : la période des examens concernés et la fin de l'accès ; « la fin de la période accordée » de D-30 devient la fin de l'accès |
| D-36 | Après le départ d'un élève, l'API donne encore à l'établissement ses notes d'avant le départ, jusqu'à la fin de l'accès ; l'élève en est averti |
| D-37 | Un élève invité dans une classe rattachée peut accepter la classe et refuser l'établissement |
| D-38 | Une personne ou un établissement peut avoir plusieurs clés d'API, chacune avec un nom et un plafond |
| D-39 | Le forfait d'établissement se renouvelle et se résilie comme le forfait personnel |
| D-40 | Un élève qui supprime son compte disparaît aussitôt de l'API, contrairement à un élève qui quitte la classe (D-36) |
| D-41 | L'approbation du professeur vaut pour tout cours généré par un élève, quel que soit son chemin vers la classe ; un cours approuvé puis modifié attend une nouvelle approbation |
| D-42 | Un élève parti avant l'ouverture de l'accès par API n'y figure pas |
| D-43 | Le responsable fixe le plafond de classe d'une clé de l'établissement et reçoit l'alerte ; le professeur voit seulement la dépense de sa classe |
| D-44 | Supprimer une clé encore utilisée par une classe y arrête l'IA jusqu'au choix d'un autre moyen |
| D-45 | Une notification « canal au choix » garde au moins un canal actif |
| D-46 | Un responsable d'établissement doit déjà avoir un compte ; s'il est remplacé par une personne qui n'est pas bêta-testeur, le forfait va jusqu'à la fin du mois payé, sans renouvellement |

## Historique

| Version | Date | Changement |
|---|---|---|
| 1.10 | 2027-01-01 | Approbation de tout cours généré, départ avant l'accès par API, plafond et suppression des clés, canal minimal, responsable |
| 1.9 | 2027-01-01 | Effet de la suppression du compte d'un élève sur l'API |
| 1.8 | 2027-01-01 | Nom demandé en classe, deux dates pour l'API, départ et refus d'un élève, plusieurs clés, forfait d'établissement |
| 1.7 | 2026-12-28 | Rattachement définitif d'une classe, fin des forfaits, usage sans IA |
| 1.6 | 2026-12-28 | Plafonds combinés, notes par API après la fermeture d'une classe |
| 1.5 | 2026-12-28 | Règle de paiement d'une classe, élèves visibles de l'établissement |
| 1.4 | 2026-12-28 | Fermeture des classes d'un compte supprimé, remplacement d'un responsable, fonctionnalités 11 et 23 notées 4 |
| 1.3 | 2026-12-28 | Modes de discussion avec l'IA, approbation réglable par classe, choix du découpage confirmés |
| 1.2 | 2026-12-28 | Forfaits activables par configuration et ouverts aux bêta-testeurs |
| 1.1 | 2026-12-28 | Corrections après relecture : voir [reviews/prd.md](reviews/prd.md) |
| 1.0 | 2026-12-28 | Première version |
