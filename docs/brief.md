# Brief — Ultra Learning App

> Le besoin, avant le PRD. Il dit quoi et pourquoi, jamais comment.

## Le projet

Une application pour apprendre et valider ses acquis. Elle réunit des cours, des flashcards, des questionnaires, des quiz et des examens.

## Pour qui

- **L'élève** : il apprend seul ou avec un professeur, il révise, il vérifie ce qu'il sait.
- **Le professeur** : il met un cours à disposition, puis l'améliore selon les retours de ses élèves.
- **L'établissement** : il regroupe plusieurs professeurs, donc plusieurs cours et plusieurs classes.

Premiers vrais utilisateurs : moi, et des amis juristes qui doivent apprendre des textes légaux et préparer des tests.

## Le problème

La manière d'enseigner en France ne convient pas à tout le monde. On dépend de la façon d'enseigner de son professeur, alors que chacun apprend différemment.

L'application donne à chacun son professeur particulier, et met en avant les différentes manières d'apprendre. L'ambition derrière : montrer à l'Éducation nationale que son modèle est dépassé.

Pour les premiers utilisateurs, aujourd'hui :

- Ils prennent les textes de loi, cherchent dedans, et apprennent par la pratique. Ils n'ont pas de vraie méthode pour les apprendre.
- Ils connaissent mal les textes et galèrent. Ils sont en retard sur les autres avocats et juristes.
- « J'ai un cours en PDF et j'en fais des cartes à la main : c'est long, des notions sont oubliées sans que je le sache, mes questions sont mal formulées. »

## Ce que je veux vérifier

On peut apprendre de multiples manières, et cette application aide tout type de personne, quelle que soit sa façon préférée d'apprendre.

Ce n'est pas encore vérifié. Le signal :

- 5 personnes, dont mes amis juristes, apprennent chacune un texte avec l'application, à leur façon : cours, flashcards ou quiz.
- Elles passent le même test avant, puis un mois après. Je ne compte pas parmi les 5.
- C'est réussi si au moins 4 sur 5 progressent, avec au moins deux façons d'apprendre différentes parmi celles qui progressent.

Un groupe aussi petit donne un indice, pas une preuve.

## Ce que j'imagine

### D'abord : apprendre et se tester

« Avoir des flashcards, un moyen d'associer des leçons avec les flashcards, et avoir des questionnaires et des examens, ce serait déjà excellent. »

- Des flashcards à réviser.
- Des leçons, associées aux flashcards.
- Des questionnaires et des quiz.
- Des examens, pour valider les acquis.

### Autour : des comptes et du partage

- Des comptes, avec des données séparées pour chacun. L'inscription est ouverte à tous. On se connecte avec son e-mail et un mot de passe ; le compte Google est une alternative.
- À la création d'un compte, l'adresse e-mail est vérifiée par un message envoyé à cette adresse.
- Tout le monde peut partager un deck ou un cours, y compris entre élèves, sans professeur. Celui qui partage choisit : lecture seule, ou modification.
- Un professeur crée une classe et y met un cours à disposition. Il invite ses élèves par e-mail, ou avec un code ou un lien dont il peut limiter le nombre d'utilisations et la durée. Chacun voit quelles données seront communiquées, puis accepte ou refuse. Il choisit si ses élèves peuvent y ajouter leurs propres cours et PDF, ou non.
- Les élèves font des retours sur le cours, et le professeur l'améliore.
- Le professeur voit la progression de chacun de ses élèves.
- L'établissement voit les résultats par classe. Pour le détail d'un élève, il demande l'autorisation au professeur, selon le besoin : par exemple pour faire les bulletins de notes. L'élève est prévenu à chaque accès.
- L'établissement peut récupérer les notes d'examens par API, pour automatiser ses bulletins. Le professeur donne son accord une fois, pour une classe et une période ; les élèves sont prévenus à l'ouverture de l'accès.
- Des notifications, dans l'application et par e-mail : rappels de révision, invitations, demandes d'accès, accès à ses données personnelles, forfait bientôt épuisé.
- Tout utilisateur peut signaler un problème de l'application, avec jusqu'à 3 images. L'administrateur le traite, et peut voir l'application comme la personne la voit si c'est nécessaire pour débugger.
- L'administrateur choisit des bêta-testeurs, qui essaient une fonctionnalité avant les autres.

### Ensuite : un document devient un cours

Le document est un PDF, un Word ou un Markdown. Ce qui suit vaut pour les trois.

- Tout le monde peut déposer un PDF : chez soi, ou dans une classe si le professeur l'autorise. L'IA fait une recherche approfondie, puis génère un cours, des flashcards, des quiz et des examens.
- Le PDF reste la base. L'IA cherche aussi sur Internet pour reformuler, vulgariser et compléter.
- Le but : que l'élève comprenne mieux qu'avec le PDF seul.

