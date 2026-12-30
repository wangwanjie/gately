# Prévention d'intrusion

Prévention d'intrusion à la fail2ban : Gately repère les attaques par force brute dans les journaux, pose des pièges sur les ports inutilisés, compte les scans de ports, ajoute les IP malveillantes à une liste de bannissement et la synchronise avec le pare-feu du système (nftables / iptables + ipset), qui rejette tout leur trafic dans le noyau.

## Fonctionnalités

- **Règles de journaux** : lisent des fichiers journaux, le journal systemd, la sortie d'une commande (comme `logread -f` sur OpenWrt) ou les journaux d'un conteneur Docker, repèrent les échecs avec des expressions régulières et bannissent l'IP qui atteint le nombre d'échecs dans la fenêtre de temps. Des modèles sont fournis pour SSH, Dropbear, Nginx, Vaultwarden, Home Assistant, Proxmox VE et d'autres, et l'éditeur permet de coller des lignes d'exemple pour tester les filtres ;
- **Événements Gately** : les échecs de connexion à la console, les blocages du WAF, les knocks refusés du [Port Knocking](/fr/docs/modules/knock) et les échecs de connexion à WebDAV / FTP / SMB peuvent aussi alimenter une règle, sans expression régulière ;
- **Sondage de chemins web** : compte directement les requêtes traitées par le service web par écouteur, chemin et code d’état, sans lire de journal ; les sources qui demandent des chemins leurres comme `/.env` ou `/.git`, ou qui scannent sans cesse des domaines inconnus, sont bannies ;
- **Échecs de handshake TLS** : compte les échecs de handshake sur les écouteurs HTTPS du service web par type d'échec (coupure en plein handshake, réinitialisation, délai dépassé, pas du TLS ou erreur de protocole, non négociable, domaine inconnu, etc.), écouteur et nombre de fois ; bloque les scans qui coupent pendant le handshake sans jamais envoyer de requête HTTP ;
- **Ports leurres** : placez des leurres sur des ports que l'hôte n'utilise pas (23, 135, 1433, 3389, 5900, 6379, etc. par défaut) ; la source est bannie dès que sa connexion termine la poignée de main TCP ;
- **Détection de scan de ports** : une source dont les connexions abouties vers des ports fermés dépassent le seuil en une minute est bannie ;
- **Seules les poignées de main terminées comptent** : les règles du noyau ne bannissent jamais sur un SYN (son adresse source peut être usurpée) ; elles redirigent vers Gately les connexions aux ports leurres et les connexions suivantes des sources qui ont dépassé le seuil, et Gately ne les compte qu'une fois la poignée de main terminée, si bien qu'une adresse usurpée ne peut faire bannir personne ; les scans qui n'envoient que des SYN (comme masscan) voient ces ports ouverts mais ne sont pas bannis ; le motif du bannissement, le journal et la notification indiquent les ports touchés ;
- **Une seule liste de bannissement** : les bannissements manuels (réseaux CIDR et bannissements permanents compris) et ceux déclenchés par les échecs d'authentification du service web sont gérés ici. Un bannissement manuel ne peut pas couvrir les adresses de bouclage, car toutes les connexions relayées par cette machine apparaissent avec cette adresse. Les bannissements sont enregistrés et restaurés après un redémarrage ou une mise à niveau. Un bannissement manuel est permanent sauf autre choix et dure jusqu'au débannissement manuel ; avec « Par défaut » (durée par défaut des paramètres, 1 heure au départ) ou une durée personnalisée, il est levé automatiquement ;
- **Taille limitée et exemption à la connexion** : la liste des bannissements compte au plus 32768 entrées ; pleine, un nouveau bannissement automatique évince d'abord une entrée expirée, puis le plus ancien bannissement temporaire automatique, jamais les bannissements permanents ou manuels ; une adresse qui se connecte avec succès à la console d'administration est exemptée pendant 24 heures des bannissements liés aux ports leurres et à la détection de scan de ports (IPv6 par son /64) ; les règles de journaux, le sondage de chemins web, les échecs de handshake TLS, les échecs de frappe, les échecs de connexion au service de fichiers et les bannissements manuels restent appliqués ;
- **Bannissements progressifs** : si une adresse est de nouveau bannie dans les 30 jours, la durée double jusqu'à un maximum ;
- **Liste blanche** : les adresses du LAN, de bouclage, de 100.64.0.0/10 (Tailscale) et les réseaux IPv6 /64 des interfaces de cet hôte sont ignorés par défaut (les bannissements portent sur le /64, ce qui évite de bannir avec le fautif les appareils du LAN en IPv6 publique), et vous pouvez ajouter des IP, des réseaux ou des noms de domaine (64 au maximum). Si votre IP publique change, indiquez un domaine DDNS : il est résolu chaque minute, l'adresse actuelle est autorisée et tout bannissement automatique la visant est levé ; si la résolution échoue, les adresses précédentes sont conservées 24 heures au plus. Quiconque peut modifier cet enregistrement DNS peut modifier la liste blanche, et un domaine derrière un CDN autorise les nœuds du CDN : n'indiquez que des domaines que vous contrôlez et qui pointent directement vers votre connexion. Une seule adresse IPv6 en liste blanche protège tout son /64.

