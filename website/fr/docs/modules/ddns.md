# DNS dynamique (DDNS)

L'IP publique d'une connexion internet domestique change avec le temps. Le DDNS met à jour automatiquement vos enregistrements DNS après un changement d'IP, afin que votre domaine pointe toujours vers votre adresse actuelle.

## Fournisseurs pris en charge

Alibaba Cloud, Cloudflare, Tencent Cloud, DNSPod, Huawei Cloud, GoDaddy, Porkbun, dynv6, DuckDNS, Amazon Route 53, OVHcloud, Gandi, NS1, Bunny DNS, Namecheap, DynDNS2, Tencent Cloud EdgeOne, Alibaba Cloud ESA, Baidu AI Cloud, Volcano Engine, DNS.LA, Rainyun, Now.cn, Eranet, Tnet.hk, HiPM DNSMgr, Vercel, NameSilo, Dynadot, Spaceship, Name.com, Gcore, ClouDNS, deSEC, ainsi qu'un rappel personnalisé (pour les fournisseurs non intégrés ou les points de terminaison auto-hébergés).

| Fournisseur | Identifiants | Utilisable pour la validation DNS des certificats |
| --- | --- | --- |
| DuckDNS | Token | Oui |
| Amazon Route 53 | Access Key ID / Secret Access Key, ID de zone hébergée facultatif | Oui |
| OVHcloud | Application Key / Secret et Consumer Key, point d'accès ovh-eu / ovh-ca / ovh-us | Oui |
| Gandi | Personal Access Token | Oui |
| NS1 | API Key | Oui |
| Bunny DNS | Account API Key | Oui |
| Tencent Cloud EdgeOne | SecretId / SecretKey | Oui |
| Alibaba Cloud ESA | AccessKey ID / AccessKey Secret | Oui |
| Baidu AI Cloud | AccessKey ID / SecretAccessKey | Oui |
| Volcano Engine | Access Key ID / Secret Access Key | Oui |
| DNS.LA | APIID / APISecret | Oui |
| Rainyun | API Key | Oui |
| Now.cn | AccessInstanceID / AccessKeySecret | Oui |
| Eranet | AccessInstanceID / AccessKeySecret | Oui |
| Tnet.hk | AccessInstanceID / AccessKeySecret | Oui |
| HiPM DNSMgr | Base URL / API Token | Oui |
| Vercel | Access Token | Oui |
| NameSilo | API Key | Oui |
| Dynadot | Mot de passe Dynamic DNS | Non |
| Spaceship | API Key / API Secret | Oui |
| Name.com | Username / API Token | Oui |
| Gcore | Permanent API Token | Oui |
| ClouDNS | Auth ID / Auth Password | Oui |
| deSEC | API Token | Oui |
| Namecheap | Mot de passe Dynamic DNS du domaine (enregistrements A uniquement) | Non |
| DynDNS2 | Nom d'utilisateur, mot de passe et URL de mise à jour, pour No-IP, Dynu et les autres services compatibles avec le protocole dyndns2 | Non |

## Identifiants enregistrés {#saved-credentials}

Enregistrez une fois les identifiants d'un fournisseur DNS et réutilisez-les dans les tâches DDNS, les certificats et Site rapide. Ajoutez-les via « Plus → Identifiants DNS » sur la page DNS dynamique ou « Identifiants DNS » sur la page Certificats SSL, avec un nom, le fournisseur et les identifiants API.

