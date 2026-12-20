# Vue d'ensemble des modules

Chaque fonction de Gately est un module indépendant. Chacun peut être activé, désactivé et configuré séparément, et enregistre sa configuration dans un simple fichier JSON en texte brut.

Vous pouvez désactiver un module entier dans « Paramètres → Modules ». Un module désactivé charge toujours sa configuration, mais ne démarre aucun service, n'expose aucune API d'administration (ses points d'accès renvoient 403) et est masqué dans l'interface ; sa configuration est conservée et revient dès que vous le réactivez. Les modules dont d'autres dépendent ne peuvent pas être désactivés, et les changements prennent effet après un redémarrage. À l’enregistrement, si des modules viennent d’être désactivés, ils sont d’abord listés et une confirmation est demandée.

## Version personnalisée {#custom-build}

À l'exception des trois modules centraux (Redirection de ports, Services Web et Certificats SSL), tous les modules peuvent être retirés à la compilation, et les langues de l'interface peuvent se limiter au chinois simplifié ou au trio chinois simplifié, chinois traditionnel et anglais. Le paquet et la mémoire utilisée diminuent d'autant, ce qui convient aux routeurs à stockage limité. Sur [build.gately.cn](https://build.gately.cn), cochez les modules et les langues pour générer en ligne un binaire, un paquet OpenWrt ou fnOS, ou une image Docker multi-architecture ; la page estime la taille obtenue. Vous pouvez aussi compiler vous-même en suivant [Compiler depuis les sources](/fr/download#custom-build).

Pour les modules non compilés dans une version personnalisée : leurs fichiers de configuration restent intacts, et leurs interrupteurs dans les paramètres comme les droits des jetons d'API restent valides ; leurs API renvoient 404 en indiquant que le module n'est pas inclus dans ce build, et l'interface masque leurs pages et les options associées (comme le WAF des sites ou le déploiement de certificats vers SSH ou Docker) ; tout revient en repassant à l'édition complète. La page À propos liste les modules retirés de ce build et propose un lien qui ouvre le générateur avec les mêmes options. Un build personnalisé ne peut pas être mis à niveau en ligne (la mise à niveau en ligne télécharge l'édition complète) : à chaque nouvelle version, régénérez-le avec les mêmes options dans le générateur, puis utilisez « Téléverser un paquet de mise à niveau ».

| Module | Fonctions | Documentation |
| --- | --- | --- |
| DNS dynamique | 11 fournisseurs DNS, IP via URL / interface réseau / commande, IPv4 / IPv6, Webhook | [Consulter](/fr/docs/modules/ddns) |
| Traversée STUN | TCP / UDP, maintien de session, UPnP / NAT-PMP, redirection intégrée, Webhook et scripts déclenchés au changement | [Consulter](/fr/docs/modules/stun) |
| Redirection de ports | TCP / UDP, IPv4 / IPv6, plages de ports, basculement multi-cibles, limites de connexions, statistiques de trafic | [Consulter](/fr/docs/modules/portforward) |
| Routage par protocole | Plusieurs services partagent un port : TLS par SNI et ALPN, HTTP par Host, Minecraft par adresse du serveur, plus SSH, RDP, SOCKS, OpenVPN, RTSP, SIP, XMPP, MQTT, AMQP, PostgreSQL, Redis, SMB, Git, IRC, ADB, BitTorrent et une route Délai d'attente pour VNC et similaires | [Consulter](/fr/docs/modules/protoroute) |
| Certificats SSL | Émission et renouvellement automatiques ACME DNS-01, import, mappage vers un répertoire avec scripts | [Consulter](/fr/docs/modules/ssl) |
| Services Web | Proxy inverse, redirections, fichiers statiques, HTTPS, authentification, contrôle d'accès, répartition de charge et vérifications d'état, cache et limitation de débit, statistiques d'accès, panneaux de navigation, audit des visiteurs, topologie réseau | [Consulter](/fr/docs/modules/web) |
| Authentification unique OIDC | Propose les utilisateurs partagés à Gitea, OpenList, Grafana et d'autres applications via OpenID Connect ; remplace l'OIDC d'Authelia | [Consulter](/fr/docs/modules/oidc) |
| Pare-feu WAF | Coraza + OWASP CRS v4 | [Consulter](/fr/docs/modules/waf) |
| Prévention d'intrusion | Règles de journaux (à la fail2ban), ports pièges et détection de scan, bannissements synchronisés dans nftables | [Consulter](/fr/docs/modules/guard) |
| Port Knocking | Single Packet Authorization compatible avec fwknop : blocage par le pare-feu de SSH et d'autres ports ; redirection de ports, routage par protocole et STUN autorisés par knock | [Consulter](/fr/docs/modules/knock) |
| Tailscale / NetBird / EasyTier / frp / cloudflared | Réseau et traversée NAT avec des binaires officiels gérés | [Consulter](/fr/docs/modules/tunnels) |
| WireGuard | Interface WireGuard intégrée, en serveur ou en client, pour relier serveurs, routeurs et réseaux locaux de plusieurs sites | [Consulter](/fr/docs/modules/tunnels#wireguard) |
| Docker | Création et édition de conteneurs, journaux et terminal, Compose, mises à jour et montées de version d'images, réseaux et volumes | [Consulter](/fr/docs/modules/docker) |
| Terminal Web | SSH, Telnet, shell local, gestionnaire de fichiers SFTP, sessions persistantes | [Consulter](/fr/docs/modules/terminal) |
| Diagnostic réseau | Ping, traceroute, test de port, résolution DNS, test de débit, scan du réseau local | [Consulter](/fr/docs/modules/nettools) |
| Centre de notifications | Envoi d'événements multicanal et règles | [Consulter](/fr/docs/modules/notify) |
| Performances | Tendances de l'hôte, du processus et des sites (y compris le temps jusqu'au premier octet), alertes par seuil et durée | [Consulter](/fr/docs/modules/perf) |
| Surveillance de disponibilité | Contrôles de disponibilité HTTP, TCP et ICMP, panne après échecs consécutifs, fenêtres de maintenance et avis de rétablissement | [Consulter](/fr/docs/modules/uptime) |
| Sauvegarde de la configuration | Sauvegardes chiffrées, politique de rétention, sauvegarde planifiée et restauration | [Consulter](/fr/docs/modules/backup) |
| Outils fichiers et exploitation | WebDAV, FTP, SMB, File Browser, montages de stockage, Wake-on-LAN, tâches planifiées | [Consulter](/fr/docs/modules/tools) |
