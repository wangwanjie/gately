# Haute disponibilité

Gately n'intègre pas de fonction de cluster. Pour éviter un point de défaillance unique, vous pouvez utiliser deux Gately avec [keepalived](https://www.keepalived.org/) en mode actif/passif : keepalived fait basculer une adresse IP virtuelle (VIP) entre les deux machines, et la redirection de ports du routeur ou le DNS pointe vers cette VIP. Si le nœud principal tombe en panne, la VIP passe au nœud de secours en quelques secondes. Vous pouvez aussi remplacer keepalived par un répartiteur de charge existant (HAProxy, répartiteurs de charge des fournisseurs cloud, etc.).

La mise en place comporte trois parties :

1. **Contrôle de santé** : `/api/health` indique à keepalived ou au répartiteur de charge si cette machine peut continuer à servir ;
2. **Synchronisation de la configuration** : le nœud principal copie périodiquement la configuration partagée (sites, redirection de ports, etc.) vers le nœud de secours, qui l'applique à son redémarrage grâce à la [configuration déclarative](/fr/docs/guide/configuration#apply) ;
3. **Certificats** : le nœud de secours [récupère les certificats](/fr/docs/modules/ssl#url) auprès du nœud principal ; seul le nœud principal les émet et les renouvelle.

## Contrôle de santé {#health}

`GET /api/health` ne demande aucune connexion. Quand la machine fonctionne normalement, il renvoie 200 et `{"status":"ok"}` ; sinon 503 et `{"status":"unavailable"}`. La réponse ne contient aucune autre information.

- Par défaut, il vérifie le service Web, la redirection de ports et l'aiguillage par protocole (les modules désactivés sont ignorés) ; si un module n'arrive pas à démarrer une écoute (port occupé, certificat invalide, etc.), la machine est considérée indisponible, comme pour l'état rouge de la page d'aperçu.
- `?modules=webservice,portforward` ne vérifie que les modules listés ; un module listé qui est désactivé ou inexistant rend la machine indisponible. Avec `?modules=` vide, seuls le processus et l'interface d'administration sont vérifiés. Sans connexion, seuls `webservice`, `portforward` et `protoroute` peuvent être listés et les autres modules renvoient 400 ; avec un jeton d'API valide ou une session connectée, tout module peut être listé (par ex. `?modules=webservice,frp`).
- L'API passe par le port d'administration : les bannissements, l'accès limité au réseau local et le port d'administration masqué s'appliquent donc normalement. Si une [« Entrée sécurisée »](/fr/docs/guide/hardening) est définie, la requête doit porter un [jeton d'API](/fr/docs/reference/api) valide (`Authorization: Bearer gtl_xxxx`) ; il est recommandé de créer un jeton dédié avec uniquement la permission de lecture « Métriques (Prometheus) ».

```bash
curl -fsS http://127.0.0.1:16680/api/health
```