### Qui paie l'IA

Deux moyens de paiement coexistent :

- **Sa propre clé d'API** : on paie directement sa consommation.
- **Un forfait** : on paie l'application, qui fournit la clé. Une configuration l'active ou le désactive ; pour l'instant, il est ouvert aux bêta-testeurs seulement.

Chacun existe à trois niveaux : la personne, la classe, l'établissement. Un forfait vaut pour le niveau de celui qui le demande : un élève pour lui-même, un professeur pour sa classe, un établissement pour tous ses professeurs et leurs élèves.

L'endroit où l'on dépose le PDF décide de qui paie :

| Où | Qui paie |
|---|---|
| Hors d'une classe | La personne : son forfait ou sa clé |
| Dans une classe | La classe, avec le forfait ou la clé du professeur ; sinon, l'établissement |
| Dans une classe, si l'élève choisit de payer lui-même | L'élève |

Quand un forfait est épuisé, l'IA s'arrête : le niveau au-dessus ne paie jamais à la place. Une notification prévient avant l'épuisement, dans l'application ou par e-mail (à choisir).

Une clé d'API peut avoir un plafond mensuel : une fois atteint, l'IA s'arrête aussi.

Aucun niveau n'est obligatoire : un professeur peut remplacer la clé de l'établissement par la sienne pour sa classe, ou lui demander une clé propre à la classe. L'établissement peut imposer sa clé à une classe qui lui est rattachée.

### Plus tard : un professeur particulier

- Une discussion avec l'IA pour demander une clarification ou une reformulation.
- La forme ultime : à chaque reformulation, l'IA apprend et améliore son cours.

## Les briques de la formation

| Brique                            | Dans ce projet                                                                | Statut                      |
|-----------------------------------|-------------------------------------------------------------------------------|-----------------------------|
| AuthN (obligatoire) | Comptes : inscription, vérification de l'adresse e-mail, connexion, session, connexion avec Google | Demandé |
| AuthZ (obligatoire) | Quatre rôles : élève, professeur, responsable d'établissement, administrateur de l'application ; et des droits sur un deck ou un cours partagé | Demandé, droits à préciser |
| Intégration externe (obligatoire) | La connexion avec Google, l'envoi d'e-mails, et le service d'IA qui génère le cours | Demandé |
| Multi-tenant (au choix)           | Des établissements séparés, avec leurs professeurs, leurs classes et leur clé | Demandé                     |
| Paiement (au choix)               | Des forfaits : par personne, par classe, par établissement                    | Demandé                     |
| Fichiers (au choix)               | Dépôt et traitement d'un PDF, d'un Word ou d'un Markdown ; images jointes à un signalement                                             | Demandé                     |
| API exposée (au choix) | Les notes d'examens récupérées par l'établissement, en lecture seule | Demandé |
| Asynchrone (au choix)             | La génération d'un cours est longue : elle tourne en arrière-plan             | Proposé                     |
| IA (au choix)                     | Un contenu généré, relu par une personne avant d'être publié                  | Demandé, relecture proposée |

## L'ordre

Pas à pas : on cadre tout, on ne livre pas tout de suite la forme ultime.

1. Flashcards, leçons, questionnaires et examens.
2. Partage et professeur.
3. Un PDF devient un cours.
4. La discussion avec l'IA.
5. L'IA qui améliore seule son cours (hors périmètre du PRD).

À placer : les établissements et les forfaits.

Le lot initial sera choisi après le découpage en stories, dans `docs/lots.md`.

## Ce que je ne veux pas faire

Tranché pendant le PRD. La liste complète est dans [prd.md](prd.md), section « Out of scope ». À garder en trace pour plus tard :

- L'IA qui améliore seule son cours.
- La vidéo, l'audio et les sites web comme source d'un cours.
- La vente de cours entre utilisateurs.

## Contraintes connues

- L'IA paraît « compliquée et coûteuse » : son coût doit rester maîtrisé. Pendant la phase de test : 50 € par mois au maximum, hébergement compris.
- Pour cette phase, je crée une classe avec ma clé d'API et j'y invite mes amis. Les forfaits sont ouverts aux bêta-testeurs que je choisis, avec un paiement fictif.

## Questions ouvertes

- Ce que le RGPD impose pour l'accès de l'établissement aux données d'un élève, surtout mineur : non vérifié. À faire avant d'ouvrir l'application à un vrai établissement. L'inscription étant ouverte à tous, le cas des mineurs est à évaluer.
