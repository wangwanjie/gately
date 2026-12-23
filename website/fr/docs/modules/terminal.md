# Terminal Web

Connectez-vous à des serveurs SSH et Telnet ou au shell local depuis votre navigateur. Les sessions sont conservées sur le serveur et peuvent être rattachées à nouveau après une déconnexion. Le point d'entrée est « Hôtes → Terminal Web » dans la barre latérale.

## Types de connexion

| Type | Description |
| --- | --- |
| SSH | Prend en charge l'authentification par mot de passe et par clé privée (collez une clé privée ou indiquez un chemin `keyFile` sur le serveur ; les phrases secrètes de clé sont prises en charge). Vous pouvez définir le `workDir` à rejoindre après la connexion, `keepAlive`, le délai de connexion (1 à 120 secondes, 15 par défaut) et un proxy |
| Telnet | Port 23 par défaut. Lorsque des invites telles que `login:`, `username:` et `password:` sont détectées, le champ correspondant est rempli automatiquement, une fois chacun. Un proxy peut être défini |
| Shell local | Ouvre directement un shell sur l'appareil qui exécute Gately. Vous pouvez préciser le chemin du shell, le répertoire de travail et des variables d'environnement supplémentaires |

Chaque connexion peut avoir une remarque. La liste des connexions permet le tri par glisser-déposer et le « Test de connexion » : pour SSH, il renvoie la version du serveur et la latence ; pour Telnet, il vérifie uniquement l'accessibilité TCP (y compris via le proxy) ; les connexions de shell local ne peuvent pas être testées. Lorsque vous modifiez une connexion, le mot de passe, la clé privée, la phrase secrète de la clé et le mot de passe du proxy sont affichés masqués, et les valeurs d'origine sont conservées si vous ne les changez pas ; le répertoire de travail, le délai d'expiration, le keepalive, le proxy et les dossiers d'accès rapide sont regroupés sous « Paramètres avancés », qui se déplient automatiquement quand une valeur n'est pas celle par défaut.

Un champ de recherche reste affiché en haut de la liste des connexions ; il compare mot par mot le nom, le groupe, la remarque et l'adresse, déplie automatiquement les groupes trouvés pendant la saisie et rétablit l'état replié d'origine une fois vidé. Les flèches déplacent la surbrillance, Entrée ouvre, Échap vide. La première ligne de chaque connexion affiche le nom et le nombre d'onglets ouverts sur cette page, la deuxième le protocole, l'utilisateur et l'adresse, la troisième la remarque ; quand des noms partagent le même préfixe, la fin qui les distingue est conservée (par exemple `prod-gz…-02`), et le survol affiche le nom complet et l'adresse. La colonne des connexions peut être masquée dans l'en-tête de l'espace de travail.

Dans « Paramètres », vous pouvez gérer des « préréglages d’identifiants SSH » (mot de passe ou clé privée, avec un nom d’utilisateur par défaut facultatif). Choisissez un préréglage lors de l’ajout ou de la modification d’une connexion SSH pour le réutiliser : plusieurs connexions peuvent partager le même identifiant, et les modifications du préréglage s’appliquent à la prochaine connexion. Un préréglage encore référencé par une connexion ne peut pas être supprimé.

### Proxy

Les connexions SSH et Telnet peuvent chacune utiliser leur propre proxy sortant de type `socks5` ou `http`, avec un nom d'utilisateur et un mot de passe de proxy facultatifs.

### Confiance à la première utilisation pour les clés d'hôte

Lors de la première connexion SSH, l'empreinte de l'hôte du serveur est enregistrée et considérée comme fiable, puis vérifiée à chaque connexion ultérieure. Après la réinstallation d'un serveur ou un changement de ses clés, exécutez « Réinitialiser l'empreinte de l'hôte » sur la connexion pour lui refaire confiance.