- En modifiant une tâche DDNS ou un certificat, choisissez « Identifiant enregistré » dans « Identifiant » puis sélectionnez-en un ; le fournisseur suit l'identifiant choisi. « Saisie manuelle » garde les champs dans le formulaire, comme avant.
- Dès qu'il existe des identifiants, les nouvelles tâches, les certificats et Site rapide présélectionnent le premier utilisable. Les certificats et Site rapide ne listent que les fournisseurs compatibles avec la validation DNS.
- En saisie manuelle, « Enregistrer comme identifiant » enregistre ce que vous avez saisi (y compris un secret déjà enregistré) et fait passer le formulaire sur cet identifiant.
- Après modification d'un identifiant, les tâches DDNS qui l'utilisent se resynchronisent aussitôt, et les certificats l'utilisent à leur prochaine émission ou renouvellement. L'« État du proxy » Cloudflare au niveau de la tâche est aussi stocké dans l'identifiant.
- La liste indique combien de tâches ou de certificats utilisent chaque identifiant. Un identifiant utilisé ne peut être ni supprimé ni changé de fournisseur.
- Les identifiants sont stockés dans `dnscreds.json` dans le répertoire de configuration et inclus dans les sauvegardes. Les jetons API ont besoin du droit `dnscreds` pour les lire ou les modifier ; afficher un secret demande le droit d'écriture.

## TTL, état du proxy Cloudflare et rappel personnalisé {#ttl}

- **TTL** : avec un TTL de 0, les nouveaux enregistrements reçoivent la valeur par défaut du fournisseur (elle varie selon le fournisseur, par exemple 1, c'est-à-dire « Automatique », chez Cloudflare), et les mises à jour conservent le TTL existant ou appliquent la valeur par défaut selon l'API du fournisseur ; avec un TTL de 0, un enregistrement dont la valeur n'a pas changé n'est pas réécrit simplement parce que son TTL diffère chez le fournisseur.
- **État du proxy Cloudflare** : avec Cloudflare comme fournisseur, « État du proxy » dans l'onglet Général propose « Ne pas modifier », « Proxifié (nuage orange) » et « DNS uniquement (nuage gris) ». Proxifié ou DNS uniquement règle les enregistrements existants sur cet état à chaque synchronisation ; « Ne pas modifier » ne touche pas l'état du proxy des enregistrements existants et les nouveaux sont créés sans proxy. Dans l'onglet Enregistrements, chaque enregistrement A, AAAA ou CNAME peut aussi être réglé sur Proxifié ou DNS seul, ce qui remplace le réglage de la tâche ; la valeur par défaut est « Selon tâche ». Avec le proxy, les visiteurs atteignent Cloudflare et seuls les ports HTTP/HTTPS courants fonctionnent ; pour un NAS personnel, DNS seul convient généralement. Après modification et enregistrement, la vérification suivante resynchronise. Les enregistrements proxifiés utilisent toujours un TTL de 1 (Automatique).
- **Rappel personnalisé** : l'adresse de rappel, les en-têtes et le corps de la requête peuvent utiliser les variables `{ip}`, `{domain}` (domaine complet), `{subDomain}` (enregistrement d'hôte), `{zone}` (domaine racine), `{recordType}`, `{ttl}` (600 quand le TTL vaut 0) et `{timestamp}` (heure Unix actuelle en secondes) ; les valeurs placées dans l'adresse sont encodées pour l'URL.

## Obtention de l'IP

- **URL** : interroge une adresse de consultation d'IP publique (remplacez-la par le service de votre choix, ou hébergez le vôtre) ;
- **Interface réseau** : lit directement l'adresse d'une interface réseau précise, adapté aux appareils qui détiennent une IP publique ;
- **Commande** : exécute une commande et utilise sa sortie, adapté aux configurations réseau atypiques ;
- **Bail DHCPv6** (IPv6 uniquement) : lorsque Gately tourne sur un routeur OpenWrt, récupère l'adresse IPv6 actuelle d'un appareil du réseau local dans les baux DHCPv6 d'odhcpd à partir de son DUID, pour créer des enregistrements AAAA pour les appareils du réseau local. Lors de l'édition de la tâche, choisissez l'appareil dans la liste des baux (nom d'hôte, DUID et adresse actuelle) ou saisissez directement le DUID si l'appareil est hors ligne. Les baux sont lus d'abord avec `ubus call dhcp ipv6leases`, puis à défaut dans le fichier de baux d'odhcpd (`dhcp.odhcpd.leasefile`, `/tmp/odhcpd.leases` par défaut). Avec l'expression régulière de filtre vide, seules les adresses publiques sont utilisées ; sélectionnez une ULA (`fd00::/8`) ou une adresse lien-local explicitement avec une expression comme `^fd`. Si l'appareil a plusieurs adresses, celle dont la durée de validité restante est la plus longue est retenue.

