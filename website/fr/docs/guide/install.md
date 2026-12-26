# Installation

## Docker

Image : `ghcr.io/wangwanjie/gately`, également publiée sur Docker Hub sous `vanjayak/gately` (la même image avec les mêmes tags), disponible pour amd64, arm64 et arm/v7. Si GHCR est difficile d'accès, remplacez le nom de l'image ci-dessous par `vanjayak/gately:latest` ; les miroirs de registre Docker fonctionnent aussi.

```bash
docker run -d --name gately --network host --cap-add NET_ADMIN \
  -v ./gately-data:/etc/gately \
  ghcr.io/wangwanjie/gately:latest
```

Pour gérer Docker depuis Gately, ajoutez `-v /var/run/docker.sock:/var/run/docker.sock` à la commande.

### Docker Compose

```yaml
services:
  gately:
    image: ghcr.io/wangwanjie/gately:latest
    container_name: gately
    restart: unless-stopped
    # La redirection de ports, la traversée STUN et les services Web écoutent directement sur les ports de l'hôte
    network_mode: host
    # La prévention d'intrusion écrit les bannissements dans le pare-feu de l'hôte (à supprimer si inutile)
    cap_add:
      - NET_ADMIN
    volumes:
      # Dossier de configuration (JSON en clair, peut être versionné avec git ; ssl.json contient les clés privées des certificats)
      - ./data:/etc/gately
      # Gestion de Docker : décommentez la ligne suivante si besoin
      # - /var/run/docker.sock:/var/run/docker.sock
    environment:
      - TZ=Europe/Paris
    # Limite la taille du journal du conteneur (docker logs) ; Docker ne fixe aucune limite par défaut
    logging:
      options:
        max-size: "10m"
        max-file: "3"
```