## Portée des bannissements

| Environnement | Effet d'un bannissement | Ports pièges | Détection de scan |
| --- | --- | --- | --- |
| Linux (root ou `CAP_NET_ADMIN`, nftables installé) | Tout le trafic est rejeté dans le noyau, y compris SSH, les autres programmes et le trafic transféré vers les conteneurs Docker et les appareils du LAN | Redirigé par le noyau vers Gately, banni une fois la poignée de main terminée (Linux 5.2 ou plus requis ; sur les noyaux plus anciens Gately écoute lui-même) | Disponible (Linux 5.2 ou plus requis) |
| Docker (réseau host + `cap_add: NET_ADMIN`) | Comme ci-dessus, les règles sont écrites sur l'hôte | Idem | Disponible |
| Paquet fnOS, OpenWrt 22.03 et versions ultérieures | Comme ci-dessus (exécution en root, nftables inclus) | Idem | Disponible |
| Synology DSM et autres Linux dont le noyau n'a pas nf_tables (Docker en réseau host + `NET_ADMIN` ; une installation directe demande ipset et iptables legacy) | Comme ci-dessus, avec la table mangle d'iptables et ipset | Comme ci-dessus | Disponible (seuil plafonné à 255 par minute) |
| Autres cas (Windows, macOS, FreeBSD, Linux sans nftables ni iptables (legacy) avec ipset, ou sans autorisation) | Uniquement les services de Gately : redirection de ports, service web, STUN, WebDAV, FTP, SMB, connexions frps et console d'administration | Gately écoute lui-même, ne repère que les connexions qui terminent la poignée de main | Indisponible |

Le haut de la page affiche l'état de la synchronisation du pare-feu et, si elle est indisponible, la raison et la marche à suivre.

## Règles du pare-feu

Avec « Synchroniser avec le pare-feu » activé, Gately crée sa propre table `inet gately` dans nftables et ne touche pas aux règles du système (fw4, Docker, ufw, etc.) :

- La chaîne `prerouting` (priorité -190, après le suivi de connexion et avant le NAT de destination) rejette les paquets venant des adresses bannies, qu'ils soient destinés à cet hôte ou redirigés vers un conteneur ou un appareil du LAN. Les réponses aux connexions que cet hôte ouvre lui-même (DNS, miroirs de paquets, etc.) passent toujours, même si l'autre extrémité est bannie. En IPv6, le bannissement porte sur le /64 ;
- la chaîne `redir` (nat, priorité -90, après la traduction de destination de Docker, des redirections de ports OpenWrt, etc.) ne regarde que les nouvelles connexions TCP vers l'hôte et ignore les adresses de la liste blanche : les connexions aux ports leurres et, pendant 10 minutes, celles des sources suspectes qui ont dépassé en une minute le seuil de connexions vers des ports fermés (la première fois en mode IPv6 strict) sont redirigées vers des écoutes de Gately sur des ports aléatoires et ne comptent qu'une fois la poignée de main terminée ; les ensembles de comptage et de sources suspectes comme `meter4` / `sus4` contiennent au plus 65536 éléments chacun, tout comme les ensembles de bannissement `ban4` / `ban6` ;
- Toute la table est supprimée quand la synchronisation est désactivée ou que Gately s'arrête. Si un autre programme la supprime, Gately la réécrit en moins de 10 secondes.