- Le type de clé est enregistré avec l'empreinte (`hostKeyType`). L'éditeur de connexion, l'avis de première confiance et l'erreur de non-concordance l'affichent sous la forme `ECDSA SHA256:...`, dans la notation de `ssh-keygen -l`, pour le comparer à la sortie de `ssh-keyscan` ;
- Avec un type enregistré, la connexion ne négocie que ce type de clé d'hôte. Si le type manque, est inconnu ou n'est plus proposé par le serveur, les autres types sont essayés avec une poignée de main chacun ; seule une clé dont l'empreinte correspond à l'enregistrement est acceptée, puis le type est complété ;
- Les serveurs ont généralement plusieurs clés d'hôte (ECDSA, RSA, Ed25519, etc.), on peut donc saisir directement une empreinte d'un autre type obtenue avec `ssh-keyscan` ou un autre outil ;
- La vérification de la clé d'hôte a lieu avant l'authentification : si aucune clé d'hôte du serveur ne correspond à l'enregistrement, la connexion signale que la clé d'hôte a changé, affiche le type et l'empreinte enregistrés et actuels, et n'envoie ni mot de passe ni signature ;
- « Tester la connexion » affiche l'empreinte et le type du serveur lors d'une première connexion sans rien enregistrer ; modifier une connexion conserve le type enregistré, tandis que changer l'hôte ou le port, réécrire l'empreinte à la main ou « Réinitialiser l'empreinte de l'hôte » l'effacent.

## Sessions

