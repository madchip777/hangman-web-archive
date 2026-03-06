<img src="projet/static/imgs/logo.png" alt="lgo" width="200"/>

# 💀 Hangman Delux Web Edition (Projet Hangman Web)

Ce Projet est un travail réalisé en groupe de 2 pour notre première année d'étude à Ynov.
Il s'agit d'une adaptation de Hangman Delux notre premier projet en Go. En une version sur navigateur Web. L'objectif est de deviné le mot à l'écran en ne voyant que le nombre de caractère et d'espace. À chaque érreur, les points de vie du joueurs baisse et un dessin d'un pendu se dessine. Quand le dessin du pendu est complet (donc quand le joueur n'as plus de vie) le joueur à perdu. Pour gagné il faut deviner le mot.


## 🚨 Fonctionnalités

- 🌗 Un thème claire et sombre
- 💾 Un système de sauvegarde sur le site
- 🍪 Utilisation de cookies pour sauvegarder sur la page
- 📚 L'ensemble des fonctionnalités demandé par les consignes du projet


## 📦 Installation

Premièrement il vous faut installer la dernière version dans la branche main en cliquant sur le bouton entourner : (voir image ci-dessous)
![image d'installation 1](img1.png)</br>
Il est aussi possible d'utiliser la commande ci-dessous si vous possédez git :

```bash
  git clone https://ytrack.learn.ynov.com/git/comaxime/hangman.git
  cd hangman-web
```

Ensuite, pour pouvoir jouer au jeu il faut tout d'abord compiler le jeu, pour cela il faut simplement exécuter le code ci-dessous dans un bash en fonction de votre OS :
- Windows : `./CompileGameWindows.cmd`
- Linux : `sh CompileGameLinux.sh`

## ⚙️ Options

- `--port <port>` Afin de changer le port de lancement du serveur local

## 🚀 Lancement

Une fois le jeu compilé, l'exécutable `Hangman.exe` apparaîtra. Celui-ci accepte plusieurs options : 
```bash
./HangmanWeb.exe
```
&nbsp;Ensuite il vous faut aller sur le lien afficher dans le terminal.
<br>
<br>
Ce lien devrait apparaitre à peut prêt de cette manière :
```
Serveur lancée sur :  http://localhost":8000
```
&nbsp;Si le serveur local a été lancer sur un autre port, alors **8000** sera remplacé par le port choisie.

## 🧑‍💻 Utilisation

**1. Lancer le serveur local du jeu** :
```bash
./HangmanWeb
```

**2. Lancer le serveur local du jeu sur un `port` spécifique** : nous prendons comme port d'exemple le port 6060
```bash
./HangmanWeb --port 6060
```

## 📁 Fichier du Projet
- **main.go** : Fichier principale du projet.
- **functions/html_functs.go** : Fonction utlitaire pour le serveur local et lancement de celui-ci. 
- **functions/html_pages.go** : Fonctions de fonctionnement de chaque pages du jeu.
- **data/** : Dossier contenant toutes les ressources nécessaire au jeu (les liste de mots).
- **static/** : Dossier contenant les fichiers statics comme le css et les images.
- **templates/** : Dossier contenant tout les templates du site.
- **ressources bruts/** : Dossier contenant les sauvegardes des ressources du site en brut <br>
&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;(ex: contient le projet AffinityDesigner du logo du site).
- **CompileGameLinux.sh** : Permet la compilation du jeu sur les machines utilisant Linux.
- **CompileGameWindows.cmd** : Permet la compilation du jeu sur les machines utilisant Windows.

## 💽 Sauvegarde

Par défaut le jeu sauvegarde les informations de la partie en cours et les stats du joueur dans un cookie.<br>
Il est possible de télécharger sa sauvegarde et sur `https://localhost:[port]/save`<br>
(où `[port]` est le port sur lequel le serveur est lancé, par défaut il s'agit de `8080`)

## 📝 Licence

Ce projet est sous licence [MIT](https://choosealicense.com/licenses/mit/). Consultez le fichier LICENSE pour plus de détails.


## 📞 Support

Pour toute question ou problème, vous pouvez ouvrir un [Ticket](https://ytrack.learn.ynov.com/git/comaxime/hangman-web/issues/new). Veulliez ne pas nous contacter par mails. (comme les projets sont bloqués en verrouillé, ce lien ne marche surement pas vraiment.)


## 🤖 Auteurs

Développé par [Maxime CORDONNIER](https://ytrack.learn.ynov.com/git/comaxime) et [Madchip77](https://github.com/madchip777)