Quand le noyau n'a pas nf_tables (Synology DSM par exemple), Gately utilise iptables (legacy) et ipset, là encore sans toucher aux règles existantes : la première règle de `PREROUTING` de la table mangle saute vers la chaîne propre `GATELY_PRE`, qui joue le rôle de la chaîne `pre` ; les adresses bannies isolées vont dans les ensembles ipset `gately_ban4` / `gately_ban6` (IPv6 par /64, au plus 65536 chacun), et les plages et bannissements permanents deviennent des règles de la chaîne `GATELY_DENY` ; la fin de `PREROUTING` de la table nat saute vers `GATELY_NAT`, qui joue le rôle de la chaîne `redir`, avec les sources suspectes dans `gately_sus4` / `gately_sus6`. Si des programmes comme le pare-feu Synology insèrent leurs règles devant, le saut est remis en tête en 10 secondes ; les chaînes effacées sont réécrites automatiquement. La détection de scans compte avec le module recent, et les seuils au-delà de 255 par minute sont traités comme 255. Les chaînes et ensembles que les anciennes versions gardaient dans `INPUT` de la table mangle sont nettoyés à l'écriture des règles après la mise à jour.

Quand le noyau ne sait pas rediriger (nftables exige le nat de la famille inet de Linux 5.2, iptables la cible `REDIRECT` de la table nat), Gately n'écrit aucune règle de redirection et le signale dans le journal et sur la page : Gately écoute lui-même sur les ports leurres (64 au plus), la détection de scans est indisponible et les autres bannissements fonctionnent normalement ; chaque réécriture des règles réessaie.

« Voir les règles » sur la page affiche l'ensemble des règles en place.

::: tip Docker
Utilisez `network_mode: host` et accordez `NET_ADMIN` pour que les règles soient écrites sur l'hôte :

```yaml
    network_mode: host
    cap_add:
      - NET_ADMIN
```

Sans cela, les bannissements s'appliquent toujours aux services de Gately. Pour lire les journaux de l'hôte, montez le répertoire des journaux dans le conteneur, par exemple `- /var/log:/var/log/host:ro`, et indiquez `/var/log/host/auth.log` dans la règle. La source « journal systemd » n'est pas disponible dans un conteneur.

L'image utilise nftables 1.1.1 par défaut : les tables qu'elle écrit restent lisibles par la version 1.0.6 fournie par des hôtes comme Debian 12 et fnOS. Lorsque le nft de l'hôte est en version 1.1.2 ou ultérieure et a créé des ensembles (par exemple le backend nftables de Docker 29 ou Debian 13), 1.1.1 plante en lisant ces ensembles ; Gately le détecte, passe au nftables 1.1.5 fourni dans l'image (`/usr/lib/gately/nft/nft`) et consigne ce changement une fois dans le journal.
:::

## Règles de journaux

| Source | À indiquer | Remarques |
| --- | --- | --- |
| Fichier journal | Chemins de fichiers, un par ligne | Lit les nouvelles lignes depuis la fin du fichier et suit la rotation (renommage ou troncature) |
| Journal systemd | Unités de service comme `ssh.service` | Lu via `journalctl -f` |
| Sortie de commande | Une commande comme `logread -f` | Relancée si elle s'arrête |
| Conteneur Docker | Nom du conteneur | Lu via la connexion Docker du module Docker |
| Événement Gately | Échec de connexion / blocage WAF / knock refusé / échec de connexion aux services de fichiers | Les événements contiennent l'IP source ; laissez les filtres et exclusions vides pour tout compter, ou indiquez un mot-clé ou `champ=mot-clé` par ligne (ex. `service=FTP`, `host=example.com`, `path=/api/login`), jusqu'à 50 lignes et 200 caractères par ligne |
| Sondage de chemins web | Écouteurs (facultatif) et règles de chemin | Compte les requêtes du service web, voir plus bas |
| Échecs de handshake TLS | Écouteurs (facultatif) et types d'échec | Compte les échecs de handshake sur les écouteurs HTTPS du service web, voir ci-dessous |

Les filtres sont des expressions régulières Go (syntaxe RE2), une par ligne, où `<HOST>` représente l'adresse source, par exemple :