- Les sessions sont conservées sur le serveur. Après un rafraîchissement du navigateur ou une déconnexion, vous pouvez vous rattacher depuis la liste des sessions ; au rattachement, le tampon de sortie est d'abord rejoué, puis la sortie est diffusée en direct ;
- Plusieurs clients peuvent se rattacher simultanément à la même session, avec une saisie partagée et une sortie diffusée à tous ;
- Les sessions peuvent avoir une remarque. La liste des sessions affiche l'heure de création, l'heure de la dernière activité, la taille de la fenêtre et les octets envoyés et reçus ;
- Après un rafraîchissement de la page, les sessions toujours actives sont restaurées sous forme d'onglets, ainsi que la disposition de la vue scindée ;
- Quand aucun onglet n'est ouvert, l'espace de travail liste jusqu'à 3 sessions conservées par le serveur (cible, remarque, heure de dernière activité et autres clients rattachés) ; « Reprendre » se rattache à la session d'origine sans en créer une nouvelle, « Nouvelle session » en démarre une autre. Le menu de la ligne de connexion propose aussi « Revenir à la session ouverte », tandis que le bouton de connexion et le double-clic créent toujours une nouvelle session ;
- Avant la fermeture d'un onglet, la décision dépend des autres clients rattachés à la session et de `sessionKeepAlive` : si une durée de conservation est définie, l'onglet se ferme directement et l'avis propose « Récupérer » (valable pendant la durée de conservation, et toujours soumis au délai d'inactivité, au redémarrage et à la sortie côté distant) ; si elle vaut 0 et que cette page est le dernier client, ou si le réglage est illisible, une confirmation est demandée d'abord. Quand d'autres clients sont rattachés ou que la session est déjà terminée, l'onglet se ferme directement. En cas de fermetures successives, seul l'avis le plus récent est conservé. « Terminer la session » déconnecte tous les clients rattachés ; si la fin échoue, l'onglet reste et la raison s'affiche. Les volets en cours de reconnexion proposent « Réessayer maintenant », et le menu de l'onglet d'une session terminée affiche « Nouvelle session » ;
- Les commandes rapides indiquent « Insérer », « Envoyer + Entrée » ou « N lignes, exécutées une à une » ; les commandes rapides multilignes et les collages multilignes précisent avant l'envoi l'onglet cible et le nombre de lignes. L'onglet cible et la connexion sont notés avant la lecture du presse-papiers ou la confirmation, puis revérifiés ; si l'onglet a changé, si la connexion a été rétablie ou coupée entre-temps, rien n'est envoyé, et rien n'est renvoyé plus tard ;
- Les journaux de session ne contiennent que des métadonnées : début de la session, rattachements de clients et fin de la session, avec la destination de connexion (hôte et port pour SSH et Telnet, `local` pour le shell local), l'utilisateur connecté à l'origine de l'action et l'adresse source (l'adresse réelle du client derrière des proxys de confiance) ; l'entrée de fin ajoute la durée et le motif. Les entrées d'une même session utilisent l'ID de session comme ID de corrélation. Les commandes, la saisie, les mots de passe, le presse-papiers et le contenu de l'écran ne sont jamais journalisés. « Plus → Journaux » dans la liste des connexions ouvre les journaux de session de cette connexion ;
- Le terminal intègre la recherche (saisissez un mot-clé, Entrée pour l'occurrence suivante et Maj+Entrée pour la précédente), la copie, le collage, l'effacement de l'écran, le réglage de la taille de police, le plein écran et plusieurs thèmes de couleurs (qui suivent par défaut le thème de l'interface, ou un thème fixe).

### Paramètres

Ajustez-les dans « Paramètres » en haut à droite de la page :

| Champ | Par défaut | Description |
| --- | --- | --- |
| `allowLocalShell` | Désactivé | Autorise ou non l'ouverture du shell local |
| `maxSessions` | 20 | Nombre maximal de sessions simultanées, jusqu'à 1000. Créer une session au-delà de la limite renvoie HTTP 429 |
| `idleTimeout` | 0 | Une session se termine automatiquement après ce nombre de minutes sans entrée ni sortie ; 0 signifie aucune limite |
| `bufferSize` | 256 | Tampon de rejeu conservé par session (Ko), jusqu'à 16384 |
| `heartbeatInterval` | 30 | Intervalle de heartbeat WebSocket (secondes), jusqu'à 600 |
| `sessionKeepAlive` | 0 | Minutes pendant lesquelles une session est conservée après la déconnexion du navigateur ; 0 la termine immédiatement à la déconnexion, jusqu'à 10080 |

::: tip Astuce
Pour pouvoir vous reconnecter après une déconnexion, définissez `sessionKeepAlive` à une valeur supérieure à 0. Avec 0, la session se termine dès que le navigateur se déconnecte.
:::

## Gestionnaire de fichiers SFTP

L'icône de dossier de la barre d'outils du terminal ouvre le panneau du gestionnaire de fichiers. Les connexions SSH opèrent sur les fichiers distants via SFTP, et les connexions de shell local opèrent directement sur le système de fichiers de l'appareil qui exécute Gately. Les connexions Telnet n'ont pas de gestionnaire de fichiers. Le gestionnaire de fichiers local exige que « Autoriser le shell local » soit activé.

| Fonction | Description |
| --- | --- |
| Parcourir | Fil d'Ariane et navigation vers le dossier parent, dossiers en premier et triés par nom, avec ordre de tri modifiable ; affiche les permissions, la taille, la date de modification et le propriétaire |
| Créer | Nouveau dossier, nouveau fichier vide |
| Téléverser | Téléversement de plusieurs fichiers ; sur ordinateur, des dossiers entiers peuvent être téléversés (l'arborescence est conservée). Les fichiers du même nom sont écrasés, et le panneau affiche la progression |
| Télécharger | Téléchargement en flux avec reprise (`Range`) |
| Édition en ligne | Aperçu et enregistrement des fichiers texte ; les fichiers de plus de 1 Mo ou binaires ne peuvent pas être prévisualisés ; si l'enregistrement échoue, le texte, le curseur et la position de défilement sont conservés, et avant de changer de route, de fermer le panneau ou d'ouvrir un autre fichier, une question demande s'il faut abandonner les modifications |
| Renommer, copier, coller | Lors d'une copie dans le même dossier, le fichier est renommé automatiquement en `name copy.ext`, `name copy 2.ext` |
| Supprimer | Suppression par lot avec sélection multiple ; les dossiers sont supprimés récursivement ; le répertoire racine est protégé |
| Compresser et extraire | Compression en `zip` ou `tar.gz` ; extraction de `zip`, `tar`, `tar.gz` et `tgz` ; le contenu de l'archive (jusqu'à 10000 entrées) peut être prévisualisé avant l'extraction. La compression et l'extraction sont réalisées par Gately lui-même, aucune commande n'a donc besoin d'être installée sur l'hôte distant |
| Modifier les permissions | Permissions octales (0 à 7777), avec une option récursive pour les dossiers |
| Accès rapide | Enregistrez les dossiers fréquemment utilisés pour chaque connexion et accédez-y en un clic |
| Copier le chemin, insérer dans le terminal | « Copier le chemin complet » dans le menu du fichier ; quand le terminal actif est connecté au même hôte, « Insérer dans le terminal » est aussi proposé : il affiche d'abord le chemin entouré de guillemets selon les règles du shell, puis le saisit dans le terminal sans appuyer sur Entrée ; les chemins contenant des caractères de contrôle comme des retours à la ligne ne peuvent être que copiés |

Lors de l'extraction, une archive contenant une entrée avec `..` est rejetée dans son ensemble pour éviter la traversée de répertoires, les entrées de liens symboliques et de liens physiques sont ignorées, et seuls les bits rwx des permissions de fichier sont conservés. Sur mobile, le panneau propose un mode de sélection multiple et une feuille d'actions.

Chaque lot d'envoi fixe à sa création la connexion, le dossier cible et la liste des fichiers, puis envoie les fichiers un par un. Le panneau affiche « Envoi vers 〈hôte〉 · 〈dossier〉 · 3/8 » et les erreurs de chaque fichier ; on peut relancer un fichier ou seulement les échecs, arrêter les fichiers en attente ou interrompre le fichier en cours (un fichier incomplet peut rester, et le dossier est relu après l'interruption pour vérification). Fermer le panneau ou ouvrir les fichiers d'un autre hôte n'affecte pas les envois en cours ; panneau fermé, une pastille indique la cible et la progression, et un clic ramène à l'hôte concerné. Quitter la page pendant un envoi demande d'abord confirmation. Le panneau du gestionnaire de fichiers n'est chargé qu'à sa première ouverture.

