---
title: Journal des modifications
description: Annonces et notes de version de chaque version de Gately.
---

# Journal des modifications

Les annonces des versions majeures sont listées ci-dessous. Consultez [GitHub Releases](https://github.com/wangwanjie/gately/releases) pour la liste complète des changements et les téléchargements de chaque version.

## [v0.8.4](/fr/news/v0.8.4)

2 janvier 2027 · Les utilisateurs partagés peuvent se connecter uniquement par Passkey ; les définitions des Services Tailscale sont créées, mises à jour et supprimées automatiquement ; les journaux d'accès peuvent enregistrer des en-têtes supplémentaires ; la topologie réseau fusionne les domaines identiques sur plusieurs ports ; les certificats ont un nom d'affichage libre ; un client SMB déconnecté ne bloque plus les fichiers ; correction : des jetons d'API pouvaient sonder le réseau interne via la surveillance de disponibilité.

## [v0.8.3](/fr/news/v0.8.3)

31 décembre 2026 · Corrige deux vulnérabilités de gravité élevée (usurpation lors de la connexion GitHub et contournement de l’authentification des sites par des variantes de chemin), mettez à niveau dès que possible ; limitation de débit par chemin, filtre ASN et pré-filtre de requêtes pour les sites ; les règles de chemin peuvent servir un panneau de navigation, une redirection ou des fichiers statiques ; Tailscale Services donne à chaque application son propre nom ; les journaux d’exécution peuvent être transmis à syslog ; certificats génériques avec DuckDNS ; les mises à niveau Docker groupées téléchargent en parallèle et affichent chaque conteneur ; le moteur du WAF passe à coraza 3.9.0.

## [v0.8.2](/fr/news/v0.8.2)

26 décembre 2026 · Les plans de maintenance affichent une page de maintenance pendant les arrêts prévus ; les règles de chemin peuvent refuser un chemin ; les instances favorites résument l'état de plusieurs machines grâce à des jetons en lecture seule ; la vérification des mises à jour Docker ne télécharge plus les images ; la double authentification peut faire confiance à un appareil ; un canal pour les applications Feishu internes et des noms de domaine dans la liste blanche de la prévention des intrusions.

## [v0.8.1](/fr/news/v0.8.1)

24 décembre 2026 · Le service Web reçoit un filtre pays au niveau de l'écouteur, qui ferme les connexions avant la négociation TLS ; les sites de fichiers statiques acceptent des backends par chemin ; les identifiants DNS sont enregistrés une fois puis réutilisés pour le DDNS, les certificats et le site rapide ; la topologie regroupe les backends identiques ; le rappel de connexion tierce n'est plus demandé deux fois.

## [v0.8.0](/fr/news/v0.8.0)

23 décembre 2026 · Journaux d'exécution entièrement revus : contexte, affichage et export multi-modules, partage avec données masquées, débogage temporaire et journaux par objet ; Docker et le terminal Web repensés, avec une saisie plus fiable sur téléphone ; interface d'administration affinée, avec moins de mémoire et un binaire plus léger.

## [v0.7.9](/fr/news/v0.7.9)

20 décembre 2026 · Nouveau module de surveillance de disponibilité et chronologie des incidents ; le diagnostic du site vérifie domaine, certificat, backends et authentification en un clic ; test de route des requêtes ; références et impact listés avant de supprimer, désactiver ou restaurer la configuration ; les dialogues d'édition protègent contre la perte de modifications et les comptes en lecture seule peuvent consulter toute la configuration ; listes sur téléphone, actions groupées et recherche globale plus pratiques.

## [v0.7.8](/fr/news/v0.7.8)

19 décembre 2026 · Module de réseau WireGuard intégré ; DDNS peut définir l'état du proxy Cloudflare enregistrement par enregistrement ; nouveau canal de notification WPush ; ouverture automatique dans le pare-feu système de fnOS ; GeoIP affiche les noms chinois des provinces et des villes ; les administrateurs entrés via l'authentification ignorée avec session d'administration sont traités comme des utilisateurs connectés ; les utilisateurs d'auth deviennent un onglet de la page des services Web, et les tâches Docker peuvent de nouveau être arrêtées.

## [v0.7.7](/fr/news/v0.7.7)

14 décembre 2026 · Les instances Tailscale peuvent gérer des règles Serve / Funnel ; DDNS peut récupérer l'adresse IPv6 d'un appareil du réseau local dans les baux DHCPv6 sous OpenWrt ; le service Web ajoute des plages LAN globales ; Wake-on-LAN prend en charge la vérification de présence par ICMP ; les pages Docker et stockage sont plus pratiques ; corrige des problèmes de sécurité comme le nombre illimité de sessions UDP de STUN, ainsi que le plantage de nft sous Docker 29, les rappels de connexion tierce en double et plus encore.

## [v0.7.6](/fr/news/v0.7.6)

9 décembre 2026 · Nouveau point d'accès de contrôle de santé et guide de haute disponibilité actif-passif ; EasyTier et Tailscale ouvrent automatiquement le pare-feu, avec prise en charge de firewalld ; WebDAV, FTP et les liens du panneau de navigation sont détectables sur le réseau local ; frp affiche l'état des proxys et des connexions ; les webhooks et les scripts peuvent être testés avant l'enregistrement ; le score de sécurité permet d'ignorer les rappels de durcissement ; correction des fausses alertes de l'auto-diagnostic DDNS avec domaine générique, de X-Forwarded-Port derrière plusieurs reverse proxys, et plus.

## [v0.7.5](/fr/news/v0.7.5)

7 décembre 2026 · Nouvelles méthodes d'installation avec Homebrew et apt (Debian / Ubuntu) ; l'interface d'administration peut s'installer comme application (PWA) ; frp, File Browser, ntfy et cloudflared acceptent une configuration supplémentaire ; les projets Docker Compose peuvent utiliser un répertoire choisi ; le panneau de navigation gagne des options d'affichage pour les visiteurs et des moteurs de recherche visibles après connexion ; les notifications par e-mail gèrent un nom d'expéditeur ; corrige le WAF drop qui renvoyait 200, l'application affichée comme arrêtée après un redémarrage de fnOS, et plus encore.

## [v0.7.4](/fr/news/v0.7.4)

4 décembre 2026 · Nouveaux montages rclone qui montent un lecteur WebDAV comme disque local ; le service Web gère le SNI chiffré (ECH) et le repli pour application monopage ; le routage par protocole peut router selon un en-tête de requête et confier les connexions directement à un écouteur web local ; la redirection de ports et le routage par protocole peuvent se connecter aux cibles via un proxy ; les certificats peuvent être récupérés périodiquement depuis une URL amont ; chiffrement des notifications Bark ; la connexion OIDC permet de choisir le champ d'identité ; corrige la fenêtre de progression de la mise à niveau en ligne qui restait bloquée.

## [v0.7.2](/fr/news/v0.7.2)

3 décembre 2026 · Hébergement du service push ntfy ; nom de serveur global et noms de fichiers de sauvegarde avec identifiant de serveur, pour que plusieurs serveurs partagent un même répertoire de sauvegarde ; déploiement des certificats vers les points de montage de stockage ; proxy réseau de Docker ; préférences de thème synchronisées entre ordinateur et téléphone ; le panneau de navigation peut être ajouté à l'écran d'accueil du téléphone ; les paquets OpenWrt se mettent à niveau en ligne ; corrige le 403 de l'interface d'administration après l'import d'une sauvegarde Lucky.

## [v0.7.0](/fr/news/v0.7.0)

1er décembre 2026 · La barre latérale de l'interface d'administration est regroupée par usage et une page Diagnostic est ajoutée ; statistiques de trafic des cartes réseau dans la vue d'ensemble ; proxy sortant pour les sites web, robots.txt et favicon propres à chaque site, variables dans le texte fixe et les en-têtes de requête ; sauvegarde par e-mail ; bannière de progression des mises à jour Docker et occupation disque refaite ; webhooks STUN global et propre actifs ensemble ; interrupteur de notification d'échec par tâche planifiée ; la recherche globale mène directement aux paramètres.

## [v0.6.9](/fr/news/v0.6.9)

29 novembre 2026 · Les utilisateurs des services de fichiers gagnent une remarque, un interrupteur d'activation et le choix d'un dossier parmi les montages de stockage ; les tâches planifiées se relancent en cas d'échec et notifient si elles échouent encore ; les règles de chemin peuvent définir h2c séparément ; interrupteurs de chiffrement et de compression de frpc ; les sites peuvent transmettre les cookies d'administration et les proxys de confiance peuvent être traités comme HTTPS ; corrige l'enregistrement AAAA de dynv6 qui ne se mettait pas à jour, l'erreur d'enregistrement du WAF sous Windows, la connexion via FN Connect sur fnOS et plus encore.

## [v0.6.8.8](/fr/news/v0.6.8.8)

25 novembre 2026 · Les domaines de site acceptent un joker sur n'importe quel segment (audiobook.*) ; les groupes du panneau de navigation peuvent être visibles après connexion et renommés, et les icônes de lien gagnent Sites d’icônes et Rogner les marges ; l'aperçu peut obtenir l'IP publique ; l'envoi et la réception suivent partout le point de vue de Gately ; corrige la perte par le proxy inverse des paramètres de requête contenant un point-virgule et les redirections du backend vers http sous HTTPS.

## [v0.6.8.6](/fr/news/v0.6.8.6)

23 novembre 2026 · La topologie réseau affiche les débits montants avec une période de moyenne au choix ; les notifications SMTP peuvent ignorer la vérification du certificat ; l'aperçu Windows affiche toutes les ressources ; corrige le comptage dans l'aperçu des conteneurs Docker dont le contrôle de santé échoue et le sens de la flèche de repli de la topologie.

## [v0.6.8.5](/fr/news/v0.6.8.5)

23 novembre 2026 · Localisation des IP des visiteurs, bases GeoIP en .mmdb.gz et .tar.gz, plusieurs domaines d'authentification unique, 9 styles intégrés pour les pages de connexion de l'authentification Web ; corrige l'enregistrement refusé en HTTP sur la passerelle fnOS et le panneau de tâches Docker qui masquait des boutons.

## [v0.6.8.4](/fr/news/v0.6.8.4)

19 novembre 2026 · Correctif de sécurité : les clés des canaux de notification pouvaient apparaître dans les erreurs de livraison ; les modifications de la redirection de ports, du routage par protocole, des services Web et des paramètres globaux ne sont conservées que si une nouvelle connexion les confirme, sinon elles sont annulées automatiquement ; les notifications en échec sont retentées puis renvoyées au rétablissement du canal ; les certificats peuvent utiliser le certificat système fnOS ; les paramètres système affichent l'utilisation du stockage ; correction des ports pièges de la prévention d'intrusion qui occupaient le port d'administration et faisaient quitter Gately au redémarrage.

## [v0.6.8.2](/fr/news/v0.6.8.2)

18 novembre 2026 · Le port knocking accepte une clé par personne ; la redirection de ports et le routage par protocole peuvent exempter des sources de la limite par source ; lors d'un proxy vers un autre Gately, les cookies de connexion et d'entrée sécurisée du backend ne sont plus supprimés, ce qui corrige aussi le 421 de la v0.6.8.1 derrière un reverse proxy ; les panneaux de navigation se trient par glisser-déposer et se regroupent ; les reverse proxies partagent le pool de connexions du backend, ce qui divise la mémoire par deux avec mille sites.

## [v0.6.8.1](/fr/news/v0.6.8.1)

17 novembre 2026 · Corrige l'erreur de format siteCerts à l'ajout ou à la modification d'un site en v0.6.8 ; lorsqu'un certificat générique couvre plusieurs domaines que le routage par protocole envoie vers différents Gately, le « Site introuvable » causé par la réutilisation de connexion du navigateur devient un 421 qui le pousse à se reconnecter ; le panneau de navigation gagne les tailles de lien 1×1 / 1×2 / 2×2, l’ouverture directe des liens à plusieurs adresses, la récupération des icônes de lien et des commutateurs de page.

## [v0.6.8](/fr/news/v0.6.8)

17 novembre 2026 · Correctifs de sécurité (jetons d'écriture lisant le répertoire de configuration, redirection de connexion tierce des sites, plantage SMB avant authentification, etc.) et signature des versions ; recherche globale, guide de première utilisation et assistant rapide de site avec une barre latérale réduite à 27 entrées ; import de Nginx Proxy Manager et de Sun-Panel ; disposition du panneau de navigation et sélecteur d'adresses ; prévention d'intrusion, limite de connexions du transfert de ports, KCP/QUIC pour frps, requêtes DNS en parallèle et niveau de journalisation.

## [v0.6.6.6](/fr/news/v0.6.6.6)

15 novembre 2026 · Le panneau de navigation gagne des moteurs de recherche, des liens visibles uniquement après connexion, une image de fond et plus ; le DNS dynamique ajoute 16 fournisseurs DNS et améliore le TTL et l'état du proxy Cloudflare ; les sources de confiance évitent que la détection de scan ne bannisse frpc ; l'accès sans authentification pour les administrateurs est lancé par l'administrateur ; correctifs du cache des réponses.

## [v0.6.6.4](/fr/news/v0.6.6.4)

14 novembre 2026 · Connexion à l’administration renforcée avec score de sécurité ; liste de refus prioritaire du contrôle d’accès par IP ; admission par frappe et autorisation après connexion, accès sans authentification pour les administrateurs connectés, Passkeys des utilisateurs partagés et backends HTTP/2 en clair pour les sites Web ; les motifs de bannissement indiquent le port touché.

## [v0.6.6.2](/fr/news/v0.6.6.2)

14 novembre 2026 · Gestion du réseau EasyTier ; la prévention d’intrusion gagne la règle d’échecs de handshake TLS et la détection de balayage de ports reconnaît les ports ouverts de chaque module ; alerte de connexion depuis une nouvelle adresse.

## [v0.6.6](/fr/news/v0.6.6)

12 novembre 2026 · Renforcement de la sécurité : correction des en-têtes d’origine falsifiés et des tentatives de connexion illimitées aux services de fichiers ; révocation des sessions côté serveur avec déconnexion de tous les appareils ; limites des requêtes sortantes ; les backends par chemin peuvent retirer le préfixe de chemin ; port source du visiteur transmis au backend ; la restauration peut conserver le compte administrateur actuel ; marqueur d’authentification pour Gately à deux niveaux.

## [v0.6.5.5](/fr/news/v0.6.5.5)

11 novembre 2026 · Port Knocking ; arrêt à distance du Wake-on-LAN par un agent et par requête HTTP ; confiance aux utilisateurs connectés dans le service Web ; répartition par utilisateur pour plus de types de sites ; les requêtes des administrateurs contournent le WAF du site ; l’apk d’OpenWrt ne remplace plus le programme par celui d’une autre architecture.

## [v0.6.5.4](/fr/news/v0.6.5.4)

11 novembre 2026 · Arrêt à distance et commande vocale Bemfa pour le Wake-on-LAN ; port HTTP supplémentaire sur les écouteurs du service Web ; thèmes des panneaux de navigation.

## [v0.6.5.3](/fr/news/v0.6.5.3)

10 novembre 2026 · Correctif de sécurité (cache de réponses) ; panneaux de navigation ; audit des visiteurs ; relecture de la topologie réseau ; règles de cache par chemin ; le terminal Web vérifie les empreintes d’hôte selon le type de clé ; hauteur réglable du panneau des journaux.

## [v0.6.5.2](/fr/news/v0.6.5.2)

8 novembre 2026 · Prévention d’intrusion et ouverture automatique du pare-feu sur Synology DSM et les autres noyaux sans nf_tables ; joker dans le premier libellé des sites ; l’authentification déléguée suit les redirections 401 ; corrige un arrêt sur les requêtes HTTP/2.

## [v0.6.5.1](/fr/news/v0.6.5.1)

7 novembre 2026 · Démarrage automatique avec gately service ; longues listes paginées ; ajout en lot d’enregistrements DDNS ; crash.log ; binaires macOS signés et notariés.

## [v0.6.5](/fr/news/v0.6.5)

6 novembre 2026 · Délais du backend et des visiteurs avec nouvelle tentative automatique pour les sites en reverse proxy ; transmission de l’identité aux backends ; ouverture automatique du pare-feu pour les écouteurs et les règles de redirection ; archives quotidiennes et export des journaux d’accès ; mode strict IPv6 de la Prévention d'intrusion ; ressources des processus gérés.

## [v0.6.4.1](/fr/news/v0.6.4.1)

4 novembre 2026 · Plusieurs instances Tailscale et NetBird ; les notifications indiquent le nom du serveur ; les routes du routage par protocole peuvent être désactivées ; corrige la synchronisation et la validation des certificats DNSPod et l'IP publique depuis l'arrêt d'ipw.cn.

## [v0.6.4](/fr/news/v0.6.4)

3 novembre 2026 · Builds personnalisés : sur build.gately.cn, cochez seulement les modules et les langues d’interface utiles pour générer en ligne des paquets et des images Docker plus légers ; la console d’administration peut masquer les signes qui trahissent un accès non autorisé ; les sites Web peuvent choisir parmi 10 styles de page d’erreur ou une page personnalisée, et remplacer les pages d’erreur du backend.

## [v0.6.3.5](/fr/news/v0.6.3.5)

3 novembre 2026 · Nouveau réseau NetBird ; vérification automatique des nouvelles versions et des avis de sécurité, avec alerte ; chaque élément de liste peut être copié ; les sites Web peuvent changer d’écouteur ; les en-têtes de page et barres d’outils des listes restent visibles au défilement ; notifications, Webhooks et listes d’IP peuvent passer par un proxy ; les tâches Docker en arrière-plan peuvent être interrompues ; contient des correctifs de sécurité, mise à niveau recommandée.

## [v0.6.3](/fr/news/v0.6.3)

2 novembre 2026 · Nouvelle surveillance des performances (tendances, temps jusqu’au premier octet et alertes par seuil) ; le WAF peut utiliser un moteur de détection SafeLine auto-hébergé ; les listes et les sites des Services Web gèrent les opérations par lot ; les règles STUN peuvent ouvrir automatiquement les ports du pare-feu de cette machine ; correction des échecs d’émission DNS-01 dus aux CNAME génériques ; les journaux des Services Web peuvent masquer les sources bannies et les requêtes de la console elle-même.

## [v0.6.2.3](/fr/news/v0.6.2.3)

2 novembre 2026 · La topologie réseau devient une page à part avec sept dispositions, zoom et mode plein écran de fenêtre, et des catégories de masquage au choix ; la page d’accueil et les README affichent des captures dans chaque langue, avec une vidéo de visite de 2 minutes.

## [v0.6.2.2](/fr/news/v0.6.2.2)

1er novembre 2026 · Les Services Web gagnent une vue topologie, peuvent prendre l’IP réelle du visiteur auprès de proxys de confiance et affichent les connexions en direct de chaque site, avec fermeture et bannissement ; Redirection de ports, Routage par protocole, STUN et frps disposent de listes d’autorisation et de blocage par IP source ; le DNS dynamique écrit les remarques chez le fournisseur et peut y supprimer les enregistrements ; Gately peut mettre à niveau son propre conteneur depuis la page Docker ; le Terminal Web permet la sélection par appui long sur téléphone.

## [v0.6.2](/fr/news/v0.6.2)

31 octobre 2026 · Le nouveau module Routage par protocole permet à HTTPS, SSH, RDP, OpenVPN et d’autres de partager un même port ; toutes les longues listes peuvent être groupées et triées ; le DNS dynamique peut utiliser les adresses publiques STUN ; STUN fonctionne derrière plusieurs NAT ; plusieurs renforcements de sécurité.

## [v0.6.1.1](/fr/news/v0.6.1.1)

30 octobre 2026 · La prévention d’intrusion bannit le sondage de chemins web ; une nouvelle page Utilisateurs d’auth gère les utilisateurs partagés et OIDC ; les utilisateurs partagés peuvent changer eux-mêmes leur mot de passe ; les sites peuvent fermer la connexion en cas de refus ; les routes des tunnels Cloudflare à jeton se modifient dans Gately ; les journaux reçoivent un filtre Exclure.

## [v0.6.1](/fr/news/v0.6.1)

30 octobre 2026 · Correctif de sécurité : les comptes et les jetons d’API en lecture seule ne peuvent plus lire en clair les variables d’environnement ni les commandes de démarrage des conteneurs ; les certificats peuvent être émis en IPv4 uniquement ou en IPv6 uniquement ; la page Docker ne met plus à niveau ni ne recrée le conteneur de Gately lui-même ; les notifications et les journaux suivent la langue de l’interface d’administration.

## [v0.6.0.4](/fr/news/v0.6.0.4)

29 octobre 2026 · Ajoute une application LuCI pour OpenWrt afin de voir l’état, de démarrer et d’arrêter le service et de définir le port d’administration depuis LuCI ; les sites de redirection acceptent des variables comme `{path}`, `{1}` et `{STUN_NomRègle_PORT}` ; les utilisateurs partagés et les clients OIDC des paramètres globaux s’affichent en résumé et se modifient dans une boîte de dialogue.

## [v0.6.0.3](/fr/news/v0.6.0.3)

28 octobre 2026 · Corrige un Gately local recevant du HTTP en clair depuis une source PROXY de confiance qui ne reconnaissait pas l’usage de HTTPS par le visiteur, ce qui faisait échouer la connexion OIDC avec un émetteur https, laissait des cookies sans Secure et créait des boucles de redirection.

## [v0.6.0.2](/fr/news/v0.6.0.2)

28 octobre 2026 · Corrige le terminal web bloqué sur « Connexion » lorsqu’il est ouvert depuis le bureau fnOS, File Browser qui ne démarrait pas avec un répertoire de configuration relatif, et les réponses de l’API dans une langue autre que le chinois simplifié qui traduisaient en partie le texte chinois saisi par les utilisateurs.

## [v0.6.0.1](/fr/news/v0.6.0.1)

27 octobre 2026 · Le DNS dynamique et la redirection de ports gagnent les groupes, le tri et la recherche ; les pages Service web, DNS dynamique et redirection de ports permettent de grouper en lot, de faire glisser plusieurs éléments cochés ensemble et de renommer les groupes.

## [v0.6.0](/fr/news/v0.6.0)

27 octobre 2026 · Plusieurs instances frpc et frps ; le Service web envoie les utilisateurs connectés vers leurs propres backends, regroupe, trie et recherche les sites, et peut transmettre les cookies de connexion Gately ; les certificats détectent la zone DNS des sous-domaines délégués ; les mots de passe et clés enregistrés peuvent être affichés à la demande.

## [v0.5.9.1](/fr/news/v0.5.9.1)

26 octobre 2026 · Les écouteurs HTTPS du Service web peuvent accepter HTTP sur le même port (redirection ou service) ; les instances File Browser acceptent des URL d'accès ; l'enregistrement d'une instance File Browser ou d'un tunnel Cloudflare modifié n'échoue plus.

## [v0.5.9](/fr/news/v0.5.9)

26 octobre 2026 · File Browser géré par Gately ; certificats d'adresse IP et de courte durée ; installation, mise à jour, retour arrière et désinstallation en ligne de frp, cloudflared, Tailscale et File Browser ; les utilisateurs partagés des services de fichiers passent sur une page dédiée.

## [v0.5.8.1](/fr/news/v0.5.8.1)

26 octobre 2026 · WebDAV, FTP et SMB partagent une liste d'utilisateurs partagés ; le Service web gagne le type de site Fermer la connexion et journalise le Referer et le User-Agent ; frps peut écouter sur des adresses choisies ; les boutons de copie fonctionnent en HTTP.

## [v0.5.8](/fr/news/v0.5.8)

25 octobre 2026 · Un fournisseur d'identité OIDC intégré permet aux utilisateurs partagés de se connecter à Gitea, Grafana et d'autres applications ; nouveau Service SMB ; tous les journaux sont filtrables ; les groupes de règles du WAF se réordonnent ; les en-têtes des sites se choisissent parmi les entrées courantes.

## [v0.5.7](/fr/news/v0.5.7)

24 octobre 2026 · Les Montages de stockage se connectent aux partages SMB ; les thèmes deviennent 15 palettes en clair et en sombre, avec accent et coins personnalisables ; l'interface d'administration est compressée et le binaire est environ 11 % plus léger.

## [v0.5.6.4](/fr/news/v0.5.6.4)

23 octobre 2026 · Le déploiement automatique des certificats copie vers plusieurs répertoires locaux, chacun avec sa commande, et accepte des noms de fichiers personnalisés pour le certificat et la clé.

## [v0.5.6.3](/fr/news/v0.5.6.3)

23 octobre 2026 · Corrige la vue d'ensemble qui masquait l'interface br-lan sous OpenWrt, ainsi que le fuseau horaire impossible à régler, l'heure restant en UTC.

## [v0.5.6.2](/fr/news/v0.5.6.2)

23 octobre 2026 · Nouvelles pages de connexion et d'erreur du service web, avec la vérification en deux étapes dans une fenêtre. Corrige l'échec de connexion du module Docker sous Docker 29, l'affichage furtif de la vue d'ensemble avant la page de connexion, ainsi que la synchronisation des identifiants Cloudflare et des enregistrements DDNS renommés importés de Lucky.

## [v0.5.6.1](/fr/news/v0.5.6.1)

22 octobre 2026 · Corrige le plantage d'un nft ancien sur l'hôte causé par les règles de pare-feu écrites par l'image Docker.

## [v0.5.6](/fr/news/v0.5.6)

22 octobre 2026 · Ajoute la prévention d'intrusion : règles de journaux à la fail2ban, ports pièges et détection de scan, avec des bannissements synchronisés dans nftables.

## [v0.5.5.2](/fr/news/v0.5.5.2)

22 octobre 2026 · Corrige la lecture possible par d'autres utilisateurs locaux des fichiers sensibles du répertoire de configuration sur fnOS et les systèmes de fichiers similaires.

## [v0.5.5.1](/fr/news/v0.5.5.1)

21 octobre 2026 · Les journaux d'exécution sont écrits sur disque et survivent aux redémarrages et mises à jour.

## [v0.5.5](/fr/news/v0.5.5)

21 octobre 2026 · Import de configurations nginx, déploiement automatique des certificats vers d'autres hôtes et conteneurs, gros envois et WebDAV derrière le WAF, listes d'IP abonnées ; l'auto-diagnostic vérifie désormais la couverture des certificats et les conflits frp.

## [v0.5.4](/fr/news/v0.5.4)

21 octobre 2026 · Mise à niveau en ligne pour les installations binaires Linux : plus besoin de recréer les conteneurs LXC de PVE ; nouveaux paquets OpenWrt (.ipk / .apk).

## [v0.5.3](/fr/news/v0.5.3)

21 octobre 2026 · Application native fnOS qui s'intègre à la passerelle unifiée fnOS et connecte les administrateurs fnOS avec leur session fnOS ; les modules fonctionnels peuvent être activés ou désactivés.

## [v0.5.2](/fr/news/v0.5.2)

20 octobre 2026 · Le routage SNI permet à plusieurs services de partager le port 443, les Services Web peuvent remplacer nginx, les utilisateurs partagés gagnent TOTP et l'authentification unique, et une comparaison des performances avec haproxy + nginx.

## [v0.5.0](/fr/news/v0.5.0)

19 octobre 2026 · Journal d'audit, historique de configuration et restauration, passkeys, comptes en lecture seule, ACME HTTP-01, HTTP/3, protocole PROXY, métriques Prometheus globales, auto-diagnostic réseau et versions signées.