Dans Docker Compose, il peut servir de contrôle de santé du conteneur (l'image inclut curl) :

```yaml
services:
  gately:
    healthcheck:
      test: ["CMD", "curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:16680/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

Docker se contente de marquer le conteneur comme unhealthy, sans le redémarrer automatiquement ; pour un redémarrage automatique, associez-le à un outil comme autoheal.

## Étapes du déploiement

L'exemple suivant utilise deux hôtes du réseau local : nœud principal `192.168.1.11`, nœud de secours `192.168.1.12`, VIP `192.168.1.10`, interface `eth0`, port d'administration par défaut 16680.

### 1. Installer Gately sur chaque machine

Installez Gately sur chacune et effectuez la première connexion ; le compte administrateur, les jetons d'API et les paramètres globaux sont indépendants sur chaque machine. Avec Docker, `network_mode: host` est recommandé, ou au moins la publication des ports du plan de données (80, 443, etc.) sur toutes les adresses de l'hôte.

Laissez vide l'adresse d'écoute du service Web (toutes les adresses) et ne saisissez ni la VIP ni l'IP d'une machine précise : le nœud de secours doit pouvoir écouter même sans la VIP, sinon le contrôle de santé restera en permanence indisponible. Pour les backends des sites, saisissez une adresse accessible depuis les deux machines ; `127.0.0.1` ne convient que si le service backend existe sur les deux.

### 2. Synchronisation de la configuration

Ne modifiez la configuration partagée que sur le nœud principal. Le script suivant s'exécute sur le nœud principal, compare le contenu des fichiers et, en cas de changement, les copie dans le répertoire de configuration déclarative du nœud de secours puis y redémarre Gately. Le nœud principal doit pouvoir se connecter en SSH par clé au nœud de secours, et rsync doit être installé des deux côtés.

```bash
#!/bin/sh
# Exécuté sur le nœud principal : synchronise la configuration partagée vers le nœud de secours et redémarre Gately là-bas si le contenu a changé
set -eu
SRC_DIR=/etc/gately                     # répertoire de configuration du nœud principal
PEER=root@192.168.1.12                  # adresse SSH du nœud de secours
APPLY_DIR=/etc/gately-shared            # répertoire de configuration déclarative du nœud de secours
FILES="webservice.json portforward.json protoroute.json waf.json"
RESTART="systemctl restart gately"      # pour un déploiement Docker, utilisez docker restart gately

cd "${SRC_DIR}"
set --
for f in ${FILES}; do
  if [ -f "${f}" ]; then
    set -- "$@" "${f}"
  fi
done
if [ "$#" -eq 0 ]; then
  exit 0
fi
# -c compare le contenu ; -i n'affiche une sortie que si un fichier a changé
changed=$(rsync -ci --chmod=F600 "$@" "${PEER}:${APPLY_DIR}/")
if [ -n "${changed}" ]; then
  ssh "${PEER}" "${RESTART}"
fi
```

Créez d'abord le répertoire sur le nœud de secours : `install -d -m 700 /etc/gately-shared`. Il suffit d'exécuter le script chaque minute avec cron ou un timer systemd. Le nœud de secours démarre avec `-apply /etc/gately-shared` (avec Docker, définissez la variable d'environnement `GATELY_APPLY_DIR` et montez ce répertoire) ; à chaque démarrage, les fichiers du répertoire écrasent ceux du répertoire de configuration, et l'ancien contenu est conservé dans l'historique de configuration. `APPLY_DIR` contient des clés, comme le répertoire de configuration : gardez ses permissions à 0700.

Fichiers synchronisés :

| Fichier | Contenu |
| --- | --- |
| `webservice.json` | Écoutes, sites, contrôle d'accès, utilisateurs des sites et panneaux de navigation du service Web ; la clé de signature de l'authentification web s'y trouve aussi, de sorte que les sessions des visiteurs ouvertes sur les sites du nœud principal restent valides après la bascule vers le nœud de secours |
| `portforward.json` | Règles de redirection de ports |
| `protoroute.json` | Règles d'aiguillage par protocole |
| `waf.json` | Instances et règles WAF |

Fichiers à synchroniser selon les besoins : `guard.json` (règles de protection contre les intrusions), `knock.json` (port knocking), `fileusers.json` et la configuration des services de fichiers, etc. Les fichiers suivants restent propres à chaque machine et ne doivent pas être synchronisés :

- `account.json`, `tokens.json`, `gately.json` : compte administrateur, jetons et paramètres globaux (dont le port d'administration) ; `-apply` refuse d'ailleurs déjà d'écraser les deux premiers ;
- `ssl.json` : les certificats sont émis par le nœud principal, et le nœud de secours les obtient comme décrit à l'étape suivante ;
- `ddns.json`, `stun.json`, `cron.json`, `backup.json`, `notify.json` : tâches planifiées et actions vers l'extérieur ; exécutées sur les deux machines, elles seraient dupliquées, configurez-les donc uniquement sur le nœud principal ;
- Configuration réseau de Tailscale, NetBird, EasyTier, frp, cloudflared, etc. : elle contient l'identité du nœud, et une fois copiée les deux machines entreraient en conflit ;
- Données d'exécution : journaux, audit des visiteurs, liste de bannissement, statistiques de trafic, `fwopen-*.json`, etc.

Les modifications faites sur le nœud de secours aux fichiers synchronisés seront écrasées à la synchronisation suivante : modifiez-les sur le nœud principal et attendez la synchronisation.

### 3. Certificats

Le nœud principal émet et renouvelle les certificats comme d'habitude ; la validation DNS-01 est recommandée, car HTTP-01 exige que la VIP se trouve justement sur le nœud principal. Sur le nœud de secours, ajoutez pour chaque certificat un certificat dont la source est « Récupérer depuis une URL », avec l'adresse du nœud principal :

```text
http://192.168.1.11:16680/api/ssl/certs/<clé>/download?type=pem
http://192.168.1.11:16680/api/ssl/certs/<clé>/download?type=key
```

Dans les en-têtes de requête, saisissez `Authorization: Bearer <jeton d'API du nœud principal>` ; le téléchargement contenant la clé privée, le jeton doit avoir l'écriture sur le module de certificats. Le nœud de secours télécharge toutes les 30 minutes et, si le nœud principal est hors ligne, continue d'utiliser le certificat existant. Les sites choisissent le certificat par domaine : les clés des certificats n'ont pas besoin d'être identiques sur les deux machines. Si le nœud principal a activé [HTTPS pour l'administration](/fr/docs/guide/hardening), utilisez l'adresse `https://` ; le téléchargement contient la clé privée, utilisez donc toujours HTTPS lorsque les deux machines ne sont pas sur un réseau local de confiance.

