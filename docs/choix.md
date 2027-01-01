# Choix · Ultra Learning App

> Mes préférences, avant `/ztp-architect`, qui les reprendra. Chaque décision aura ensuite son ADR.

## Architecture

Choix : front + API séparés

Raison :

- **Mon expérience.** Quand je suis passé en front + API, j'ai trouvé ça très agréable, bien séparé, bien distinct. C'était beaucoup plus clair, pour moi comme pour la relecture, et encore plus pour la séparation ensuite.
- **La suite.** Mon but, à l'avenir, est d'avoir une application mobile.

Option écartée : monolithe full-stack

- Par expérience. J'ai commencé à travailler en monolithe, avec Symfony : il y en avait partout, le code était imbitable, et la maintenance n'était ni pratique ni agréable.
- C'était à mes débuts de développeur : je ne connaissais pas encore les design patterns et les architectures. Cela a pu jouer, mais mes expériences ont été très négatives.

### Gestion des droits

Choix : aux deux niveaux, le front et l'API sont tous les deux capables de gérer les droits.

Raison : mon objectif, dans un futur très lointain, est de faire du hors ligne.

Précision : l'API revérifie toujours chaque lecture et chaque écriture (règle commune de [stories.md](stories.md)). Le hors ligne reste hors périmètre du PRD.

### Dépôt

Choix : un seul et unique dépôt pour le front et l'API.

### Langage de l'API

Choix : Go

Raison :

- **Déploiement.** Il compile en un seul binaire, sans runtime ni `node_modules`. Les images Docker sont minuscules et le démarrage quasi instantané.
- **Concurrence.** Les goroutines exploitent tous les cœurs du processeur. Node exécute le code sur un seul thread, sauf à passer par des workers.
- **Performances.** Il est souvent nettement plus rapide sur du calcul et consomme moins de mémoire. L'équipe TypeScript a d'ailleurs choisi Go pour réécrire son propre compilateur.
- **Simplicité.** Le langage est petit, avec un formatage unique et des outils intégrés (tests, profilage, build). Le code d'un autre se lit facilement.
- **Stabilité.** La bibliothèque standard est riche, donc il y a moins de dépendances à maintenir, et la compatibilité entre versions est très bonne.

Option écartée : TypeScript

### Structure du code

Choix : un mix feature et couches, pour le front et l'API. Un dossier par feature, avec les mêmes couches dans chacun.

Raison : avec 61 stories, un agent trouve tout ce qui concerne une feature au même endroit, et chaque nouvelle feature reprend la même forme.

Option écartée : par couches seules. Le code d'une même feature serait dispersé dans tout le projet.