```
Failed password for (?:invalid user )?\S* ?from <HOST>
```

Les lignes correspondant à une « Exclusion » ne sont pas comptées. La fenêtre de temps, le nombre d'échecs et la durée du bannissement se règlent par règle ; la durée peut être celle par défaut, personnalisée ou permanente. Avec le « Mode observation » activé, atteindre le seuil journalise un avertissement sans bannir l'IP ni incrémenter le compteur de bannissements ; chaque source n'est journalisée qu'une fois par fenêtre (au moins 60 s), idéal pour tester de nouvelles règles.

Champs disponibles dans `champ=mot-clé` : `host`, `path`, `reason` pour les blocages WAF ; `reason`, `via` et `identity` pour les knocks refusés ; `service` (`WebDAV`, `FTP`, `SMB`) et `user` pour les échecs de connexion aux services de fichiers. Les échecs de connexion à l'administration n'ont pas de champ : saisissez un mot-clé. Un mot-clé seul est comparé à la raison, au chemin de la requête ou au texte du message. La casse est ignorée.

La source d'événements Gately propose le modèle « Échecs de connexion aux services de fichiers » (préréglage `gately-files`). Les échecs de connexion à WebDAV, FTP et SMB, ainsi que les tentatives refusées après trop d'échecs, sont comptés par IP source ; par défaut, 10 en 10 minutes bannissent la source, avec la durée de bannissement par défaut. Une source n'est comptée qu'une fois toutes les 5 secondes au plus : un client qui envoie plusieurs requêtes ou réessaie avec un mauvais mot de passe compte une seule fois. L'adresse source provient de la connexion TCP (WebDAV n'utilise les en-têtes transmis que si un proxy de confiance est configuré). Les requêtes sans identifiants ne sont pas comptées (WebDAV qui attend le défi 401, sonde anonyme de l'Explorateur Windows sur SMB).

## Sondage de chemins web

Avec la source « Sondage de chemins web », la règle compte directement les requêtes traitées par le service web, sans lire de journal :

- **Écouteurs** : un ou plusieurs ; vide pour tous ;
- **Chemins** : un par ligne ; vide pour tous. `*` correspond à n’importe quels caractères (y compris `/`), le chemin entier doit correspondre, sans tenir compte de la casse. Par exemple `*/.env` correspond à `/.env` et `/api/.env`. Les lignes commençant par `~` sont des expressions régulières Go. Des variantes comme `//.env` ou `/a/../.env` correspondent aussi via le chemin normalisé ;
- **Chemins exclus** : même syntaxe ; les requêtes correspondantes ne sont pas comptées ;
- **Ce qui compte** : par défaut seuls 404 et 444 (contenu inexistant, ou connexion fermée par un site « Fermer la connexion ») ; les requêtes vers des pages existantes ne comptent pas. Avec « Tout code d’état », chaque réponse compte, ce qui convient aux chemins leurres, car les applications monopage renvoient 200 pour n’importe quel chemin. « Tout code d’état » exige des règles de chemin ou « Domaines inconnus uniquement », sinon l’enregistrement est refusé ;
- **Refus du contrôle d’accès** : quand En cas de refus d’un site vaut Fermer la connexion, les requêtes rejetées par un bannissement, le contrôle d’accès IP ou le filtre par pays comptent comme 403 sur les sites ordinaires, pour ne pas bannir les visiteurs légitimes hors liste, et comme 444 sur le site par défaut, comme un site par défaut « Fermer la connexion » ; un site par défaut en proxy inverse avec liste d’autorisation pour vos IP continue donc de compter les scans de domaines inconnus ;
- **Domaines inconnus uniquement** : ne compte que les requêtes dont le domaine ne correspond à aucun site, c’est-à-dire traitées par le site par défaut ou, à défaut, répondues par 404 par l’écouteur.

Trois modèles sont fournis :

| Modèle | Condition | Remarques |
| --- | --- | --- |
| Chemins leurres web | `/.env`, `/.git`, `wp-login.php`, `phpinfo.php`, `phpmyadmin` et d’autres, tout code d’état, 1 fois | Bannit 1 jour. Si un site exécute réellement WordPress, phpMyAdmin ou autre, supprimez d’abord les lignes correspondantes |
| Scans de domaines inconnus | Domaines inconnus uniquement, 5 fois en 1 minute | Bannit 1 jour. À associer à un site par défaut « Fermer la connexion » : le scanner est banni après quelques 444 et, avec la synchronisation du pare-feu, les connexions suivantes sont rejetées |
| Sondage web 404 | Tous les chemins, 10 fois en 1 minute | Les chemins que les navigateurs demandent d’eux-mêmes, comme favicon, robots.txt et les fichiers `.map`, sont exclus. Les 404 renvoyés par les backends proxifiés comptent aussi : des miniatures de galerie manquantes ou une application qui interroge un point d’accès absent peuvent la déclencher ; consultez le journal d’accès avant de l’activer et augmentez le nombre ou ajoutez des chemins exclus si besoin |

« Bannir les sondages » sur la carte d’un écouteur du service web ouvre cette page avec cet écouteur sélectionné et le modèle de leurres appliqué ; la règle est stockée et appliquée par la protection contre les intrusions. En modifiant une règle, vous pouvez coller des chemins de requête pour tester les règles de chemin.

Lorsqu'un site active « Faire confiance aux utilisateurs connectés » (voir [Service web](./web)), les requêtes des visiteurs authentifiés par l'authentification Gately de ce site ne sont pas comptées par le sondage de chemins. Les requêtes vers des domaines inconnus traitées par le site par défaut et les visiteurs non connectés sont toujours comptés ; les autres règles, comme les scans de ports, les ports leurres et les échecs de connexion, ne sont pas affectées.

Quand un site externe d'un Gately à deux niveaux active « Faire confiance au marqueur d'authentification du backend », les requêtes des utilisateurs confirmés comme connectés par l'instance interne ne sont pas non plus comptées par le sondage de chemins sur l'instance externe.

::: warning Portée du bannissement
Quel que soit l’écouteur déclencheur, le bannissement entre dans la même liste et s’applique à tous les écouteurs, sites et autres services de Gately ; avec la synchronisation du pare-feu, le pare-feu du système rejette aussi tout le trafic de cette adresse.
:::

L’adresse source est la même que dans le journal d’accès : elle est restaurée par le protocole PROXY et, pour les sites derrière un CDN, par l’[IP réelle du visiteur](/fr/docs/modules/web#real-ip) du service Web (proxys de confiance et en-tête d’IP réelle). Si un CDN est utilisé sans proxys de confiance configurés, c’est le nœud du CDN qui serait banni : sur ces écouteurs, configurez d’abord les proxys de confiance avant d’activer le sondage de chemins. Si Gately est derrière un autre proxy inverse sur la même machine, la source est une adresse de bouclage : avec « Ignorer les adresses du LAN », elle n’est jamais bannie, et la règle reste sans effet.

## Échecs de handshake TLS

Avec la source « Échecs de handshake TLS », la règle compte les échecs de handshake TLS sur les écouteurs HTTPS du service web. Les sondes qui coupent pendant le handshake n'envoient jamais de requête HTTP : la « Détection de chemins web » ne les voit pas, cette source s'en charge :

- **Écouteurs** : un ou plusieurs ; vide signifie tous.
- **Types d'échec** : au moins un ; seuls les types cochés sont comptés :

| Type | Signification |
| --- | --- |
| Coupure en plein handshake (EOF) | Le pair se connecte puis ferme, ou coupe en plein handshake. Fréquent dans les scans de ports ; les préconnexions du navigateur aussi |
| Connexion réinitialisée | Le pair a réinitialisé la connexion (connection reset, broken pipe) |
| Délai de handshake dépassé | Le pair se connecte mais ne termine jamais le handshake |
| Pas du TLS / erreur de protocole | Le pair envoie du HTTP en clair, du SSLv2, du charabia ou une version de protocole trop ancienne. Un navigateur normal ne le fait jamais |
| Paramètres non négociables | Aucune suite de chiffrement, échange de clés, courbe ou protocole d'application en commun |
| Domaine inconnu (sans certificat) | Le domaine demandé n'appartient à aucun site. Un site dont le domaine est renseigné mais sans certificat est un problème de configuration et n'est pas compté |
| Client interrompu (alerte TLS) | Le pair interrompt avec une alerte TLS, par ex. il ne fait pas confiance au certificat. Souvent sa propre configuration ; déconseillé pour bannir |
| Autre | Échecs qui ne correspondent à aucun type ci-dessus |

Chaque échec de handshake est compté, sans être limité par la réduction du journal. L'adresse source est déjà restaurée via le protocole PROXY ; pendant la négociation il n'y a pas encore d'en-têtes de requête, donc les adresses figurant dans les « proxys de confiance » du service Web (nœuds de récupération d'origine du CDN) ne sont pas comptées, afin d'éviter qu'un tiers provoque des échecs de handshake via un CDN pour faire bannir ces nœuds ; les adresses de la liste d'autorisation ne sont pas comptées et les adresses déjà bannies n'accumulent plus. Dans l'éditeur de règle, collez un motif d'échec (le motif en anglais après « Échec du handshake TLS » dans le journal) pour voir dans quel type il tombe.

Deux modèles sont fournis :

| Modèle | Condition | Remarques |
| --- | --- | --- |
| Handshake TLS anormal | Pas du TLS / erreur de protocole, non négociable, 5 fois en 1 minute | Bannit 1 jour. Un navigateur normal ne provoque jamais ces échecs |
| Handshake TLS interrompu | Coupure, réinitialisation, délai dépassé, 20 fois en 1 minute | Utilise la durée de bannissement par défaut. Les préconnexions du navigateur et les réseaux instables en provoquent aussi : ne baissez pas le nombre |

## Compromis de la détection de scan

La détection compte les nouvelles connexions vers des ports **sur lesquels cet hôte n'écoute pas**. Les ports TCP en écoute comptent comme ouverts : ceux des modules de Gately sont enregistrés dès que l'écoute réussit et prennent effet en 300 millisecondes, ceux des autres programmes sont actualisés toutes les 10 secondes ; les ports redirigés ailleurs par d'autres règles de pare-feu ne passent pas par la chaîne `input` et ne sont pas comptés. Le seuil par défaut est de 12 par minute. Un client normal réessaie un port fermé environ 5 fois par minute, donc ne descendez pas sous 10.

Les ports pièges en cours d'utilisation sont exclus automatiquement pour ne pas bannir de visiteurs légitimes.

Sont enregistrés automatiquement comme ouverts : les écoutes du service web (y compris le port HTTP supplémentaire), la redirection de ports, le routage par protocole, SMB, WebDAV, le port de contrôle FTP avec sa plage de ports passifs et les ports TCP de STUN ; pour frps, le port de liaison, les ports vhost, le port du dashboard exposé à l'extérieur et les plages allowPorts d'au plus 1024 ports, ainsi que les ports distants TCP demandés par frpc après sa connexion (4096 au plus par instance, supprimés à l'arrêt de l'instance) ; les écoutes TCP des instances EasyTier et les redirections de ports TCP liées à une adresse autre que loopback ; les ports SOCKS5 que Tailscale et NetBird exposent à l'extérieur.

Les frpc connectés à frps sont exemptés des ports leurres et de la détection de scans : lorsqu'un frpc se connecte à frps avec le bon jeton, Gately ajoute son adresse source à l'ensemble autorisé de la chaîne `input` (IPv6 par /64). L'exemption vaut pendant 10 minutes après la connexion et tant que le client garde une connexion vers le port d'écoute de frps ; si cette connexion se ferme après les 10 minutes, l'exemption tombe jusqu'à ce que le frpc se reconnecte ; elle est retirée quand l'instance s'arrête ou que son jeton ou son port d'écoute change, et chaque instance retient au plus 32 adresses. L'adresse publique d'un domicile est souvent partagée par de nombreux appareils, et lorsque l'un d'eux fait tourner un VPN maillé qui perce le NAT en TCP (par exemple un VPN dont l'adresse publique, détectée via un proxy, est en réalité le serveur lui-même), il se connecte en quelques secondes à de nombreux ports fermés du serveur ; sans cette exemption toute l'adresse serait bannie comme scanner et le frpc derrière elle serait coupé sans pouvoir se reconnecter. Les règles de journaux, les bannissements manuels et le contrôle d'accès continuent de s'appliquer à ces adresses ; les instances frps sans jeton ne bénéficient d'aucune exemption.