### 4. keepalived

Installez keepalived sur les deux machines (Debian/Ubuntu : `apt install keepalived`). `/etc/keepalived/keepalived.conf` du nœud principal :

```text
global_defs {
    script_user root
    enable_script_security
}

vrrp_script chk_gately {
    script "/usr/bin/curl -fsS -o /dev/null --max-time 2 http://127.0.0.1:16680/api/health"
    interval 2
    fall 2
    rise 2
}

vrrp_instance gately {
    state MASTER
    interface eth0
    virtual_router_id 51
    priority 150
    advert_int 1
    authentication {
        auth_type PASS
        auth_pass change-me
    }
    virtual_ipaddress {
        192.168.1.10/24
    }
    track_script {
        chk_gately
    }
}
```

Le nœud de secours utilise le même fichier, avec `state` réglé sur `BACKUP` et `priority` sur `100`. Si une « Entrée sécurisée » est définie, ajoutez `-H 'Authorization: Bearer gtl_xxxx'` à la commande curl. Sans le jeton, le contrôle de santé renvoie toujours 404 : ce nœud reste en FAULT et ne reprend jamais la VIP.

Après 2 échecs consécutifs du contrôle de santé (environ 4 secondes), le nœud principal passe à l'état FAULT et libère la VIP, que le nœud de secours reprend ; quand le nœud principal est rétabli, la VIP lui revient automatiquement. Pour finir, faites pointer la redirection de ports du routeur, le DNS interne ou l'enregistrement DDNS vers la VIP `192.168.1.10`.

### Utiliser un répartiteur de charge

Si vous avez déjà un répartiteur de charge comme HAProxy, keepalived est inutile : placez les deux Gately comme backends et utilisez l'API de santé pour savoir s'ils sont disponibles. Exemple avec HTTPS terminé par Gately :

```text
backend gately_https
    mode tcp
    option httpchk GET /api/health
    http-check expect status 200
    server gately1 192.168.1.11:443 check port 16680 send-proxy-v2
    server gately2 192.168.1.12:443 check port 16680 send-proxy-v2 backup
```

`send-proxy-v2` transmet l'IP réelle du visiteur ; il faut donc activer « Accepter le protocole PROXY » sur l'écoute de Gately et ajouter le répartiteur de charge à « Sources PROXY approuvées ». Sans `backup`, les deux machines reçoivent du trafic simultanément ; les états comme le compteur d'échecs de connexion, les bannissements ou les compteurs WAF ne sont alors pas partagés entre elles, et il est conseillé de fixer les requêtes d'un même visiteur sur une seule machine par persistance de session.

## Effets lors de la bascule

- Les connexions établies (téléchargements, WebSocket, redirection TCP) sont coupées ; une fois reconnecté, le client arrive sur le nouveau nœud.
- Les sessions d'authentification web des sites restent valides ; celles de l'interface d'administration sont indépendantes sur chaque machine, administrez donc chacune par sa propre adresse.
- Tant que le nœud de secours assure le service, les fonctions configurées uniquement sur le nœud principal (DDNS, émission de certificats, tâches planifiées, notifications) ne s'exécutent pas et reprennent normalement au rétablissement du nœud principal.
- Les mots de passe que les utilisateurs partagés modifient eux-mêmes sur le nœud de secours et les Passkey qu'ils y enregistrent sont écrits localement sur ce nœud ; la première synchronisation après le rétablissement du nœud principal les écrasera.
- L'audit des visiteurs, les journaux et les statistiques de trafic sont enregistrés séparément sur chaque machine.