IPv4 et IPv6 sont tous deux pris en charge.

## Variables de la valeur d'enregistrement {#record-vars}

Les valeurs d'enregistrement peuvent utiliser ces variables, remplacées par les valeurs actuelles à chaque synchronisation :

- `{ipv4Addr}`, `{ipv6Addr}` : les adresses IPv4 et IPv6 obtenues par la tâche (utilisées par défaut lorsque la valeur d'un enregistrement A ou AAAA est vide) ;
- `{STUN_nom de règle_PORT}`, `{STUN_nom de règle_IP}`, `{STUN_nom de règle_ADDR}` : port public, IP et IP:port actuels d'une règle STUN ; le nom de règle peut contenir des tirets bas. Par exemple un enregistrement TXT `port={STUN_ssh_PORT}`, ou un enregistrement A `{STUN_ssh_IP}`.

Quand l'adresse publique d'une règle STUN change, les tâches qui y font référence se synchronisent aussitôt, sans attendre la vérification suivante. Tant que la règle est désactivée ou n'a pas encore réussi la traversée, l'enregistrement est ignoré pour ce tour et son état en indique la raison. Les variables STUN sont aussi utilisables dans le Webhook de la tâche. Si elles n'apparaissent que dans le Webhook, celui-ci est quand même appelé une fois après le changement d'adresse. La clé (key) de la règle peut remplacer son nom.

## Ajout groupé d'enregistrements {#batch}

Dans l'onglet des enregistrements de l'éditeur de tâche, cliquez sur **Ajout groupé** et saisissez un domaine par ligne :

- Un domaine complet, ou seulement l'hôte (comme `emby`), ajouté sous la **zone par défaut** ;
- Les domaines complets sont d'abord découpés selon la zone par défaut et celles des enregistrements existants, sinon selon le suffixe public (comme `example.com.cn`) ; vérifiez le découpage dans l'aperçu ;
- Le type et la valeur peuvent suivre le domaine. Sans type, un enregistrement est ajouté par type coché (A, AAAA) avec la valeur `{ipv4Addr}` ou `{ipv6Addr}` ; une adresse IP seule est ajoutée en A ou AAAA selon l'adresse ;
- Le TTL, la ligne et la note s'appliquent à tous les enregistrements ajoutés. Les lignes vides et celles commençant par `#` sont ignorées, et un `https://`, un port ou un chemin collés sont retirés.

```text
www.example.com
nas.example.com
emby
v6.example.com AAAA
cdn.example.com CNAME target.example.net
_ssh.example.com TXT port={STUN_ssh_PORT}
fix.example.com 203.0.113.10
```

Les lignes en double avec des enregistrements existants sont ignorées. Les lignes invalides sont listées avec leur numéro et doivent être corrigées avant l'ajout. Les enregistrements apparaissent dans le tableau de l'éditeur et s'appliquent à l'enregistrement de la tâche.

## Notifications

Un Webhook peut être appelé lorsque l'IP change ou qu'une synchronisation échoue. Si l'adresse de rappel est inaccessible en direct, le champ « Proxy » du Webhook permet de choisir le proxy global de mise à jour ou de saisir une adresse de proxy `http://`, `https://` ou `socks5://` ; les requêtes HTTP de la traversée STUN et des tâches planifiées offrent la même option.

**Envoyer un test**, sous l'onglet Webhook, l'appelle une fois avec ce qui est saisi maintenant (sans l'enregistrer ni l'activer d'abord) : l'IPv4 / IPv6 est obtenue depuis les sources d'IP de la tâche et les variables de domaine comme `{successDomains}` prennent en exemple les enregistrements activés de la tâche. La fenêtre de résultat liste la valeur de chaque variable (celles qui ne peuvent pas encore être obtenues sont marquées « Exemple »), la requête réellement envoyée (URL, en-têtes et corps après substitution) et la réponse, et signale les noms de variables mal orthographiés ainsi que les règles STUN référencées qui n'ont pas encore d'adresse publique.

La notification d'échec de synchronisation (`ddns.failed`) n'est envoyée qu'après 3 tours échoués consécutifs, ou 2 tours échoués étalés sur plus de 5 minutes, et une seule fois par série d'échecs ; une synchronisation réussie remet le compteur à zéro. Le journal enregistre toujours chaque échec. Les appels à l'API du fournisseur DNS qui échouent avec un HTTP 5xx, un délai dépassé ou une erreur de connexion sont retentés sur place jusqu'à 2 fois avec une courte temporisation ; les 4xx ne sont pas retentés.

## Notes {#remark}

Les enregistrements peuvent avoir une note, écrite chez le fournisseur DNS lors de la synchronisation et visible dans la liste des enregistrements de sa console. Une note d’enregistrement vide reprend celle de la tâche ; si les deux sont vides, la note existante chez le fournisseur n’est pas modifiée. Modifier seulement la note déclenche aussi une synchronisation. Au-delà de 100 caractères, le reste n’est pas écrit (limite de l’offre gratuite Cloudflare). Chez Alibaba Cloud, la note est limitée à 50 caractères parmi le chinois, les lettres latines, les chiffres et `_ - , . ，。` ; les espaces et autres symboles deviennent des tirets bas.

Fournisseurs qui reçoivent les notes : Alibaba Cloud, Cloudflare, Tencent Cloud, DNSPod (Chine et international), Huawei Cloud. Pour les autres, la note est seulement conservée dans Gately.

## Supprimer des enregistrements et des tâches {#delete}

Quand vous supprimez un enregistrement (l’icône de suppression à droite de l’enregistrement dans la liste, ou en retirant un enregistrement enregistré dans l’éditeur puis en enregistrant) ou une tâche, une boîte de confirmation permet de cocher « Supprimer aussi chez le fournisseur DNS » :

- Si la case est cochée, les enregistrements chez le fournisseur sont supprimés d’abord, et la configuration Gately n’est supprimée que s’ils le sont tous ; en cas d’échec, la raison s’affiche et la configuration Gately reste inchangée, vous pouvez réessayer ou décocher l’option ;
- Seul l’enregistrement synchronisé par Gately est supprimé : celui qui a le même nom et le même type (et la même ligne) et dont la valeur correspond à la dernière synchronisation de Gately ;
- Rien n’est supprimé, et la raison est affichée, si Gately n’a pas encore synchronisé l’enregistrement (sa valeur est inconnue), si la valeur chez le fournisseur diffère de la dernière synchronisation (par exemple après une modification dans la console) ou si un fournisseur qui gère des jeux d’enregistrements (Huawei Cloud, Route 53, Gandi, NS1, GoDaddy) a encore d’autres valeurs dans le jeu ; synchronisez d’abord une fois ou réglez-le dans la console du fournisseur ;
- Un enregistrement qui n’existe plus chez le fournisseur compte comme un succès ;
- Si vous retirez un enregistrement en modifiant une tâche et cochez l’option, la configuration à enregistrer est d’abord validée, et les enregistrements chez le fournisseur ne sont pas supprimés si la validation échoue ;
- DuckDNS ne peut effacer A et AAAA qu’ensemble. Si un seul est supprimé, Gately réécrit l’autre adresse juste après, le domaine reste donc brièvement sans enregistrement. L’adresse actuelle est d’abord vérifiée auprès du DNS faisant autorité de DuckDNS ; si le réseau local intercepte le DNS sortant et empêche la vérification, rien n’est supprimé ;
- Namecheap, DynDNS2 et le rappel personnalisé n’ont pas d’API de suppression : l’option n’est pas proposée et l’enregistrement chez le fournisseur doit être supprimé à la main.

L’état par défaut de la case se règle dans les Paramètres globaux.

## Paramètres globaux {#settings}

Les Paramètres globaux, dans le menu « Plus » de l’en-tête de la page, contiennent :

- **Activer le module** : tant qu’il est désactivé, l’IP n’est pas vérifiée et aucun enregistrement DNS n’est mis à jour ;
- **Supprimer aussi chez le fournisseur** : état par défaut de la case « Supprimer aussi chez le fournisseur DNS » lors de la suppression d’un enregistrement ou d’une tâche. Elle est décochée par défaut et reste modifiable à chaque suppression.

## Recommandations

- Créez chez votre fournisseur DNS une clé de sous-compte limitée à la modification des enregistrements DNS. Évitez d'utiliser la clé du compte principal ;
- Après avoir créé une tâche, cliquez sur « Forcer la synchronisation » pour vérifier que l'enregistrement a bien été mis à jour ;
- Pour retirer un enregistrement devenu inutile, cliquez sur l'icône de suppression à droite de cet enregistrement dans la liste, sans ouvrir l'éditeur ; la tâche garde au moins un enregistrement, et la suppression de l'enregistrement DNS chez le fournisseur est décrite dans [Supprimer des enregistrements et des tâches](#delete) ;
- Quand la liste des tâches est vide, vous pouvez partir d'un cas courant : « Cloudflare, IPv4 domestique », « Alibaba Cloud, IPv4 + IPv6 » ou « DNSPod, IPv6 uniquement », qui ouvrent chacun un formulaire de tâche prérempli ;
- Les enregistrements d'hôte sont stockés et envoyés aux fournisseurs en minuscules (anciennes configurations comprises) ; les valeurs A / AAAA sont comparées en tant qu'adresses, si bien qu'une IPv6 renvoyée sous forme développée ou en majuscules ne compte pas comme un changement ;
- L'adresse de consultation de l'IP publique ne dépend plus d'aucun service exploité par le projet, et vous pouvez la modifier à tout moment dans une tâche.

## Groupes et tri

Vous pouvez attribuer un « Groupe » (64 caractères au plus) à les tâches. La liste affiche les groupes sous forme de sections repliables : les groupes apparaissent dans l’ordre de leur première occurrence, les tâches sans groupe viennent en dernier, et l’état replié est conservé dans le navigateur. La zone de recherche en haut de la page filtre les tâches et les enregistrements : si le nom, le groupe, la remarque ou le fournisseur d’une tâche correspond, tous ses enregistrements s’affichent ; sinon, seuls les enregistrements dont le domaine, le type, le groupe, la remarque ou la valeur actuelle correspond sont listés. Pendant la recherche, les cartes de tâches et les groupes d’enregistrements repliés se déplient automatiquement.

Cliquez sur « Trier » pour passer en mode tri. Les flèches déplacent les tâches vers le haut ou le bas, ou des groupes entiers. Cochez-en plusieurs et faites glisser l’un d’eux pour les déplacer ensemble ; déposés sur un élément ou l’en-tête d’un autre groupe, ils rejoignent ce groupe. La barre d’outils place d’un coup les éléments cochés dans un groupe, ou les retire de leur groupe si le nom est laissé vide. L’ordre et les groupes n’affectent que la liste, et les modifier signifie que les tâches ne sont pas redémarrées.

Survolez l’en-tête d’un groupe et cliquez sur le crayon pour le renommer : tous ses éléments passent sous le nouveau nom et gardent leur position et leur ordre. Un nom déjà utilisé fusionne les deux groupes après confirmation.