## Mode strict IPv6

IPv6 n'a pas de NAT : chaque appareil possède une adresse publique, et dès qu'elle apparaît dans le DNS ou dans les journaux de transparence des certificats, les scanners peuvent s'y connecter directement. L'option « Mode strict IPv6 » de la détection de scan de ports passe IPv6 en liste d'autorisation : les sources IPv6 ne peuvent se connecter qu'aux ports ouverts (ports en écoute plus « Ports ouverts supplémentaires ») et la première connexion à un autre port entraîne un bannissement, sans seuil. IPv4 utilise toujours le seuil.

- Le bannissement s'applique à tout le /64 : les autres appareils du même /64 sont bannis aussi. Les adresses de la liste blanche et celles couvertes par « Ignorer les adresses privées » sont épargnées.
- Un port sur lequel un module de Gately commence à écouter est considéré ouvert immédiatement, celui d'un autre programme après environ 10 secondes, et le mode prend effet environ 15 secondes après l'activation ou un redémarrage ; d'ici là, le seuil s'applique. Le seuil s'applique aussi quand les ports en écoute ne peuvent pas être lus.
- Un port qui cesse d'écouter reste considéré comme ouvert pendant 10 minutes, afin que les visiteurs qui réessaient pendant une reconnexion de frps, une nouvelle connexion de frpc après une coupure ou le redémarrage d'un programme ou d'un écouteur ne soient pas bannis. Quand le service FTP a une plage de ports passifs, toute la plage compte comme ouverte ; si le système attribue les ports passifs au hasard, ils ne peuvent pas être listés à l'avance, les connexions de données IPv6 seraient bannies comme des scans et le journal d'exécution le signale : définissez une plage de ports passifs dans le service FTP.
- Les ports utilisés par d'autres programmes via des règles de pare-feu doivent d'abord être ajoutés aux « Ports ouverts supplémentaires », sinon les sources qui s'y connectent seront bannies.
- Seules les nouvelles connexions TCP sont comptées. La synchronisation avec le pare-feu doit être active et la détection de scan de ports activée.