`--cap-add NET_ADMIN` et `cap_add` permettent à la [prévention d'intrusion](/fr/docs/modules/guard) d'écrire les bannissements dans le pare-feu nftables de l'hôte. Vous pouvez les retirer ; les bannissements s'appliquent alors toujours aux services de Gately.

L'image embarque `sh`, `bash` et `curl` : les scripts de notification courants fonctionnent donc sans configuration supplémentaire.

## Debian / Ubuntu (apt) {#apt}

Debian, Ubuntu et leurs dérivées (amd64, arm64, armhf, riscv64) peuvent installer Gately depuis le dépôt apt. Une seule commande ajoute le dépôt et installe Gately :

```bash
curl -fsSL https://gately.cn/apt/setup.sh | sudo sh
```

Le script enregistre la clé publique de signature du dépôt dans `/etc/apt/keyrings/gately.gpg`, écrit `/etc/apt/sources.list.d/gately.list`, puis exécute `apt-get install gately`. Avec la variable d'environnement `GATELY_NO_INSTALL=1` (`curl ... | sudo GATELY_NO_INSTALL=1 sh`), seul le dépôt est ajouté. Vous pouvez aussi l'ajouter à la main :

```bash
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://gately.cn/apt/gately.gpg | sudo tee /etc/apt/keyrings/gately.gpg >/dev/null
echo "deb [signed-by=/etc/apt/keyrings/gately.gpg] https://gately.cn/apt stable main" | sudo tee /etc/apt/sources.list.d/gately.list
sudo apt update && sudo apt install gately
```

- Après l'installation, le service systemd `gately` est enregistré, démarre immédiatement et se lance au démarrage ; l'interface d'administration est à `http://<adresse du serveur>:16680`. Le programme se trouve dans `/usr/bin/gately` et le dossier de configuration est `/etc/gately` ; consultez l'état et les journaux avec `systemctl status gately` et `journalctl -u gately` ;
- Mise à niveau : `sudo apt update && sudo apt upgrade`. Un service en cours d'exécution redémarre automatiquement, et un service dont vous avez désactivé le démarrage automatique le reste. Vous pouvez aussi [mettre à niveau en ligne](#online-upgrade) depuis la page À propos ;
- Désinstallation : `sudo apt remove gately` arrête le service et supprime le programme. Le dossier de configuration `/etc/gately` contient les clés privées des certificats et tous les réglages ; `apt remove` et `apt purge` le conservent, et `sudo rm -rf /etc/gately` le supprime lorsque vous n'en avez plus besoin ;
- Pour éviter d'ajouter le dépôt, téléchargez `gately_<version>_linux_<architecture>.deb` depuis le groupe Debian / Ubuntu de la [page de téléchargement](/fr/download) (`arm` correspond à armhf) et installez-le avec `sudo apt install ./gately_<version>_linux_amd64.deb` ;
- Si vous aviez enregistré un service avec `gately service install`, l'installation vous invite à supprimer `/etc/systemd/system/gately.service` ; tant que ce fichier existe, il est prioritaire et continue de lancer le programme à son emplacement d'origine ;
- Les environnements sans systemd, comme les conteneurs et WSL, reçoivent uniquement le programme ; lancez `gately -c /etc/gately` vous-même.

Le dépôt ne garde que les 3 versions les plus récentes par architecture. Pour revenir à une version plus ancienne, téléchargez le `.deb` depuis [GitHub Releases](https://github.com/wangwanjie/gately/releases) et installez-le.

## Binaire

1. Récupérez l'archive de votre plateforme sur la [page de téléchargement](/fr/download) : Linux (amd64 / arm64 / arm / mips / mipsle / riscv64), macOS, Windows ou FreeBSD.
2. Extrayez-la puis lancez :

```bash
./gately -c /etc/gately
```

### Démarrage automatique (gately service) {#service}

Après extraction, placez le binaire à son emplacement définitif (le service pointe vers le chemin de l'exécutable actuel), puis lancez :

```bash
sudo ./gately service install
```

Sous Windows, lancez `.\gately.exe service install` dans un terminal administrateur. Linux reçoit une unité systemd, macOS un démon launchd (ajoutez `-user` pour enregistrer un élément d'ouverture de session de l'utilisateur courant sans sudo) et Windows un service système ; Gately démarre aussitôt et est relancé après un plantage. Le répertoire de configuration par défaut est `/etc/gately`, `/usr/local/etc/gately` ou `%ProgramData%\Gately` ; `-c` en indique un autre, `-listen` l'adresse d'écoute de l'interface d'administration et `-no-start` enregistre le service sans le démarrer. Gérez-le ensuite avec `gately service uninstall|start|stop|restart|status` ; la désinstallation conserve le répertoire de configuration.

Pour personnaliser le fichier d'unité, utilisez plutôt le modèle systemd ci-dessous.

### systemd

Le dépôt fournit un fichier de service complet, [deploy/systemd/gately.service](https://github.com/wangwanjie/gately/blob/main/deploy/systemd/gately.service), qui accorde déjà les capacités nécessaires pour écouter sur les ports bas :

```bash
sudo install -m 0755 gately /usr/local/bin/gately
sudo install -m 0644 gately.service /etc/systemd/system/gately.service
sudo systemctl daemon-reload && sudo systemctl enable --now gately
```

### OpenWrt {#openwrt}

Chaque version fournit des paquets OpenWrt qui contiennent le binaire, le script de démarrage procd et une règle qui conserve votre configuration lors des mises à jour du firmware :

- OpenWrt 24.10 et antérieur (y compris iStoreOS et les autres firmwares basés sur 24.10) utilisent le `.ipk`, à installer avec `opkg install` ;
- OpenWrt 25.12 et ultérieur utilisent le `.apk`, à installer avec `apk add --allow-untrusted` (les paquets ne sont pas signés, l'option `--allow-untrusted` est donc obligatoire).

Exécutez `grep DISTRIB_ARCH /etc/openwrt_release` pour connaître l'architecture de l'appareil, puis choisissez le paquet dans le groupe OpenWrt de la [page de téléchargement](/fr/download) :

| DISTRIB_ARCH | Paquet |
| --- | --- |
| `x86_64` | `gately_<version>_openwrt_amd64` |
| `aarch64_*` | `gately_<version>_openwrt_arm64` |
| `arm_cortex-a*_*` (ARMv7 avec VFP / NEON) | `gately_<version>_openwrt_arm` |
| `mipsel_*` | `gately_<version>_openwrt_mipsle` |
| `mips_*` | `gately_<version>_openwrt_mips` |
| `riscv64_*` | `gately_<version>_openwrt_riscv64` |

```bash
cd /tmp
# OpenWrt 24.10 / iStoreOS (exemple pour x86_64)
opkg install ./gately_<version>_openwrt_amd64.ipk
# OpenWrt 25.12
apk add --allow-untrusted ./gately_<version>_openwrt_amd64.apk
```

- Le service est activé au démarrage et lancé dès l'installation ; l'interface d'administration est accessible à `http://<adresse du routeur>:16680`. La configuration se trouve dans `/etc/gately` et est conservée lors des mises à jour du firmware (sysupgrade) ;
- Mise à niveau : téléchargez le paquet plus récent et relancez `opkg install` ou `apk add --allow-untrusted` ; votre configuration est conservée. Si vous avez désactivé le lancement au démarrage, il reste désactivé après la mise à niveau ;
- Désinstallation : `opkg remove gately` ou `apk del gately`. Le répertoire de configuration est conservé ; exécutez `rm -rf /etc/gately` pour le supprimer aussi ;
- L'architecture de l'appareil est vérifiée avant l'installation. En cas de non-correspondance, opkg interrompt l'installation. L'apk d'OpenWrt 25.12 poursuit l'installation : si un gately fonctionnel est déjà installé (mise à niveau ou réinstallation), le programme existant est conservé, le service reste dans son état et un message l'indique ; lors d'une première installation, le paquet est installé mais le service reste arrêté : exécutez alors `apk del gately` et installez le bon paquet ;
- Pour intégrer les paquets à une image de firmware ou installer depuis un dossier hors ligne, ne placez dans ce dossier que le paquet gately correspondant à l'architecture de l'appareil (`luci-app-gately` est commun à toutes les architectures et peut y figurer) ;
- Le binaire pèse environ 32 Mo et requiert autant d'espace libre (vérifiez avec `df -h /overlay`), ce qui convient aux routeurs logiciels x86, aux boîtiers ARM64 et aux autres appareils dotés d'un stockage confortable ; les routeurs avec 16 Mo / 32 Mo de mémoire flash sont trop petits ;
- Le paquet arm nécessite un ARMv7 avec unité de calcul en virgule flottante matérielle. Les appareils ARMv5 / ARMv6 et les cœurs sans FPU comme `arm_cortex-a9` ne sont pas encore pris en charge.

Vous pouvez aussi déployer manuellement : téléchargez l'archive Linux et utilisez le script de démarrage procd [deploy/openwrt/gately.init](https://github.com/wangwanjie/gately/blob/main/deploy/openwrt/gately.init) :

```bash
cp gately /usr/bin/gately && chmod +x /usr/bin/gately
cp gately.init /etc/init.d/gately && chmod +x /etc/init.d/gately
/etc/init.d/gately enable && /etc/init.d/gately start
```

#### Application LuCI {#openwrt-luci}

Chaque version fournit aussi une application LuCI indépendante de l'architecture, `luci-app-gately_<version>_openwrt_all.ipk` / `.apk`. Installez-la après Gately :

```bash
# OpenWrt 24.10 / iStoreOS
opkg install ./luci-app-gately_<version>_openwrt_all.ipk
# OpenWrt 25.12
apk add --allow-untrusted ./luci-app-gately_<version>_openwrt_all.apk
```

Ouvrez ensuite **Services → Gately** dans LuCI pour :

- voir l'état du service, la version, la mémoire utilisée et le démarrage automatique ;
- démarrer, arrêter et redémarrer le service, et activer ou désactiver le démarrage automatique ;
- ouvrir l'interface d'administration de Gately en un clic, avec l'entrée sécurisée des paramètres globaux déjà incluse dans le lien ;
- définir le port de l'interface d'administration. Il est enregistré dans `/etc/config/gately` et, s'il est renseigné, remplace le port de l'adresse d'écoute des paramètres globaux de Gately (la partie hôte, comme une adresse de boucle locale ou du LAN, est conservée), ce qui dépanne quand l'interface est inaccessible à cause d'un conflit de port ou d'un mauvais port ; laissez-le vide pour suivre les paramètres globaux.
- définir l'entrée de sécurité. Si elle est renseignée, elle remplace l'entrée de sécurité des paramètres globaux de Gately et les visiteurs doivent d'abord ouvrir ce chemin pour atteindre la page de connexion ; laissez-la vide pour suivre les paramètres globaux. La page affiche toujours l'entrée en vigueur, et une entrée modifiée dans Gately est enregistrée et prend effet une fois ce champ vidé.

Tout le reste se configure toujours dans l'interface d'administration de Gately. L'application suit la langue de LuCI et est traduite en chinois simplifié et traditionnel, anglais, japonais, coréen, allemand, français, espagnol, russe et portugais (Brésil). Pour désinstaller, supprimez d'abord `luci-app-gately` (`opkg remove luci-app-gately` ou `apk del luci-app-gately`), puis gately.

## Homebrew (macOS / Linux) {#homebrew}

Sur macOS (Apple silicon et Intel) et Linux (x86_64 / arm64), Gately peut être installé avec Homebrew et exécuté comme service en arrière-plan :

```bash
brew install vanjayak/tap/gately
brew services start gately
```

- `brew services` exécute Gately sous votre utilisateur, le lance à l'ouverture de session et le relance après un plantage. L'interface d'administration est à `http://localhost:16680` ; le compte par défaut est `admin` avec le mot de passe `gately.cn`.
- Le répertoire de configuration est `$(brew --prefix)/var/gately` et la sortie du service est écrite dans `$(brew --prefix)/var/log/gately.log`. Pour l'exécuter sans le service, lancez `gately -c "$(brew --prefix)/var/gately"`.
- La formule installe le même binaire que la page des versions ; la version macOS est signée avec un Developer ID et notariée par Apple.
- Pour mettre à niveau, exécutez `brew upgrade gately`, puis `brew services restart gately` ; votre configuration est conservée. La mise à niveau en ligne et « Téléverser un paquet de mise à niveau » de la page À propos ne s'appliquent pas aux installations Homebrew et vous renvoient vers brew.
- Pour désinstaller, exécutez `brew services stop gately` et `brew uninstall gately`. Le répertoire de configuration est conservé ; supprimez-le vous-même lorsque vous n'en avez plus besoin.
- Sous macOS, un utilisateur ordinaire peut écouter sur des ports comme 80 et 443. Sous Linux, les ports inférieurs à 1024 nécessitent une capability ; relancez cette commande après chaque mise à niveau :

```bash
sudo setcap cap_net_bind_service=+ep "$(readlink -f "$(brew --prefix)/opt/gately/bin/gately")"
```

Pour l'exécuter en root, enregistrez un service système avec `sudo gately service install` (voir [Démarrage automatique](#service)). Le service pointe vers `$(brew --prefix)/opt/gately/bin/gately`, qui ne change pas d'une version à l'autre, et continue donc de fonctionner après les mises à niveau. Le répertoire Homebrew appartient à votre utilisateur, la commande signale donc un risque d'élévation de privilèges ; `brew services` convient mieux à la plupart des installations.

## Application native fnOS {#fnos}

Chaque version fournit des paquets hors ligne pour fnOS : `gately_<version>_fnos_x86.fpk` (Intel / AMD) et `gately_<version>_fnos_arm.fpk` (ARM). Ils ne figurent pas dans le Centre d'applications officiel ; installez-les donc manuellement :

1. Récupérez le `.fpk` correspondant à l'architecture de votre appareil sur la [page de téléchargement](/fr/download#fnos) ;
2. Dans fnOS, ouvrez « Centre d'applications → Installation manuelle » (le bouton en bas à gauche), sélectionnez le fichier et terminez l'assistant ;
3. Cliquez sur l'icône Gately du bureau fnOS pour ouvrir l'interface d'administration.

### Intégration à la passerelle unifiée fnOS

L'icône du bureau ouvre l'interface d'administration via la passerelle unifiée fnOS, sous `/app/gately/` sur l'adresse que vous utilisez pour fnOS, avec le même point d'entrée. L'adresse du réseau local comme votre domaine fnOS distant fonctionnent, sans avoir à ouvrir ni rediriger le port 16680.

L'accès via la passerelle est contrôlé par fnOS, et seuls les administrateurs fnOS peuvent l'ouvrir. Le chemin d'accès secret et « Accès réseau local uniquement » s'appliquent uniquement à l'accès direct sur le port 16680. Sur le réseau local, `http://<adresse du NAS>:16680` reste accessible.

Lorsqu'un site du même Gately sert de proxy à l'interface fnOS, vous pouvez aussi ouvrir Gately depuis l'icône du bureau et vous connecter sans réglage supplémentaire. Les versions v0.8.1 et antérieures restent sur la page de connexion : activez-y « Transmettre les cookies d'administration » dans les options de backend de ce site.

### Connexion avec votre session d'administrateur fnOS

Activez « Connexion via fnOS » dans « Paramètres → Accès d'administration » et les administrateurs déjà connectés à fnOS entrent dans Gately directement depuis l'icône du bureau, sans mot de passe ni code à deux facteurs :

- Seuls les administrateurs fnOS sont connectés automatiquement, en tant qu'administrateur Gately ; les utilisateurs fnOS ordinaires saisissent toujours un nom d'utilisateur et un mot de passe ;
- Cela s'applique uniquement à l'accès via la passerelle unifiée ; l'accès direct sur le port 16680 exige toujours une connexion normale ;
- Après une déconnexion, Gately ne vous reconnecte pas silencieusement : la page de connexion affiche à la place un bouton « Se connecter avec le compte fnOS &lt;nom&gt; » ;
- Ce réglage est désactivé par défaut et n'apparaît que dans le paquet fnOS.

### Remarques

- L'application s'exécute en `root` afin de pouvoir écouter sur 80/443, gérer Docker via `docker.sock` et ouvrir un vrai terminal Web. Installez-la uniquement sur un NAS que vous contrôlez.
- La configuration se trouve dans le répertoire `var` de l'application et est conservée lors de la désinstallation, sauf si vous choisissez « tout supprimer » dans l'assistant de désinstallation.
- Le paquet ajoute aussi une commande `/usr/local/bin/gately` pour `gately ctl`, `gately mcp` et `gately reset-password`.
- Le port 16680 est partagé avec l'image Docker. Arrêtez le conteneur `gately` avant de démarrer l'application native.

## Première connexion

L'interface d'administration écoute par défaut sur le port `16680`, avec le compte par défaut `admin` et le mot de passe par défaut `gately.cn`. Pour un déploiement automatisé, la variable d'environnement `GATELY_INITIAL_PASSWORD` permet de fixer un autre mot de passe initial.

Le mot de passe par défaut est public. Lors d'une connexion avec le mot de passe par défaut ou un mot de passe trop faible, une boîte de dialogue de changement de mot de passe impossible à fermer s'ouvre d'abord ; il faut choisir un nouveau mot de passe conforme aux règles (10 à 72 octets, pas un mot de passe faible courant, sans gately ni le nom d'utilisateur, etc.) pour continuer, voir [Modèle de sécurité](/fr/docs/guide/security). « À quoi servira Gately ? » s'affiche ensuite : vous pouvez choisir plusieurs scénarios d'usage (publier des services internes, redirection de ports, DNS dynamique, réseau entre sites, partage de fichiers, point d'entrée VPS, etc.) pour ne garder que les modules concernés ; après l'enregistrement, Gately redémarre automatiquement une fois. Si vous ignorez cette étape ou choisissez « Toutes les fonctions », tous les modules sont conservés, et vous pouvez aussi les ajuster ensuite dans « Paramètres → Modules ». Une fois sur la vue d'ensemble, la liste « Premiers pas » en haut indique les étapes suivantes selon les scénarios choisis, par exemple publier le premier site, activer HTTPS, ajouter un domaine dynamique, activer l'authentification à deux facteurs ou une passkey, lancer l'auto-diagnostic réseau, importer la configuration existante et configurer les notifications ; les éléments terminés sont cochés automatiquement.

## Réinitialiser le mot de passe et l'authentification à deux facteurs {#reset}

En cas d'oubli du mot de passe administrateur ou de perte de l'application d'authentification (TOTP), réinitialisez-les avec une commande sur le serveur qui exécute Gately. La commande doit lire et écrire le répertoire de configuration, ce qui revient à disposer d'un accès au serveur ; elle ne peut donc pas être utilisée à travers le réseau :

- `gately reset-password` : rétablit le mot de passe administrateur par défaut `gately.cn` ; `-p <nouveau mot de passe>` permet de définir directement un nouveau mot de passe ;
- `gately reset-totp` : désactive l'authentification à deux facteurs de l'administrateur ; vous pourrez la réactiver après vous être connecté.

Avant d'agir, la commande affiche le nom d'utilisateur de l'administrateur et l'opération prévue, puis demande de taper `yes` pour confirmer, afin d'éviter les erreurs ; dans un script ou tout autre environnement non interactif, ajoutez `-y` pour passer la confirmation. Une instance Gately en cours d'exécution applique le changement en quelques secondes, sans redémarrage ; sinon, il s'applique au prochain démarrage. Après la réinitialisation, toutes les sessions ouvertes sont invalidées et les verrouillages dus aux échecs de connexion sont levés ; le nom d'utilisateur, les passkeys, les comptes en lecture seule et le reste de la configuration restent inchangés.

| Mode d'installation | Commande |
| --- | --- |
| Docker | `docker exec -it gately gately reset-password` |
| systemd / apt | `sudo gately reset-password` |
| OpenWrt / iStoreOS | `gately reset-password` |
| fnOS | `sudo gately reset-password` |
| Autres | `./gately reset-password -c <répertoire de configuration>` |

Sans `-c`, la commande cherche successivement dans `GATELY_CONFIG_DIR`, dans `data` sous le répertoire courant, dans `/etc/gately` et dans le répertoire de configuration du paquet fnOS `/var/apps/gately/var/config`, et affiche le répertoire utilisé. Chaque réinitialisation est consignée dans le journal système et dans le journal d'audit.

## Mise à niveau

### Vérification automatique des mises à jour et alertes de sécurité {#update-check}

Par défaut, Gately interroge GitHub toutes les 12 heures pour lire la liste des versions de Gately et les [avis de sécurité publiés](https://github.com/wangwanjie/gately/security/advisories), et recherche la dernière version des programmes gérés installés en ligne (frp, tunnel Cloudflare, Tailscale, NetBird, File Browser). Toutes les requêtes sont des GET anonymes et ne transmettent aucune information sur l'appareil, la configuration ou l'utilisation.

- **Nouvelle version** : un bandeau apparaît en haut de l'interface ; vous pouvez consulter les notes de version ou ignorer cette version ;
- **Mise à jour de sécurité** : si la version actuelle se trouve dans la plage concernée d'un avis, ou si une version plus récente comporte une section de correctifs de sécurité dans ses notes, un bandeau rouge en haut liste les avis et versions concernés. Une alerte de sécurité ne peut être reportée que de 24 heures et réapparaît aussitôt qu'un nouveau problème de sécurité survient ;
- **Notifications** : une nouvelle version ou un nouveau problème de sécurité publie l'événement `system.update` / `system.security`, et une nouvelle version d'un programme géré publie `program.update`. Ajoutez une règle avec le modèle « Mises à jour » dans [Notifications](/fr/docs/modules/notify) pour les recevoir. Chaque version et chaque problème de sécurité ne sont notifiés qu'une fois, même après un redémarrage.

Le résultat est enregistré dans `update-check.json` du répertoire de configuration et réévalué pour la nouvelle version après une mise à jour, sans nouvelle vérification. La première vérification a lieu environ 3 minutes après le démarrage (ou attend que 12 heures se soient écoulées depuis la dernière réussie) et, en cas d'échec, est relancée au bout d'une heure ; GitHub est contacté via le proxy de mise à jour décrit plus bas. Vous pouvez la désactiver dans la page À propos ; GitHub n'est alors contacté que lorsque vous cliquez sur « Rechercher des mises à jour ». La vérification automatique se contente d'avertir : elle ne télécharge ni n'installe rien. Le bouton **Rechercher des mises à jour** n'est affiché qu'aux administrateurs ; les comptes en lecture seule et les jetons d'API n'ayant que des droits de lecture qui appellent l'API de vérification reçoivent le dernier résultat sans contacter GitHub.

### Mise à niveau en ligne {#online-upgrade}

Les installations binaires Linux (systemd, conteneurs LXC de PVE, OpenWrt déployé manuellement, etc.) peuvent être mises à niveau en ligne depuis la page À propos de l'interface d'administration : cliquez sur « Rechercher des mises à jour », puis sur « Mettre à niveau » si une nouvelle version est disponible. Cela fonctionne aussi pour les conteneurs LXC créés dans PVE à partir de l'image OCI, sans les supprimer ni les recréer. Gately va :

1. Télécharger depuis GitHub le `gately_<version>_linux_<architecture>.tar.gz` de cette plateforme ;
2. Télécharger `checksums.txt` et `checksums.txt.minisig` de la même version, vérifier la signature avec la clé publique intégrée au programme, puis vérifier le SHA-256. Une signature invalide ou provenant d'une clé inconnue fait refuser la mise à niveau ; les versions publiées avant l'introduction de la signature n'ont pas de fichier de signature et se mettent à niveau avec un avertissement indiquant qu'elles ne sont pas signées (voir [Vérifier les versions](/fr/docs/guide/verify)) ;
3. Tester le nouveau binaire avec `-version` pour s'assurer qu'il s'exécute sur cette machine ;
4. Remplacer l'exécutable et redémarrer avec les mêmes arguments, en conservant la version précédente sous `gately.old` dans le même répertoire.

Tout se déroule dans une boîte de dialogue : elle affiche d’abord les notes de version, puis, une fois la mise à niveau lancée, l’étape en cours, la progression et la vitesse du téléchargement. Tant que le binaire n’est pas remplacé (récupération, téléchargement et vérification), vous pouvez cliquer sur « Annuler la mise à niveau » à tout moment ; le binaire actuel reste intact.

Si GitHub est difficile à joindre, définissez un **proxy de mise à jour** sur la page À propos. Il prend en charge `http://`, `https://` et `socks5://`, et la recherche comme le téléchargement passent par lui. Vide, Gately se connecte directement et tient toujours compte de la variable d'environnement `HTTPS_PROXY`.

Sans accès à Internet, récupérez le tar.gz sur la [page de téléchargement](/fr/download) et cliquez sur « Téléverser un paquet de mise à niveau » dans la page À propos. Toute version est acceptée, ce qui permet aussi de revenir à une version antérieure.

Gately installé depuis le paquet OpenWrt `.ipk` / `.apk` peut aussi se mettre à jour en ligne : il télécharge `gately_<version>_openwrt_<architecture>.ipk` ou `.apk`, vérifie la signature et le SHA-256 comme ci-dessus, puis confie le paquet à `opkg install` ou `apk add --allow-untrusted`. Le script du paquet redémarre le service, la version enregistrée par le gestionnaire de paquets reste correcte et la configuration est conservée. Ces installations n'ont pas de « Téléverser un paquet de mise à jour » ; hors ligne, téléchargez le paquet et installez-le avec le gestionnaire de paquets.

Gately installé depuis un paquet deb ([dépôt apt](#apt) ou `.deb` téléchargé) peut aussi se mettre à jour en ligne : il télécharge `gately_<version>_linux_<architecture>.deb`, vérifie la signature et le SHA-256 comme ci-dessus, puis confie le paquet à `dpkg -i`. Le service redémarre automatiquement après l'installation, la version enregistrée par apt correspond à la version en cours d'exécution et la configuration est conservée. Ces installations n'ont pas non plus de « Téléverser un paquet de mise à jour » ; hors ligne, téléchargez le `.deb` et installez-le avec `sudo apt install ./<nom du fichier>`.

Les [versions personnalisées](/fr/docs/modules/#custom-build) ne proposent pas la mise à niveau en ligne : elle télécharge l'édition complète et réinstallerait les modules retirés. À chaque nouvelle version, régénérez le build sur [build.gately.cn](https://build.gately.cn) avec les mêmes options (le lien de la page À propos les reprend), puis téléversez le paquet de mise à niveau ; pour une image Docker personnalisée, tirez simplement le nouveau tag.

La mise à niveau en ligne ne s'exécute que sur action d'un administrateur ; Gately ne télécharge ni n'installe jamais de version de lui-même. Si la nouvelle version ne démarre pas, revenez en arrière manuellement avec la copie conservée (exemple avec systemd) :

```bash
mv /usr/local/bin/gately.old /usr/local/bin/gately
systemctl restart gately
```

Si vous avez accordé au binaire l'accès aux ports bas avec `setcap`, relancez `setcap` après la mise à niveau.

### Autres déploiements

- Docker : `docker pull` de la nouvelle image, puis recréation du conteneur (en conservant le dossier de configuration monté) ;
- fnOS : installez manuellement le `.fpk` plus récent depuis le Centre d'applications ; votre configuration est conservée ;
- Debian / Ubuntu (apt) : `sudo apt update && sudo apt upgrade` ; votre configuration est conservée (voir [Debian / Ubuntu](#apt)) ;
- Homebrew : exécutez `brew upgrade gately`, puis `brew services restart gately` ; votre configuration est conservée (voir [Homebrew](#homebrew)) ;
- Paquets OpenWrt : téléchargez le `.ipk` / `.apk` plus récent et exécutez `opkg install` / `apk add --allow-untrusted` ; votre configuration est conservée (voir [OpenWrt](#openwrt)) ;
- Windows, macOS, FreeBSD : remplacez l'exécutable et redémarrez le service.

Avant de mettre à niveau, exportez une sauvegarde de la configuration ou conservez le dossier de configuration dans git. Les archives et images téléchargées peuvent être vérifiées selon [Vérifier les versions](/fr/docs/guide/verify).

## Héberger une démo en ligne {#demo}

`gately -demo` (ou `GATELY_DEMO=1`) démarre une instance de démonstration en lecture seule. Aucun service du plan de données ne démarre et le processus n'écoute que sur le port d'administration. La page de connexion propose un compte de démonstration en un clic et un bandeau en haut de page l'indique. Pour tous les comptes, les écritures, le terminal web, la gestion de Docker, l'accès aux fichiers, l'exécution de scripts, les mises à jour en ligne, la restauration de sauvegardes et toute requête sortante sont indisponibles, et les données reviennent chaque heure à l'instantané du démarrage. Générez les données avec `go run ./tools/demo -out <répertoire>` ; elles n'utilisent que des adresses et domaines réservés à la documentation. Le dossier `deploy/demo` du dépôt contient les fichiers de déploiement Docker. Utilisez un répertoire de configuration dédié pour une instance de démo ; si ce même répertoire est ensuite démarré normalement, le compte `demo` qui a encore le mot de passe public est supprimé automatiquement.
