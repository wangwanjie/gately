# Redirection de ports

Redirigez un port sur lequel Gately écoute vers un autre appareil ou service.

## Fonctions

- TCP et UDP ;
- IPv4 et IPv6, avec redirection entre v4 et v6 ;
- Plages de ports et ports multiples ;
- Cibles multiples avec basculement ;
- Limites de connexions ;
- Statistiques de trafic et journaux d'exécution ;
- Envoi du protocole PROXY (v1 / v2) à la cible, pour transmettre l'adresse réelle du client en aval ;
- Contrôle d'accès par IP source (liste d'autorisation / de blocage), pouvant utiliser les listes d'IP abonnées des Services Web ;
- Pour que plusieurs services partagent un même port comme le 443 selon le domaine ou le protocole, utilisez le [Routage par protocole](/fr/docs/modules/protoroute).

## Protocole PROXY

La redirection de ports ne fait que relayer le TCP : par défaut, le service en aval ne voit que l'adresse de Gately. Si vous réglez « Protocole PROXY » sur v1 ou v2 dans une règle, Gately envoie d'abord un en-tête PROXY après s'être connecté à la cible ; le service en aval obtient alors l'adresse réelle du client pour ses journaux, sa limitation de débit et son contrôle d'accès.

La cible doit activer l'option de réception correspondante, sinon la connexion sera refusée. Par exemple :

- haproxy : `bind 192.168.1.8:4434 accept-proxy` ;
- nginx : `listen 4435 ssl proxy_protocol;` ;
- Service Web Gately : activez « Accepter le protocole PROXY » sur l'écouteur et ajoutez la source aux sources PROXY de confiance.

Cette option ne concerne que le TCP ; la redirection UDP n'est pas affectée.

## Se connecter aux cibles via un proxy {#upstream-proxy}

Lorsqu'une cible n'est joignable que via un proxy, saisissez l'adresse du proxy dans le champ « Se connecter aux cibles via un proxy » de la règle : adresses `http://`, `https://` et `socks5://` (`socks5h://`), avec `utilisateur:mot de passe@` en option ; laissez vide pour une connexion directe ; saisissez `update` pour utiliser le proxy de mise à jour des Paramètres. Les proxys HTTP et HTTPS utilisent un tunnel CONNECT et le proxy résout les noms de domaine. Le mot de passe de l'adresse du proxy est masqué dans l'interface et l'API ; renvoyer le masque tel quel conserve le mot de passe enregistré.

L'option ne concerne que TCP ; la redirection UDP se connecte toujours directement à la cible. Si le proxy est injoignable ou refuse la connexion, la connexion du visiteur est fermée et la raison est consignée dans le journal.

## Contrôle d'accès par IP source

Chaque règle peut utiliser une liste d'autorisation ou de blocage qui décide d'après l'IP source si le trafic est relayé. La liste se compose d'IP / sous-réseaux saisis à la main et des listes d'IP abonnées des Services Web ; correspondre à l'une d'elles revient à figurer dans la liste. Les listes abonnées sont téléchargées périodiquement par le module Services Web, une actualisation s'applique immédiatement et une liste compte comme vide jusqu'à son premier téléchargement réussi. Chaque règle peut aussi avoir une **Liste de refus prioritaire** (`ipDenyList` / `ipDenySets`) qui fonctionne indépendamment du mode liste d'autorisation ou de blocage : une source qui correspond est toujours refusée, avant les deux listes, et une adresse également présente dans la liste d'autorisation est refusée aussi. Elle accepte des IP ou sous-réseaux saisis à la main et des listes abonnées, pour un refus prioritaire, par exemple abonné à un flux d'IP malveillantes tout en n'admettant que vos propres sous-réseaux.

