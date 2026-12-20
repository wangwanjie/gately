# FAQ

## Faut-il se connecter aux serveurs du projet ?

Non. Gately ne se connecte à aucun serveur du projet et ne remonte aucune information sur l'appareil ; par défaut, il interroge anonymement GitHub pour les versions et les avis de sécurité, ce qui est désactivable, voir [Vérification automatique des mises à jour](/fr/docs/guide/install#update-check). Les adresses externes, comme la recherche de l'IP publique, utilisent des services publics tiers et se modifient dans les tâches correspondantes.

## Quels sont le compte et le mot de passe par défaut ?

Le compte par défaut est `admin` et le mot de passe par défaut `gately.cn`. Ce mot de passe est public : après une connexion avec le mot de passe par défaut, une boîte de dialogue de changement de mot de passe s'ouvre, et il faut choisir un nouveau mot de passe conforme aux règles (10 caractères minimum, pas un mot de passe faible courant, etc.) pour continuer. Si la variable d'environnement `GATELY_INITIAL_PASSWORD` a été définie lors du déploiement, c'est ce mot de passe qui s'applique ; s'il compte moins de 10 caractères ou n'est pas assez robuste, son changement est aussi exigé à la première connexion.

## Que faire si j'ai oublié le mot de passe administrateur ?

Exécutez `gately reset-password` sur le serveur (avec Docker : `docker exec -it gately gately reset-password`) et tapez `yes` pour confirmer. Le mot de passe redevient le mot de passe par défaut `gately.cn` ; une instance en cours d'exécution applique le changement en quelques secondes. Consultez [Réinitialiser le mot de passe et l'authentification à deux facteurs](/fr/docs/guide/install#reset).

## Que faire si j'ai perdu mon application d'authentification ?

Exécutez `gately reset-totp` sur le serveur (avec Docker : `docker exec -it gately gately reset-totp`) et confirmez. L'authentification à deux facteurs est désactivée : connectez-vous avec le mot de passe, puis réactivez-la.

## fnOS est-il pris en charge ?

Oui. Chaque version fournit des paquets fnOS hors ligne (`.fpk`) à installer manuellement depuis le Centre d'applications. Gately s'intègre à la passerelle unifiée fnOS : il s'ouvre depuis l'icône du bureau et fonctionne aussi via votre domaine fnOS distant. Activez « Connexion via fnOS » dans « Paramètres → Accès d'administration » et les administrateurs fnOS déjà connectés entrent directement, sans mot de passe ni code à deux facteurs. Consultez [Application native fnOS](/fr/docs/guide/install#fnos).

## OpenWrt / iStoreOS est-il pris en charge ?

Oui. Chaque version fournit des paquets OpenWrt : le `.ipk` pour OpenWrt 24.10 et antérieur (y compris iStoreOS), installé avec `opkg install`, et le `.apk` pour OpenWrt 25.12 et ultérieur, installé avec `apk add --allow-untrusted`. Le service démarre dès l'installation et conserve sa configuration dans `/etc/gately` ; pour mettre à jour, installez le nouveau paquet. Le binaire pèse environ 32 Mo, ce qui convient aux routeurs logiciels disposant d'un stockage confortable. Voir [OpenWrt](/fr/docs/guide/install#openwrt).

## Puis-je installer l’interface d’administration comme une application sur mon téléphone ou mon ordinateur ?

Oui. L’interface d’administration est une PWA : choisissez **Installer l’application** dans le menu utilisateur en haut à droite. Chrome, Edge et les navigateurs similaires affichent directement leur demande d’installation ; sur iPhone/iPad, suivez l’indication pour choisir « Sur l’écran d’accueil » dans le menu Partager de Safari, et sur Safari pour macOS utilisez Fichier → Ajouter au Dock. L’application installée s’ouvre depuis le bureau ou l’écran d’accueil dans sa propre fenêtre, avec les fichiers statiques en cache sur l’appareil ; si Gately est injoignable (hors ligne, redémarrage), une page d’information s’affiche puis revient à la page d’origine dès le retour de la connexion.

Les navigateurs n’autorisent l’installation que pour les pages HTTPS (sauf `localhost`). Si vous y accédez en HTTP, configurez d’abord une écoute HTTPS dans les Paramètres ou passez par un proxy inverse HTTPS. Avec une entrée de sécurité activée, l’application installée démarre depuis l’entrée : elle fonctionne même si les applications de l’écran d’accueil iOS ne partagent pas les cookies avec Safari ; réinstallez-la après avoir changé l’entrée.

## J’ai plusieurs instances Gately ouvertes. Comment distinguer les onglets du navigateur ?

Le titre de l’onglet a la forme « Nom de la page - Nom du serveur - Gately ». Le nom du serveur se définit en haut de la page **Vue d’ensemble** ; à défaut, le nom d’hôte est utilisé, et un nom trop long est tronqué. La page de connexion n’affiche pas le nom du serveur. Donnez à chaque instance un nom facile à reconnaître (par exemple `home-nas` ou `vps-hk`) et les onglets d’une même page se distinguent d’un coup d’œil.

## Que signifie « Données en retard » sur la vue d’ensemble ?

La vue d’ensemble s’actualise toutes les 3 secondes. Lorsqu’aucune actualisation n’a réussi depuis plus de deux cycles, « Données en retard » apparaît à côté de « Mis à jour », le voyant cesse de clignoter et le survol affiche l’heure de la dernière actualisation réussie ; si le navigateur est hors ligne, « Hors ligne » s’affiche. Dès le retour du réseau, la page s’actualise immédiatement et l’indication disparaît. Tant qu’elle est affichée, les valeurs de la page restent figées à la dernière actualisation réussie : vérifiez le réseau et que Gately fonctionne.

## Pourquoi recommander `--network host` ?

La redirection de ports, STUN et les services Web écoutent directement sur les ports de l'hôte. Avec le réseau bridge, il faut publier soi-même chaque port utilisé.

## D'où viennent les programmes de Tailscale, frp et cloudflared ?

Ces modules supervisent les programmes externes officiels, que Gately n'embarque pas. La carte « Installation en ligne » de chaque page de module télécharge la dernière version ou une version précise, accepte un proxy de téléchargement propre et permet de revenir à l'ancienne version si la mise à jour pose problème, ainsi que de désinstaller le programme ou de rétablir les valeurs par défaut ; voir [Installation, mise à jour et retour arrière en ligne](/fr/docs/modules/tunnels#install). L'installation en ligne de Tailscale fonctionne uniquement sous Linux. Vous pouvez aussi placer les programmes vous-même ; consultez [Configuration et options d'exécution](/fr/docs/guide/configuration) pour l'emplacement.

## Ma règle STUN est activée mais je ne peux toujours pas me connecter de l'extérieur

Si l'interface WAN de votre routeur se trouve derrière un NAT de niveau opérateur (100.64.0.0/10), les hôtes extérieurs ne peuvent pas atteindre le port traversé. C'est une limite du réseau lui-même. Utilisez plutôt [Tailscale / frp / tunnel Cloudflare](/fr/docs/modules/tunnels).

## Comment signaler un problème ou contribuer ?

Ouvrez un ticket sur [GitHub Issues](https://github.com/wangwanjie/gately/issues). Les conventions de développement figurent dans [Contribuer](/fr/docs/guide/contributing).

Posez vos questions d'utilisation dans [GitHub Discussions Q&A](https://github.com/wangwanjie/gately/discussions/categories/q-a) pour que les réponses restent faciles à retrouver ; pour discuter en direct, rejoignez le groupe Telegram [t.me/gately_chat](https://t.me/gately_chat).
