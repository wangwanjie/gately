# Centre de notifications

Le Centre de notifications s'abonne au bus d'événements interne de Gately et, selon vos règles, envoie des événements tels que les changements DDNS, l'expiration des certificats, les blocages WAF et les défaillances de processus vers Webhook, Telegram, Bark, ntfy, Gotify, Pushover, Discord, Slack, ServerChan, PushPlus, WPush, WeCom, DingTalk, Feishu et e-mail. L'interface d'administration se trouve dans le groupe « Système » de la barre latérale → « Notifications ».

## Fonctionnement

1. Chaque module publie des événements sur le bus d'événements du processus lorsque son état change. La publication ne bloque jamais la logique métier.
2. Lorsque le Centre de notifications reçoit un événement, il examine les règles une par une : la règle est activée, le niveau de l'événement n'est pas inférieur au niveau minimal de la règle, et le type de l'événement correspond à la liste d'événements de la règle.
3. Une fois qu'une règle correspondante a passé la déduplication par silence, le message est remis aux canaux activés sélectionnés par la règle. Si un même événement correspond à plusieurs règles, chaque canal n'est sollicité qu'une seule fois.
4. Le résultat de chaque envoi (succès, ou motif de l'échec) est écrit dans « Envois récents », qui conserve les 200 dernières entrées en mémoire. Les échecs sont aussi écrits dans le journal du module.

Un envoi unique expire après 45 secondes.

## Nouvelles tentatives et renvoi {#retry}

Un envoi peut échouer si le réseau est instable. Le centre de notifications réessaie automatiquement et renvoie au rétablissement du canal ; les deux se règlent dans « Paramètres de notification » dans l’en-tête de la page :

- **Nouvelles tentatives en cas d’échec** : 3 par défaut, 10, 30 et 60 secondes après un échec (au-delà de la troisième, toutes les 60 secondes), jusqu’à 10 ; 0 les désactive. Survolez le résultat d’une entrée retentée dans « Envois récents » pour voir le nombre de tentatives.
- **Durée de renvoi** : 24 heures par défaut, jusqu’à 168 ; 0 désactive le renvoi. Une notification toujours en échec après les nouvelles tentatives s’affiche « En attente de renvoi » et est enregistrée dans `notify/pending.json` du répertoire de configuration, elle survit donc à un redémarrage. Gately renvoie ensuite canal par canal : le message le plus ancien d’abord ; en cas d’échec il attend 1 minute et double l’attente après chaque échec, jusqu’à 15 minutes ; en cas de succès il envoie dans l’ordre le reste en attente pour ce canal. Dès qu’une nouvelle notification passe sur ce canal, le renvoi démarre immédiatement. Le message renvoyé se termine par « Renvoi : le premier envoi a échoué, renvoyé après le rétablissement du canal », l’heure du texte reste celle de l’événement, et les renvois réussis s’affichent « Renvoyée ». Lorsqu’un canal a déjà des notifications en attente de renvoi, une nouvelle n’est tentée qu’une fois et, en cas d’échec, placée à leur suite sans attendre ses propres nouvelles tentatives.
- Jusqu’à 100 messages sont conservés par canal, les plus anciens étant abandonnés au-delà. Ceux qui dépassent la durée ou dont le canal a été supprimé ou désactivé sont abandonnés et laissent une entrée en échec dans « Envois récents ». Tant que des messages attendent, leur nombre et leurs canaux s’affichent au-dessus de « Envois récents », avec « Vider » pour tout abandonner.
- Les notifications de test sont envoyées une seule fois, sans nouvelle tentative ni renvoi.

API : `GET /api/notify/pending` liste les notifications en attente et `DELETE /api/notify/pending` les vide ; les champs des paramètres sont `retries` et `backfillHours`, avec les valeurs par défaut s’ils sont absents.

## Langue des notifications

Le contenu des notifications et les journaux utilisent la langue du serveur définie dans « Paramètres système ». Lorsque la langue du serveur est « Suivre le système », Gately utilise la langue indiquée par la variable d'environnement `GATELY_LANG`, puis par `LANG`. Les services sous Docker, fnOS et OpenWrt ne définissent généralement aucune de ces deux variables ; la langue suit alors celle de l'interface utilisée par l'administrateur lors de sa dernière connexion ou de son dernier changement dans la barre supérieure, et l'anglais est utilisé à défaut. Les connexions des comptes en lecture seule ne modifient pas cette langue. La « Source » d'une notification est traduite lorsqu'il s'agit d'un nom généré par le programme (comme « Interface d'administration ») ; les noms de tâches et autres noms saisis par l'utilisateur restent tels quels.

## Nom du serveur {#server-name}

Chaque notification indique le nom du serveur qui l'a envoyée : le titre prend la forme `[Gately · fnOS-B760] Certificat bientôt expiré` et le corps contient la ligne « Serveur : fnOS-B760 », ce qui permet de distinguer les notifications de plusieurs serveurs arrivant dans la même boîte ou le même groupe. Le nom est le nom de serveur global de Gately : il se modifie avec le bouton crayon à côté du nom du serveur en haut de la page Vue d'ensemble, et les notifications, les e-mails et les sauvegardes l'utilisent ; s'il est vide, le nom d'hôte de la machine est utilisé (celui de l'hôte lorsque Docker utilise le réseau host), et le titre reste `[Gately]` si aucun nom d'hôte n'est disponible. Le nom compte au plus 64 caractères et ne peut pas contenir de caractères de contrôle comme des retours à la ligne.

## Canaux

Cliquez sur « Ajouter un canal », choisissez un type et renseignez les champs. Chaque canal possède un nom (obligatoire), une remarque et un interrupteur d'activation. Les champs secrets ne sont plus affichés après l'enregistrement ; les laisser vides lors d'une modification conserve la valeur d'origine.

| Type | Champs obligatoires | Champs facultatifs |
| --- | --- | --- |
| Webhook | URL de la requête | Méthode de requête (POST par défaut à la création dans l'interface ; GET, POST, PUT ou PATCH ; GET si elle est créée via l'API sans être renseignée), en-têtes (un `Key: Value` par ligne), corps (avec GET, il n'est ni affiché ni envoyé). Le contenu de succès attendu, le délai (secondes, 20 par défaut) et l'option d'ignorer la vérification du certificat ne se définissent que via l'API (`webhook.successContent`, `webhook.timeout`, `webhook.insecureSkipVerify`) et l'interface ne les affiche pas |
| Telegram | Bot Token, Chat ID | URL de l'API (laissez vide pour utiliser `https://api.telegram.org`) |
| Bark | Device Key | URL du serveur (laissez vide pour utiliser `https://api.day.app`), chiffrement des notifications (GCM, CBC ou ECB avec une clé de chiffrement, voir plus bas) |
| WeCom | URL du bot | Aucun |
| DingTalk | URL du bot | Secret de signature (à renseigner lorsque le bot a la « signature » activée) |
| Feishu | URL du bot | Secret de signature (à renseigner lorsque le bot a la « vérification de signature » activée) |
| Application Feishu interne | App ID, App Secret, destinataires | URL de l'API (vide : `https://open.feishu.cn` ; pour Lark, saisir `https://open.larksuite.com`) |
| E-mail | Serveur, destinataires, et au moins l'un de l'expéditeur ou du nom d'utilisateur | Chiffrement, port, nom d'utilisateur, mot de passe |
| ntfy | Sujet (topic) | URL du serveur (laissez vide pour utiliser `https://ntfy.sh`), jeton d'accès |
| Gotify | URL du serveur, jeton d'application | Aucun |
| Pushover | Jeton d'application, User Key | Aucun |
| Discord | URL du webhook | Aucun |
| Slack | URL du webhook | Aucun |
| ServerChan | SendKey | Aucun |
| PushPlus | Token | Aucun |
| WPush | API Key | Canaux de réception (vide = wechat ; plusieurs possibles comme app, dingtalk, feishu) |

Les champs d'URL nécessitent une adresse complète commençant par `http://` ou `https://`.

### Variables de modèle Webhook

Les variables suivantes peuvent être utilisées dans l'URL de la requête et dans le corps, écrites sous la forme du nom de la variable entre accolades (la forme avec préfixe `#` est également acceptée) :

| Variable | Contenu |
| --- | --- |
| `title` | Titre, sous la forme `[Gately · nom du serveur] Titre de l'événement` |
| `server` | Nom du serveur, voir [Nom du serveur](#server-name) |
| `message` | Description détaillée de l'événement |
| `text` | Corps complet, incluant la description, la source, le niveau et l'heure |
| `type` | Type d'événement, par exemple `ddns.changed` |
| `source` | Source de l'événement |
| `level` | Niveau : `info`, `warn` ou `error` |
| `time` | Heure au format RFC 3339 |

Les champs supplémentaires portés par un événement (comme `ip` et `container`) peuvent aussi servir de variables. Si un nom entre en collision avec le tableau ci-dessus, ce dernier est prioritaire. Les valeurs de variables dans l'URL sont échappées pour les URL. Lorsque le corps est un objet ou un tableau JSON (sans Content-Type ou avec un type JSON), les valeurs des variables placées dans des chaînes JSON sont échappées en JSON (guillemets, barres obliques inverses, retours à la ligne, etc.) ; les variables hors chaîne et les corps dans d'autres formats sont substitués tels quels. Dans les en-têtes, les retours à la ligne sont retirés des valeurs.

### E-mail

| Chiffrement | Valeur | Port par défaut |
| --- | --- | --- |
| STARTTLS | `starttls` | 587 |
| SSL/TLS | `tls` | 465 |
| Aucun | `none` | 25 |

Un port à 0 utilise le port par défaut du chiffrement choisi. Vous pouvez saisir plusieurs destinataires séparés par des virgules. Les e-mails sont envoyés en texte brut UTF-8. L'authentification PLAIN est utilisée lorsque le serveur prend en charge AUTH et qu'un nom d'utilisateur est défini ; lorsque l'expéditeur est vide, le nom d'utilisateur est utilisé. Vous pouvez aussi définir un nom d'expéditeur (par exemple Gately) ; la boîte de réception affiche alors « `Gately <adresse de l'expéditeur>` », ce qui permet de repérer facilement les e-mails de notification.

Avec STARTTLS ou SSL/TLS, le certificat du serveur est vérifié par défaut. Si un serveur de messagerie auto-hébergé utilise un certificat auto-signé, ou si le nom du certificat ne correspond pas à l'adresse saisie (par exemple un certificat valable uniquement pour `localhost`), cochez « Ignorer la vérification du certificat » (`insecureSkipVerify`). La connexion peut alors être interceptée par un intermédiaire ; corrigez le certificat si possible.

### Signatures et codes de réponse

- DingTalk : une fois un secret de signature défini, les requêtes portent automatiquement `timestamp` et `sign`.
- Feishu : une fois un secret de signature défini, le corps de la requête porte automatiquement `timestamp` et `sign`.
- WeCom, DingTalk, Feishu et Bark vérifient le code de retour métier dans la réponse. Un HTTP 200 accompagné d'un échec métier est également enregistré comme un envoi en échec.

### Bot d'une application Feishu interne {#feishu-app}

Le canal « Feishu » correspond aux bots personnalisés d'un groupe. Pour envoyer les notifications avec le bot d'une application interne à votre entreprise, choisissez le type « Application Feishu interne » :

1. Créez une application interne sur la [plateforme ouverte Feishu](https://open.feishu.cn/app) et copiez son App ID et son App Secret.
2. Ajoutez la fonction bot à l'application, accordez l'autorisation `im:message:send_as_bot`, puis créez et publiez une version.
3. Pour un groupe, ajoutez le bot au groupe et saisissez le chat_id du groupe comme destinataire. Pour une personne, l'utilisateur doit être dans le périmètre de disponibilité de l'application ; saisissez son ID ou son adresse e-mail.

Vous pouvez saisir jusqu'à 20 destinataires séparés par des virgules. Le type d'ID est reconnu à son format : `oc_` est le chat_id d'un groupe, `ou_` un open_id, `on_` un union_id, une valeur contenant `@` une adresse e-mail, et le reste un user_id.

L'échec d'un destinataire n'empêche pas l'envoi aux autres. L'envoi est enregistré en échec, avec le destinataire concerné et l'erreur renvoyée par Feishu. Lors d'une nouvelle tentative, les destinataires ayant déjà reçu le message dans l'heure ne le reçoivent pas une seconde fois.

### Chiffrement des notifications Bark {#bark-encryption}

Lorsque vous choisissez « Chiffrement des notifications » GCM, CBC ou ECB sur un canal et saisissez une clé de chiffrement, Gately chiffre d'abord toute la notification (titre, corps et groupe) puis n'envoie que `ciphertext` et `iv` : le titre et le corps ne transitent jamais en clair par le serveur Bark ni par un proxy inverse intermédiaire.

- Le mode et la clé de « Chiffrement des notifications » dans l'application Bark doivent correspondre exactement, sinon le téléphone ne pourra pas déchiffrer la notification.
- La clé se mesure en octets et sa longueur détermine l'algorithme : 16 octets pour AES-128, 24 pour AES-192, 32 pour AES-256. L'indication sous le champ affiche l'algorithme utilisé.
- Chaque notification utilise un IV aléatoire (12 caractères en GCM, 16 en CBC, aucun en ECB) ; le bourrage est PKCS7 (inutile en GCM). Privilégiez GCM : ECB produit le même chiffré pour un contenu identique.
- La clé de chiffrement est masquée comme la Device Key ; cliquez sur l'icône en forme d'œil pour l'afficher. Enregistrer sans toucher au champ conserve la valeur enregistrée, et repasser à « Désactivé » efface aussi la clé enregistrée.
- Les champs de l'API sont `cipherMode` (`GCM`, `CBC`, `ECB` ; vide = sans chiffrement) et `cipherKey`.

### Proxy {#proxy}

Lorsque le service de notification n'est pas joignable directement et ne l'est que par un proxy (par exemple Telegram, Discord ou Slack), les notifications peuvent passer par un proxy :

- **Proxy global** : dans « Paramètres de notification », en en-tête de la page, on définit le proxy utilisé par défaut par tous les canaux : « Sans proxy », « Utiliser le proxy global de mise à jour » (réutilise le [proxy de mise à jour](/fr/docs/guide/install#online-upgrade) de la page À propos, utilisé pour la vérification des mises à jour ; la modification s'applique immédiatement et, si ce proxy est vide, cela revient à ne pas utiliser de proxy) ou « Proxy personnalisé ».
- **Proxy par canal** : le champ « Proxy » de la fenêtre de modification de chaque canal vaut par défaut « Suivre les paramètres de notification » ; on peut aussi choisir « Direct (sans proxy) », « Utiliser le proxy global de mise à jour » ou un proxy personnalisé, qui remplace le réglage global. Les services auto-hébergés sur le réseau local, comme ntfy ou Gotify, peuvent rester en direct.
- Les adresses de proxy acceptent `http://`, `https://`, `socks5://` et `socks5h://`, avec nom d'utilisateur et mot de passe facultatifs, par exemple `http://user:pass@127.0.0.1:7890` ; les cartes de canal masquent le mot de passe lorsqu'elles affichent le proxy.
- Avec « Sans proxy », les canaux HTTP respectent les variables d'environnement comme `HTTPS_PROXY` et `NO_PROXY` et l'e-mail se connecte directement, comme auparavant ; « Direct » ignore en plus les variables d'environnement.
- L'e-mail accepte aussi un proxy : avec un proxy `http(s)://`, un tunnel est établi par la méthode CONNECT jusqu'au port du serveur de messagerie (le proxy doit autoriser la connexion à ce port ; les proxys courants comme Clash l'autorisent par défaut), et avec un proxy `socks5://`, c'est le proxy qui résout le nom du serveur. STARTTLS / SSL et l'authentification se déroulent ensuite dans le tunnel, si bien que le proxy ne voit pas le contenu des e-mails.
- Si la connexion au proxy échoue, le journal des envois et le message du test affichent « Échec de la connexion via le proxy … », le mot de passe du proxy étant remplacé par `xxxxx`.

## Serveur push ntfy {#ntfy}

Se configure dans **Serveur push ntfy**, groupe Automatisation. Gately héberge [ntfy](https://ntfy.sh), un service push auto-hébergé : installez l'application ntfy sur votre téléphone, abonnez-vous à un sujet et recevez les messages du Centre de notifications, sans serveur tiers.

Le programme n'est pas intégré à Gately. La carte **Installation en ligne** en bas de page télécharge ntfy depuis GitHub vers `bin/ntfy` dans le dossier de configuration, avec mise à jour, version précise, proxy de téléchargement dédié, retour arrière et désinstallation ; le serveur redémarre après une mise à jour ou un retour arrière. Voir [Installation en ligne, mise à jour et retour arrière](/fr/docs/modules/tunnels#install). Vous pouvez aussi placer le programme vous-même et indiquer son chemin. La version macOS de ntfy ne contient que le client, pas le serveur : elle ne peut pas être hébergée sur macOS.

| Champ | Défaut | Description |
| --- | --- | --- |
| `enable` | désactivé | Activé, Gately lance et supervise le processus ntfy |
| `listenIp` / `port` | vide / 2586 | Adresse et port d'écoute ; utilisez `127.0.0.1` pour `listenIp` si l'accès se fait uniquement via le proxy inverse du service Web |
| `baseUrl` | vide | URL externe utilisée par les clients pour joindre ntfy, par exemple `https://ntfy.example.com`. Requise pour les pièces jointes et pour les notifications iOS et navigateur |
| `behindProxy` | désactivé | Fait confiance à `X-Forwarded-For` ; à activer derrière un proxy inverse |
| `adminUser` / `adminPassword` | `admin` / généré | Compte administrateur. Le mot de passe compte au moins 8 caractères, est généré s'il est vide à l'enregistrement et synchronisé avec ntfy à chaque démarrage |

- ntfy refuse l'accès anonyme par défaut (`auth-default-access: deny-all`) : publier et s'abonner exigent un compte ou un jeton d'accès. Gately génère un jeton d'accès pour l'administrateur ; sa valeur s'affiche dans **Jeton d'accès**.
- Dans la carte **Canal du Centre de notifications**, saisissez un sujet puis cliquez sur **Ajouter comme canal de notification** pour créer dans le Centre de notifications un canal ntfy pointant vers le ntfy local avec le jeton d'accès ci-dessus. Dans l'application ntfy du téléphone, ajoutez votre propre serveur (URL externe et compte administrateur) et abonnez-vous au même sujet pour recevoir les messages.
- Le fichier de configuration, la base d'utilisateurs et le cache des messages sont dans `ntfy/` du dossier de configuration, le fichier de configuration est en mode 0600 ; le mot de passe administrateur est écrit sous forme de hachage bcrypt, jamais en clair. **Rétablir les valeurs par défaut** dans l'en-tête supprime ce dossier ; voir [Rétablir les valeurs par défaut](/fr/docs/modules/tunnels#reset).
- Pour un accès depuis l'extérieur, ajoutez un site en proxy inverse dans le [service Web](/fr/docs/modules/web) vers `http://127.0.0.1:2586`, protégez-le par HTTPS et activez **Derrière un proxy inverse**. Le WebSocket et les abonnements longs de ntfy demandent des délais de lecture et d'écriture du site suffisamment longs.
- **Configuration supplémentaire** : la **Configuration supplémentaire** accepte les paramètres absents du formulaire, au format YAML du `server.yml` de ntfy. À l'enregistrement, elle est fusionnée dans la configuration générée, et un paramètre de même nom prend la valeur de la configuration supplémentaire, par exemple la limitation de débit des visiteurs et les notifications par e-mail :

  ```yaml
  visitor-request-limit-burst: 120
  smtp-sender-addr: smtp.example.com:587
  smtp-sender-from: ntfy@example.com
  ```

  L'adresse d'écoute, l'adresse externe, les réglages du proxy inverse, les chemins des fichiers de données, le compte administrateur (`auth-users`) et les jetons d'accès (`auth-tokens`) sont gérés par le formulaire ou par Gately et ne peuvent pas être écrits ici. Les paramètres disponibles figurent dans la [documentation de configuration de ntfy](https://docs.ntfy.sh/config/). La configuration supplémentaire peut contenir des secrets (comme `smtp-sender-pass`) ; les comptes et jetons en lecture seule n'en voient pas le contenu.

## Règles

Cliquez sur « Ajouter une règle » :

| Champ | Description |
| --- | --- |
| Nom | Obligatoire |
| Événements | Au moins un. Choisissez des types d'événements précis, `*` pour tous les événements, ou saisissez un joker comme `ddns.*`. Les jokers utilisent la syntaxe `path.Match` de Go |
| Niveau minimal | `info`, `warn` ou `error` ; vide équivaut à info. Les événements sous ce niveau ne sont pas envoyés |
| Canaux | Au moins un |
| Silence (secondes) | Au sein d'une même règle, les événements du même type provenant de la même source ne sont envoyés qu'une fois pendant cette période, les répétitions sont ignorées. 0 désactive la déduplication |
| Activée | Interrupteur |

::: tip Astuce
Les blocages WAF et les changements d'état des amonts peuvent être fréquents. Pour les règles qui les couvrent, définissez un temps de silence de 300 secondes ou plus.
:::

### Références avant de supprimer ou de désactiver un canal

Avant de supprimer ou de désactiver un canal, la boîte de confirmation liste les règles qui l'utilisent. Si la règle a d'autres canaux activés, elle perd simplement celui-ci ; s'il s'agit du seul canal activé de la règle, les événements correspondant à cette règle n'enverront plus aucune notification. Lors d'une désactivation, la boîte n'apparaît que s'il existe des références. Les références sont revérifiées à la confirmation ; si la configuration a changé entre-temps, la liste est actualisée et une seconde confirmation est demandée. Le point d'accès est `GET /api/system/refs/channel/<clé du canal>`.

### Impact avant de supprimer ou de désactiver une règle

Avant de supprimer ou de désactiver une règle, la boîte de confirmation liste les événements qu'aucune règle n'enverra plus : d'après le niveau typique de chaque événement, ce sont ceux que cette règle envoie et qu'aucune autre règle activée disposant d'un canal activé n'enverrait. Lors d'une désactivation, la boîte n'apparaît que s'il existe de tels événements ; si la règle est déjà désactivée ou n'a aucun canal activé, elle n'envoie rien actuellement et aucun événement n'est listé. Le point d'accès est `GET /api/system/refs/notifyRule/<key de la règle>`.

## Modèles de règles

Lors de la création d'une règle, cliquez sur un modèle pour préremplir les événements, le niveau et le temps de silence, puis choisissez les canaux et enregistrez :

| Modèle | Événements |
| --- | --- |
| Pannes critiques | Échec de mise à jour DDNS, échec de renouvellement de certificat, amont indisponible, arrêt anormal d'un sous-processus, échec de sauvegarde, arrêt de conteneur |
| Expiration des certificats | Certificat bientôt expiré, échec de renouvellement (silence de 24 heures) |
| Changements d'adresse | Mise à jour d'enregistrement DDNS, changement d'adresse STUN |
| Santé des services | Amont indisponible puis rétabli, arrêt de conteneur, arrêt de sous-processus |
| Sécurité et connexions | Échec de connexion, IP bannie, connexion réussie, connexion depuis une nouvelle adresse, accès à des contenus sensibles |
| Alertes de performances | Déclenchement et rétablissement des alertes de performances (sans silence) |
| Modifications de configuration | Chaque modification de configuration faite dans l'interface d'administration |
| Mises à jour | Mises à jour de sécurité et nouvelles versions de Gately, nouvelles versions des programmes gérés et des images de conteneurs (sans silence) |

## Types d'événements

| Type d'événement | Nom | Niveau | Déclencheur |
| --- | --- | --- | --- |
| `ddns.changed` | DNS dynamique : enregistrement mis à jour | Info | Une tâche DDNS a mis à jour son enregistrement avec succès |
| `ddns.failed` | DNS dynamique : échec de la mise à jour | Erreur | Une tâche DDNS a échoué sur plusieurs tours consécutifs (3 de suite, ou 2 étalés sur plus de 5 minutes) ; envoyée une fois par série d'échecs |
| `stun.changed` | STUN : adresse de traversée modifiée | Info | L'adresse de traversée d'une règle STUN a changé |
| `ssl.expiring` | Certificat : expire bientôt | Avertissement | Moins de 7 jours de validité restants ; chaque certificat est rappelé au plus une fois toutes les 24 heures |
| `ssl.renew_failed` | Certificat : échec du renouvellement | Erreur | L'émission ou le renouvellement du certificat a échoué |
| `ssl.deploy_failed` | Certificat : échec du déploiement | Erreur | Le déploiement d'un certificat vers l'une de ses cibles (dossier, SSH ou commande locale) a échoué ; Gately réessaie plus tard |
| `waf.blocked` | WAF : requête bloquée | Avertissement | Le WAF a bloqué une requête, avec les champs `ip`, `host` et `path` ; également publié quand le pré-filtre de requêtes d'un site détecte une sonde, avec `reason` en plus |
| `upstream.down` | Proxy inverse : amont hors service | Erreur | Un backend d'un service Web a été jugé indisponible |
| `upstream.up` | Proxy inverse : amont rétabli | Info | Un backend indisponible est de nouveau disponible |
| `docker.exited` | Docker : conteneur arrêté | Avertissement ou Erreur | Un conteneur s'est terminé avec un code de sortie non nul (avertissement), ou a été tué faute de mémoire (erreur) |
| `process.exited` | Processus enfant terminé anormalement | Erreur | Un processus enfant géré par Gately s'est terminé anormalement et sera redémarré automatiquement ; la source est le nom de journal de ce processus |
| `backup.done` | Sauvegarde : terminée | Info | Une sauvegarde planifiée ou manuelle a réussi pour toutes les destinations ; voir [Sauvegarde de la configuration](/fr/docs/modules/backup) |
| `backup.failed` | Sauvegarde : échec | Erreur | L'empaquetage de la sauvegarde a échoué, ou l'écriture vers une destination a échoué |
| `cron.failed` | Tâche planifiée : exécution échouée | Erreur | Une exécution planifiée d'une tâche échoue encore après les nouvelles tentatives. La source est le nom de la tâche, avec les champs `task`, `attempts` et `error` ; les exécutions manuelles ne le publient pas. Voir [Outils](/docs/modules/tools) |
| `auth.failed` | Authentification : échecs répétés | Avertissement | Publié à chaque échec de connexion à l'interface d'administration (mot de passe, code à deux facteurs ou passkey refusé), avec le champ `ip`. Pour ne pas le recevoir à chaque fois, définissez « Silence (s) » dans la règle ou laissez la prévention d'intrusion bannir selon le nombre d'échecs |
| `fileauth.failed` | Services de fichiers : échec de connexion | Avertissement | Une connexion à WebDAV, FTP ou SMB a échoué ou a été refusée après trop d'échecs. La source est le nom du service ; l'événement contient les champs `ip` et `service` (`WebDAV`, `FTP` ou `SMB`), plus `user` lorsqu'un nom d'utilisateur a été envoyé. Un événement au plus toutes les 5 secondes par source ; la prévention d'intrusion peut le compter pour bannir la source, voir [Prévention d'intrusion](/fr/docs/modules/guard) |
| `auth.banned` | Authentification : IP bannie | Avertissement | Des échecs d'authentification répétés sur un service Web ont déclenché un bannissement automatique |
| `auth.flood` | Authentification : force brute distribuée présumée | Avertissement | En 10 minutes, les échecs de connexion à l'interface d'administration depuis des adresses inconnues (qui ne se sont jamais connectées avec succès) ont atteint le « Budget d'échecs des adresses inconnues » (20 par défaut). Ensuite, la connexion par mot de passe depuis des adresses inconnues est temporairement limitée, et les adresses déjà connectées avec succès ne sont pas affectées. Publié une seule fois par fenêtre ; voir [Modèle de sécurité](/fr/docs/guide/security) |
| `guard.banned` | Prévention d'intrusion : IP bannie | Avertissement | Une règle de journaux, un port piège ou la détection de scans de ports a banni une IP ou un réseau, avec les champs `ip` et `reason` (et `count` lorsque plusieurs adresses sont bannies ensemble) |
| `knock.opened` | Port knocking : knock réussi | Info | Un knock a été authentifié et l'adresse source autorisée, avec les champs `ip`, `rule` et `ports` ; voir [Port Knocking](/fr/docs/modules/knock) |
| `knock.failed` | Port knocking : knock refusé | Avertissement | Un paquet transmis par une connexion TCP du routage de protocoles a échoué à l'authentification ou a été refusé par la règle (rejeu, horodatage expiré, port non autorisé, mauvais utilisateur, etc.). Champs `ip`, `reason` et `via` (`tcp`) ; enregistré au plus une fois toutes les 5 secondes par source, et la prévention d'intrusion peut le compter pour bannir. Les adresses source UDP pouvant être usurpées (y compris le rejeu de paquets valides), les knocks refusés en UDP sont seulement comptés et journalisés, sans cet événement |
| `login.success` | Interface d'administration : connexion réussie | Info | Une connexion à l'interface d'administration a réussi, avec les champs `ip` et `user` |
| `login.newip` | Interface d'administration : connexion depuis une nouvelle adresse | Avertissement | Une connexion à l'interface d'administration a réussi depuis une adresse source qui n'avait jamais réussi à se connecter auparavant, avec les champs `ip` et `user`. Les connexions par mot de passe, Passkey, fournisseur tiers et passerelle unifiée fnOS sont toutes vérifiées ; la première connexion ne fait que constituer la référence et n'envoie aucune notification ; les adresses IPv6 sont regroupées par /64 ; 200 sources au plus sont conservées, la plus ancienne non revue est supprimée en cas de dépassement |
| `audit.change` | Interface d'administration : modification de configuration | Info | Toute opération de modification dans l'interface d'administration, avec les champs `actor`, `ip`, `method` et `path` ; voir [Audit et historique de configuration](/fr/docs/guide/audit) |
| `audit.access` | Interface d'administration : accès à des contenus sensibles | Avertissement | Téléchargement d'une sauvegarde, d'un paquet de diagnostic ou d'une clé privée de certificat, ouverture d'un terminal, etc. ; mêmes champs que ci-dessus |
| `config.rolledback` | Interface d'administration : configuration annulée automatiquement | Avertissement | Après l'enregistrement de la redirection de ports, du routage par protocole, du service web ou des paramètres globaux, l'accès n'a pas été confirmé à temps (ou retour manuel, ou démarrages consécutifs) : Gately a redémarré avec la configuration précédente. Voir [Confirmation après enregistrement et retour automatique](/fr/docs/guide/configuration#confirm) |
| `perf.alert` | Performances : alerte déclenchée | Avertissement ou erreur | La condition d'une règle d'alerte de performances s'est maintenue pendant sa durée ; le niveau vient de la règle, avec les champs `rule`, `metric`, `target`, `value` et `condition` ; voir [Performances](/fr/docs/modules/perf) |
| `perf.recovered` | Performances : alerte rétablie | Information | La condition d'une alerte de performances déclenchée a cessé ; mêmes champs |
| `system.update` | Gately : nouvelle version disponible | Info | Une vérification automatique ou manuelle a trouvé une nouvelle version ; champs `current`, `latest`, `url` ; chaque version n'est notifiée qu'une fois, voir [Vérification automatique des mises à jour](/fr/docs/guide/install#update-check) |
| `system.security` | Gately : mise à jour de sécurité | Erreur | La version actuelle est concernée par un avis de sécurité publié, ou une version plus récente contient des correctifs de sécurité ; champs `current`, `latest`, `url`, `advisories`, `securityReleases` ; nouvelle notification lorsqu'un nouveau problème apparaît |
| `program.update` | Programmes gérés : nouvelle version disponible | Info | La vérification automatique a trouvé une nouvelle version de frp, cloudflared, Tailscale, NetBird ou File Browser installés ; la source est le nom du programme ; champs `program`, `current`, `latest` |
| `docker.update` | Docker : image plus récente disponible | Info | La vérification planifiée de Docker a trouvé des images plus récentes ; une notification par vérification, une seule fois par nouvelle image ; champ `count` |
| `notify.test` | Notification de test | Info | Produite par le bouton « Tester » du canal ; elle ne participe pas à la correspondance des règles |

## Envoyer un test

Le bouton « Tester » sur la carte d'un canal envoie directement à ce canal un message intitulé « Notification de test ». Il contourne les règles et fonctionne même si le canal n'est pas activé. En cas de succès, « Notification de test envoyée » s'affiche ; en cas d'échec, l'erreur précise s'affiche. Les résultats des tests apparaissent aussi dans « Envois récents », avec « Test » dans la colonne de la règle.

L'API correspondante est `POST /api/notify/channels/{key}/test`. Elle exige une session connectée : elle envoie une requête à l'adresse, quelle qu'elle soit, indiquée dans le canal, et les jetons d'API ne peuvent donc pas l'utiliser.

La boîte d'édition du canal webhook propose aussi **Envoyer un test** : elle envoie une notification de test avec ce qui est saisi maintenant (sans enregistrer d'abord) ; la fenêtre de résultat liste les valeurs de `{title}` et des autres variables, la requête réellement envoyée et la réponse, et signale les noms de variables du modèle qui n'existent pas. Ce test n'est pas ajouté aux livraisons récentes. Le point d'accès est `POST /api/notify/channels/test-webhook` (sessions connectées uniquement ; les jetons d'API reçoivent 403).