- La vérification a lieu avant la connexion à la cible : une connexion TCP qui échoue est fermée, et UDP est vérifié par paquet : les paquets qui échouent sont abandonnés et les paquets envoyés par les clients dans les sessions existantes suivent immédiatement la liste modifiée ;
- Les bannissements de la Prévention des intrusions passent en premier : une adresse bannie est refusée même dans un sous-réseau autorisé ;
- Modifier la liste n'interrompt pas l'écoute et les connexions TCP établies ne sont pas affectées ;
- La carte de la règle affiche le nombre de refus depuis le démarrage de Gately (connexions en TCP, paquets en UDP), et le niveau débogage du journal consigne chaque refus ;
- Si un proxy inverse ou un autre relais se trouve devant la règle, la source vue par Gately est son adresse ;
- Vous pouvez aussi choisir une règle de Port Knocking comme « Exiger un knock » : l'adresse source doit d'abord frapper avec succès via fwknop pour pouvoir établir de nouvelles connexions pendant la durée d'accès ; combiné à une liste, les deux conditions doivent être remplies ; aucun privilège de pare-feu n'est nécessaire, voir [Port Knocking](/fr/docs/modules/knock#gately-entries).

Lors d'une importation depuis Lucky, le mode sécurisé de la règle est aussi converti : le mode liste d'autorisation reprend les IP / sous-réseaux de la « liste blanche » du filtre IP de Lucky, le mode liste de blocage reprend la « liste noire » et la « liste noire globale ». Envoyez `lucky_ipfilter.lkcf` (ou une sauvegarde complète) dans la même importation ; les entrées de base IP, d'enregistrement automatique ou de plage d'adresses ne peuvent pas être importées, le résultat le signale. Si le mode sécurisé est désactivé, aucune liste n'est définie ; s'il désigne une règle de filtre IP personnalisée, son action décide : accepter devient une liste d'autorisation, refuser une liste de blocage (fusionnée elle aussi avec la liste noire globale).

## Scénarios typiques

- Exposer les ports des services d'un NAS via un point d'entrée unique ;
- Faire le pont entre le trafic IPv6 et IPv4 ;
- Configurer un backend principal et un backend de secours pour un même service.

Quand la liste des règles est vide, vous pouvez partir d'un cas courant : « SSH vers un NAS », « Bureau à distance Windows » ou « Page d'administration web d'un appareil », qui ouvrent chacun un formulaire de règle prérempli.

## Ouvrir le port dans le pare-feu {#auto-firewall}

Avec « Ouvrir le port dans le pare-feu » activé, Gately autorise dans le pare-feu de cet hôte uniquement les ports sur lesquels la règle écoute : les ports consécutifs sont regroupés en une seule règle, TCP / UDP et IPv4 / IPv6 suivent les protocoles de la règle et, avec une adresse d’écoute renseignée, seules les connexions vers cette adresse sont autorisées. La règle est retirée quand elle est désactivée ou supprimée. Voir [Services Web · Ouvrir le port dans le pare-feu](/fr/docs/modules/web#auto-firewall) pour les cas d’usage, les pare-feu pris en charge et l’autorisation à la main.

## Conseil de déploiement

La redirection de ports écoute directement sur les ports de l'hôte. Pour un déploiement Docker, `--network host` est recommandé.

## Groupes et tri

Vous pouvez attribuer un « Groupe » (64 caractères au plus) à les règles. La liste affiche les groupes sous forme de sections repliables : les groupes apparaissent dans l’ordre de leur première occurrence, les règles sans groupe viennent en dernier, et l’état replié est conservé dans le navigateur. La zone de recherche en haut de la page filtre par nom, groupe, port d’écoute ou cible.

Cliquez sur « Trier » pour passer en mode tri. Les flèches déplacent les règles vers le haut ou le bas, ou des groupes entiers. Cochez-en plusieurs et faites glisser l’un d’eux pour les déplacer ensemble ; déposés sur un élément ou l’en-tête d’un autre groupe, ils rejoignent ce groupe. La barre d’outils place d’un coup les éléments cochés dans un groupe, ou les retire de leur groupe si le nom est laissé vide. L’ordre et les groupes n’affectent que la liste, et les modifier signifie que le transfert n’est pas redémarré et les connexions ouvertes sont conservées.

Survolez l’en-tête d’un groupe et cliquez sur le crayon pour le renommer : tous ses éléments passent sous le nouveau nom et gardent leur position et leur ordre. Un nom déjà utilisé fusionne les deux groupes après confirmation.

## Limites de connexions et connexions vides

En plus des « Connexions max. », chaque port TCP limite les connexions simultanées d'une même source (une adresse IPv4 ou un /64 IPv6) : par défaut la moitié des connexions max. (128 pour la valeur par défaut de 256) ; indiquez « Connexions max. par source » dans une règle ou changez la valeur par défaut dans les réglages globaux. Les adresses de bouclage et privées ne sont pas limitées. Les connexions au-delà sont fermées aussitôt, et le journal le note au plus une fois toutes les 10 secondes. Si un relais public ou un proxy frontal fait apparaître tous les visiteurs comme une même source, ajoutez son adresse (IP ou CIDR) à « Sources sans limite par source » dans les paramètres globaux.

Une connexion TCP sur laquelle aucun côté n'envoie de données dans le « Délai des premières données » (réglage global, 60 secondes par défaut) est fermée, ce qui libère les places occupées par des connexions vides ; les protocoles où le serveur parle en premier (SSH, FTP, MySQL) comme ceux où le client parle en premier (HTTP, TLS) échangent des données tout de suite et ne sont pas concernés. Augmentez la valeur (jusqu'à 3600 secondes) pour les protocoles où les deux côtés restent longtemps silencieux après la connexion.