## Raccourcis

La liste déroulante « Raccourcis » affiche les raccourcis globaux ; un clic en envoie un au terminal courant. Chaque raccourci possède un `name`, une `command` et `sendEnter` (appuyer ou non automatiquement sur Entrée après l'envoi). Ajoutez, modifiez et supprimez des raccourcis via « Gérer les raccourcis » en bas de la liste déroulante.

## Vue scindée

Le menu « Scinder » de la barre d'outils propose les dispositions côte à côte, empilée et en grille, avec jusqu'à 4 panneaux à la fois. Une fois la vue scindée activée, toute connexion que vous ouvrez rejoint automatiquement la vue, et vous pouvez aussi cliquer sur un autre onglet pour l'ajouter. La barre de titre d'un panneau permet de retirer une session de la vue scindée. La disposition est stockée sur le serveur et restaurée après un rafraîchissement de la page. Sur les écrans étroits, la vue scindée est désactivée automatiquement, et la disposition enregistrée n'est pas supprimée.

## Prise en charge du mobile

- Sur les écrans étroits, la liste des connexions et le terminal sont des vues distinctes, et le bouton retour en haut à gauche de la vue du terminal ramène à la liste ; l'en-tête de la vue du terminal comprend le retour, le nom et le numéro de la session courante, les fichiers et « Plus » ; toucher le nom de la session ouvre une liste de sessions avec recherche, où changer et fermer sont des boutons distincts ; la recherche dans la sortie du terminal est le premier élément de « Plus ». L'en-tête de la page ne garde que « Ajouter une connexion », les sessions, commandes rapides et réglages se trouvent sous « Plus » ;
- La zone du terminal suit le viewport visuel et se réduit lorsque le clavier virtuel apparaît ;
- La barre de touches virtuelles tient sur une seule ligne que l'on fait défiler latéralement. Elle fournit `Esc`, `Tab`, `Ctrl`, `Alt` (persistantes), les flèches (maintenir pour répéter), les symboles courants et un accès aux raccourcis, avec un bouton clavier fixé à droite qui affiche ou masque le clavier. Par défaut, la barre apparaît et disparaît avec le clavier virtuel ; clavier fermé, un bouton flottant en bas à droite le rouvre. Pour utiliser les flèches, la pagination et d'autres touches sans clavier, activez **Toujours afficher la barre de touches** dans le menu **Plus**.
- Copier-coller : maintenez un doigt appuyé sur le terminal pour passer en mode sélection. Le mot sous le doigt est sélectionné ; ajustez la sélection avec les poignées du système, faites défiler l’historique puis touchez **Copier** en haut, ou utilisez **Tout sélectionner** et **Coller**. Les longues lignes coupées par le retour automatique sont copiées sur une seule ligne. **Sélectionner et copier** dans le menu **Plus** passe en mode sélection avec l’écran actuel sélectionné. Une touche Coller est fixée à droite de la barre de touches : en HTTPS elle lit directement le presse-papiers du système ; en HTTP, ou si le navigateur refuse, elle ouvre un panneau où vous pouvez coller à la main ou envoyer d’un geste un élément de **Copiés récemment** (conservés uniquement dans l’onglet actuel du navigateur, 10 au maximum ; **Historique du presse-papiers** dans le menu **Plus** l’ouvre aussi). Coller plusieurs lignes alors que le programme distant n’a pas activé le collage entre crochets demande d’abord une confirmation, pour qu’aucune ligne ne soit exécutée par accident comme une commande. Quand le clavier virtuel est ouvert, le panneau de collage se place juste au-dessus du clavier et défile en interne si le contenu est long. Sur Android, avec Gboard et les claviers similaires, chaque caractère tapé rapidement n'est envoyé qu'une fois ; les saisies composées comme le pinyin ne sont pas concernées.

## Sécurité

Un terminal équivaut à exécuter des commandes arbitraires sur l'hôte cible ; Gately applique donc ces restrictions par défaut :

- **Le shell local est désactivé par défaut** et doit être activé explicitement dans les paramètres ;
- **Shell local dans le conteneur** : en déploiement Docker, le shell local s'exécute dans le conteneur de Gately ; arrêter ou recréer ce conteneur depuis ce shell s'interrompt en cours de route et laisse une opération à moitié faite. Pour mettre à jour Gately, utilisez l'action de mise à jour de la liste des conteneurs de la [gestion de Docker](/fr/docs/modules/docker#conteneurs) ;
- **Confirmation du contrat** : la première fois que vous activez le shell local, créez une session, vous rattachez à une session ou utilisez le gestionnaire de fichiers, un contrat d'utilisation s'affiche et vous devez le cocher pour continuer ;
- **Authentification à deux facteurs (2FA)** : après avoir lié une application d'authentification TOTP en scannant le QR code dans les paramètres de sécurité, les actions ci-dessus exigent un code à 6 chiffres. Une fois vérifié, le jeton de connexion courant n'a pas besoin d'être vérifié à nouveau pendant 30 minutes ; après 5 codes erronés consécutifs, ce jeton de connexion est verrouillé pendant 1 minute ;
- Les mots de passe de connexion, clés privées et mots de passe de proxy sont masqués dans les sorties de l'API.

::: warning Attention
Avant d'activer le shell local, activez l'authentification à deux facteurs pour l'interface d'administration, et associez-la à un « accès limité au réseau local » ou à un VPN.
:::

## API

Consultez l'[API du Terminal Web](/fr/docs/reference/webterminal-api) pour la référence complète de l'API.