## Lien avec le service web

Les bannissements de « Bannir après des échecs d'authentification » du service web vont dans la même liste ; avec la synchronisation activée, ils s'appliquent donc à tout l'hôte et plus seulement aux sites web. Avec « Ignorer les adresses du LAN » activé, les adresses du LAN ne sont jamais bannies automatiquement.

Le service web et le WAF identifient l'adresse réelle du client par le protocole PROXY et par l'[IP réelle du visiteur](/fr/docs/modules/web#real-ip) des paramètres globaux du service Web (proxys de confiance et en-tête d'IP réelle). Pour les sites derrière un CDN, saisissez d'abord dans « IP réelle du visiteur (derrière un CDN / WAF) » les adresses de récupération d'origine du CDN et choisissez l'en-tête d'IP réelle ; les bannissements après échec d'authentification et la règle « Blocages du WAF » visent alors bien les visiteurs. Sans cette configuration, ce sont les nœuds du CDN qui seraient bannis.

## Notifications

Les bannissements déclenchent l'événement `Prévention d'intrusion : IP bannie`, auquel vous pouvez vous abonner dans le [Centre de notifications](/fr/docs/modules/notify). Les adresses bannies par les ports pièges et la détection de scan lors d'une même vérification sont regroupées en une seule notification, qui liste aussi les ports touchés lorsqu'ils ont été enregistrés.

## Vérification

Vérifié dans des espaces de noms réseau isolés sur fnOS (Debian 12, nftables 1.0.6) et iStoreOS 24.10 (nftables 1.1.1) : les ports pièges et la détection de scan (IPv4 et IPv6) bannissent dans le noyau et sont importés dans la liste ; les fichiers journaux (rotation comprise), le journal systemd, les journaux de conteneurs Docker et les échecs de connexion à la console déclenchent des bannissements ; les bannissements manuels de réseaux et permanents, le débannissement, les durées progressives, la restauration après redémarrage, la réécriture après suppression externe de la table et le nettoyage à l'arrêt fonctionnent comme prévu ; un conteneur Docker sans `NET_ADMIN` est signalé comme manquant d'autorisation et passe aux ports pièges en espace utilisateur.
