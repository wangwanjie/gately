# Services Web

Servez un proxy inverse, des redirections, des fichiers statiques et du texte fixe par domaine. C'est le point d'entrée web unifié de Gately. Emplacement dans le menu : barre latérale « Web → Services Web ».

## Site rapide {#quick-site}

« Site rapide » dans l'en-tête de la page (aussi sur la page vide quand il n'y a aucune écoute) crée un site de proxy inverse en trois étapes, sans avoir à connaître d'abord le lien entre écoutes et sites :

1. Domaine : le domaine saisi dans le navigateur ; `*.example.com` est pris en charge.
2. Adresse du backend : sans schéma, `http://` est utilisé, ou `https://` pour le port 443. « Tester » effectue une seule connexion TCP ou une seule requête HEAD qui ne suit pas les redirections, et indique si le backend est joignable ainsi que son code d'état ; avec un certificat auto-signé sur le backend, « Ignorer la vérification du certificat du backend » est coché automatiquement. Les modèles d'applications courantes (Home Assistant, Jellyfin, Emby, Vaultwarden, Nextcloud, Immich, Proxmox VE, Synology DSM, fnOS) préremplissent le port et les options recommandées, par exemple des délais d'inactivité des visiteurs plus longs pour les applications de médias et de photos et la vérification du certificat du backend ignorée pour Proxmox et DSM, et indiquent ce qu'il reste à régler dans l'application. WebSocket est redirigé automatiquement.
3. HTTP ou HTTPS : par défaut, une écoute existante de même protocole sur le port 443 ou 80 est réutilisée ; il est possible de choisir une autre écoute ou d'en créer une nouvelle (avec un port personnalisé). Une nouvelle écoute HTTPS reçoit aussi le port HTTP 80 supplémentaire, qui redirige vers HTTPS, lorsque le port 80 est libre. Avec HTTPS, un certificat existant couvrant le domaine est utilisé ; sinon, choisissez la validation DNS (fournisseur et identifiants, avec un lien « Obtenir les identifiants ») ou la validation HTTP, et saisissez l'e-mail du compte ACME (prérempli avec l'e-mail par défaut des réglages de renouvellement du module de certificats). Après la publication, le certificat est demandé en arrière-plan et la dernière étape renvoie vers la page des certificats pour suivre l'avancement.

La dernière étape affiche l'adresse cliquable et ce qu'il faut faire quand le domaine ne pointe pas encore vers cet appareil (enregistrement DNS, DNS dynamique, fichier hosts local). Toutes les options du site restent modifiables ensuite dans la liste, comme d'habitude.

## Structure : écouteurs, sites et site par défaut

La configuration comporte trois niveaux :

1. Écouteur : un port d'écoute. Les champs comprennent le réseau (`tcp` double pile, `tcp4`, `tcp6`), l'adresse d'écoute (vide pour toutes les adresses), le port, l'interrupteur HTTPS, la version TLS minimale (1.0 / 1.1 / 1.2 / 1.3) et l'acceptation ou non du protocole PROXY.
2. Site : un site rattaché à un écouteur, sélectionné par domaine. Un domaine peut être un domaine exact, `*.example.com` (correspond aux sous-domaines à n'importe quelle profondeur), `api-*.example.com` (un `*` dans le premier label correspond à zéro caractère ou plus de ce label et reste à l'intérieur ; il peut aussi se trouver dans un label suivant, comme `a.api-*.example.com`), `audiobook.*.example.com` (un `*` occupant tout un label au milieu correspond à exactement un label), `audiobook.*` (un `*` occupant tout le dernier label correspond à un ou plusieurs labels finaux, comme `audiobook.example.com` ou `audiobook.home.lan`) ou `*` (correspond à tout) ; chaque domaine ne peut contenir qu'un seul `*`. Priorité de correspondance : domaine exact, puis joker, puis `*`. Lorsque plusieurs jokers correspondent, la règle la plus longue l'emporte ; à longueur égale, le site placé en premier dans la liste l'emporte. Ces formes de joker fonctionnent aussi avec l'import, la modification par lot et la variable de redirection `{1}`. Les sites HTTPS ont besoin d'un certificat couvrant les noms réellement visités, par exemple `*.example.com` (avec `audiobook.*` le suffixe varie, le certificat est donc choisi pour chaque nom visité) ; les autorités de certification ne délivrent des jokers que sous la forme `*.example.com`. Comme `audiobook.*` correspond aussi à des noms que n'importe qui peut enregistrer (par exemple `audiobook.attacker.com`), les adresses de retour de la connexion tierce, les origines CORS avec identifiants et les sondes d'accès par knock ne considèrent pas ces noms comme ceux du site ; utilisez un domaine à suffixe fixe pour ces fonctions.
3. Site par défaut : utilisé lorsqu'aucun site ne correspond. S'il n'est pas activé, une erreur 404 est renvoyée. Le site par défaut peut aussi être de type « Fermer la connexion », pour que les requêtes vers des domaines inconnus ne reçoivent aucune réponse. Une fois configuré, le site par défaut apparaît en dernier dans la liste des sites ; tant qu'il n'est pas configuré, cliquez sur « Configurer le site par défaut » sur la carte de l'écouteur pour le configurer.

Enregistrer une modification d'un site ou du site par défaut remplace la liste des sites sur place : l'écouteur continue de tourner, les connexions ouvertes (WebSocket compris) restent actives et chaque site conserve ses statistiques. Si la nouvelle configuration est invalide, les sites précédents continuent de servir. Modifier les paramètres de l'écouteur lui-même (réseau, adresse, port, HTTPS, TLS minimal, HTTP/3, protocole PROXY) redémarre cet écouteur.

Chaque domaine exact de la liste des sites est une URL complète cliquable qui s’ouvre dans un nouvel onglet, avec à côté un bouton qui copie l’URL ; les domaines génériques (`*.example.com`, `*`) restent affichés en texte. L’URL est déduite de l’écouteur : `https` si HTTPS est activé, `http` sinon, avec le port de l’écouteur, en omettant les ports par défaut comme 443 et 80, par exemple `https://example.com:8443`. Quand le port d’accès de l’écouteur est vide et qu’une règle activée du Routage par protocole ou de la Redirection de ports transfère vers cet écouteur, les liens des sites utilisent automatiquement le port d’entrée (d’écoute) de la règle, par exemple 443 pour un écouteur sur 8443 alimenté par le Routage par protocole depuis 443. L’adresse cible de la règle doit atteindre l’écouteur : une adresse de bouclage ou non spécifiée pour un écouteur sur toutes les adresses, la même adresse pour un écouteur sur une adresse précise. Le Routage par protocole est évalué par domaine dans le même ordre que le routage (domaine exact, puis le générique le plus précis, puis `*`, puis la cible par défaut), en ignorant les routes désactivées et celles qui n’acceptent que des ALPN hors navigateur comme `acme-tls/1` ; les règles de Redirection de ports qui ne transfèrent que de l’UDP ne comptent pas ; les plages de ports se correspondent une à une ; la première règle activée qui correspond l’emporte. L’en-tête de l’écouteur affiche le port détecté et la règle d’origine, et le champ **Adresse d’accès** l’utilise comme texte indicatif ; un port d’accès saisi manuellement reste prioritaire. Quand les visiteurs passent par une redirection de port du routeur, frp ou un CDN (ou qu’une règle transfère vers une adresse LAN de cet hôte), le schéma ou le port publics peuvent différer de l’écouteur ; indiquez-les dans l’**Adresse d’accès** de l’écouteur (par exemple https et 443 quand un CDN récupère le contenu en http sur 8080). L’adresse d’accès sert uniquement aux liens et la modifier ne redémarre pas l’écouteur. À l’enregistrement, les domaines sont stockés tels que les navigateurs les envoient : en minuscules, IPv6 sans crochets, domaines internationalisés en punycode (`中文.com` devient `xn--fiq228c.com`) ; les valeurs qui ne peuvent jamais correspondre, par exemple avec un port, un chemin ou `@`, sont refusées. Les imports depuis Lucky ou nginx ignorent seulement les domaines invalides et le signalent.

Sur les écoutes avec HTTPS, les lignes de site indiquent le certificat auquel correspond chaque domaine (même correspondance que la négociation TLS et l'autodiagnostic) et ses jours restants, avec un avertissement s'il expire dans 14 jours ou a expiré. Les domaines sans certificat sont signalés ; « Obtenir un certificat » ouvre le formulaire de nouveau certificat de la page SSL avec ces domaines déjà remplis.

Un site peut recevoir un « Groupe » (64 caractères au maximum ; le site par défaut ne peut pas être groupé). Sous chaque écouteur, la liste affiche les groupes sous forme de sections repliables : les groupes apparaissent dans l'ordre de leur première occurrence, les sites sans groupe viennent ensuite et le site par défaut reste toujours en dernier. L'état replié de chaque groupe est conservé dans le navigateur. Cliquez sur « Tri et lot » pour passer en mode tri : vous pouvez monter et descendre les sites, les faire glisser au sein de leur groupe, déplacer des groupes entiers et réordonner les écouteurs. L'ordre concerne uniquement l'affichage de la liste : la correspondance des domaines suit la priorité ci-dessus quel que soit l'ordre des sites, et l'enregistrement du nouvel ordre remplace la liste des sites sur place sans couper les connexions. Le champ de recherche en haut de la page filtre les sites par domaine, nom, groupe, backend ou remarque ; pendant la recherche, les cartes d'écouteurs repliées se déplient automatiquement.

En mode tri, vous pouvez aussi cocher plusieurs sites (la case de l’en-tête d’un groupe sélectionne tout le groupe). Faire glisser l’un des sites cochés les déplace tous, et les déposer sur un site ou l’en-tête d’un autre groupe les place dans ce groupe. La barre d’outils place d’un coup les sites cochés dans un groupe, ou les retire de leur groupe si le nom est laissé vide ; les sites cochés sous différents listeners sont enregistrés par listener.

Survolez l’en-tête d’un groupe et cliquez sur le crayon pour le renommer : tous ses éléments passent sous le nouveau nom et gardent leur position et leur ordre. Un nom déjà utilisé fusionne les deux groupes après confirmation.

### Déplacer des sites {#move-sites}

Un site peut être déplacé vers un autre écouteur avec tous ses réglages :

- En modifiant un site, changez **Écouteur** ; à l'enregistrement, les modifications sont d'abord enregistrées puis le site est déplacé. À l'ajout d'un site, ce champ choisit l'écouteur dans lequel il est créé.
- En mode tri, cochez des sites (y compris sur plusieurs écouteurs), cliquez sur **Déplacer vers un écouteur** dans la barre d'outils, puis choisissez l'écouteur cible et le groupe (par défaut chaque site garde son groupe). Les sites sont placés à la fin de l'écouteur cible ou à la fin du groupe choisi ; ceux déjà présents dans l'écouteur cible ne bougent pas.
- En mode tri, faites glisser des sites au-dessus ou au-dessous d'un site d'un autre écouteur pour les insérer à cet endroit dans son groupe, ou sur un titre de groupe pour les placer à la fin de ce groupe. Pendant le glissement, les écouteurs sans site ordinaire affichent une zone de dépôt. Le dépôt demande une confirmation.

Chaque déplacement est une seule requête : l'écouteur source et l'écouteur cible sont rechargés une fois chacun et leur liste de sites est remplacée sur place, les connexions aux autres sites restent ouvertes. Si l'écouteur cible a déjà un site avec le même domaine, le déplacement est refusé et aucun écouteur n'est modifié ; le site par défaut appartient à son écouteur et ne peut pas être déplacé. Si la clé d'un site est déjà prise dans l'écouteur cible, il reçoit une nouvelle clé, et les règles d'alerte de la surveillance des performances qui le référencent sont mises à jour. Les sessions de connexion sont isolées par écouteur et par site : les visiteurs connectés devront se reconnecter après le déplacement ; les compteurs d'utilisation des liens de partage suivent le site, un lien limité ne redevient donc pas utilisable ; les statistiques et connexions en direct du site repartent de zéro. Déplacer un site protégé par connexion d'un écouteur HTTPS vers un écouteur HTTP non chiffré affiche un avertissement : mots de passe et cookies de connexion circuleront en clair.

### Opérations en lot

Cochez des sites en mode tri (y compris sous plusieurs écouteurs) et la barre d'outils propose les opérations en lot ci-dessous. Chaque opération est soumise en une fois : elle n'est enregistrée que si tous les sites passent la validation ; si l'un échoue, rien n'est modifié et le site en cause est indiqué. Chaque écouteur concerné est rechargé une seule fois et remplace sa liste de sites sur place, sans couper les connexions.

- **Activer / Désactiver** : les sites déjà dans l'état visé restent tels quels.
- **Supprimer** : supprime les sites cochés après confirmation ; le site par défaut ne peut pas être supprimé.
- **Domaines en lot** :
  - Ajouter des domaines : un par ligne (les virgules sont aussi acceptées) ; les domaines déjà présents sur un site sont ignorés, et les nouveaux sont ajoutés à la fin ;
  - Retirer des domaines : correspondance sur le domaine complet ; les domaines absents d'un site sont ignorés, et un site ne peut pas perdre tous ses domaines ;
  - Remplacer le domaine principal : remplace un suffixe de domaine par un nouveau. Le domaine d'origine et ses sous-domaines (y compris le joker `*.domaine-origine`) sont remplacés ; par exemple, avec `old.com` → `new.com`, `www.old.com` devient `www.new.com`. Les doublons issus du remplacement sont fusionnés, et les sites sans correspondance restent inchangés.

  Un domaine nouvellement ajouté est refusé s'il apparaît sur plusieurs sites du même écouteur, car seul le premier de ces sites pourrait lui correspondre ; des écouteurs différents peuvent utiliser le même domaine.
- **Options en lot** : active ou désactive en lot Compression, Journal d'accès, CORS, En-têtes de transfert et Fermer la connexion en cas de refus, et définit ou retire le WAF. Les éléments laissés sur « Ne pas modifier » conservent le réglage propre à chaque site. Les réglages qui touchent à l'accès, comme l'authentification, le contrôle d'accès et les adresses de backend, se modifient site par site.
- **Déplacer vers un écouteur** : déplace les sites cochés vers un autre écouteur, voir [Déplacer des sites](#move-sites).

Le point de terminaison correspondant est `POST /api/webservice/sites/batch`, avec le corps `{"sites": [{"listener": "clé de l'écouteur", "site": "clé du site"}], "action": "...", ...}`. `action` vaut `enable`, `disable`, `delete`, `addDomains`, `removeDomains` (avec `domains`), `replaceDomain` (avec `from` et `to`) ou `set` (avec `options`, qui n'accepte que les champs d'options ci-dessus). La réponse donne le nombre de sites modifiés et le nombre de sites déjà conformes. Une requête traite jusqu'à 500 sites et 100 domaines. Les écouteurs eux-mêmes prennent aussi en charge les points de terminaison génériques `PUT /api/webservice/listeners-enable` et `POST /api/webservice/listeners-delete`. Pour `move`, `move` désigne la cible, par exemple `{"listener": "clé de l'écouteur cible"}`, avec en option `group` (groupe où placer les sites ; une chaîne vide signifie sans groupe, l'omettre conserve le groupe de chaque site) ou `before` / `after` (clé d'un site de l'écouteur cible avant ou après lequel insérer, en rejoignant son groupe). `moved` dans la réponse liste la clé de chaque site avant et après le déplacement.

## Types de sites

| Type | Description |
| --- | --- |
| Proxy inverse | Transmet à un ou plusieurs backends. Les adresses de backend ont la forme `http(s)://host:port`, et WebSocket est pris en charge |
| Redirection | Redirige vers une URL complète avec le code de statut 301 / 302 / 307 / 308 (302 par défaut), en conservant éventuellement le chemin et la chaîne de requête d'origine. L'URL peut contenir `{host}`, remplacé par le domaine utilisé par le visiteur : `https://{host}` avec « Conserver le chemin et la requête » envoie chaque requête HTTP vers HTTPS sur le même domaine. Des variables comme `{path}`, `{1}` et `{STUN_NomRègle_PORT}` sont aussi disponibles ; voir [Variables de redirection](#redirect-vars). |
| Fichiers statiques | Le répertoire doit être un chemin absolu. Avec « Liste du répertoire » désactivée, une requête sur un répertoire n'obtient de réponse que si `index.html` existe. « URL sans extension » essaie `path.html` et `path/index.html` lorsqu'un fichier est introuvable (pour VitePress et les générateurs similaires, comme `try_files $uri $uri.html $uri/index.html` de nginx). « Repli application monopage » renvoie le `index.html` de la racine avec le statut 200 lorsque le fichier est absent et que l’URL n’a pas d’extension (Vue, React et autres SPA, comme `try_files $uri /index.html` de nginx) ; un fichier absent avec extension, tel que `/app.js`, reste en 404. « Page 404 » est un chemin à l'intérieur du répertoire, comme `404.html`, renvoyé avec le statut 404 ; il ne peut pas être le répertoire de configuration de Gately ni un répertoire qu'il contient ; un répertoire qui le contient (par exemple un volume de données entier) peut être utilisé et le répertoire de configuration est masqué automatiquement |
| Panneau de navigation | Affiche un panneau de la bibliothèque de [panneaux de navigation](#nav-panel) : les liens vers vos services regroupés sur une page ; les visiteurs du LAN reçoivent automatiquement les adresses LAN |
| Texte fixe | Contenu personnalisé, `Content-Type` (`text/plain; charset=utf-8` par défaut) et code de statut (100-599, 200 par défaut) |
| Fermer la connexion | N'envoie rien et ferme la connexion, comme `return 444` de nginx. Sert surtout de site par défaut pour que les requêtes qui sondent des domaines inconnus ne reçoivent aucune réponse ; le journal d'accès les enregistre avec le code 444 ; ne passe ni par l'authentification, ni par le contrôle d'accès, ni par le WAF, ni par les réécritures : les autres réglages du site sont sans effet |

Les sites de tous types peuvent définir un journal d'accès, le cross-origin (CORS), des en-têtes de requête et de réponse personnalisés (un `Key: Value` par ligne ; une Value vide supprime cet en-tête), et peuvent référencer une instance de [Pare-feu WAF](/fr/docs/modules/waf) (si l'instance n'existe pas ou est désactivée, les requêtes passent sans filtrage). Voir [En-têtes de requête et de réponse](#headers) pour la modification des en-têtes de requête, des en-têtes de réponse et du Content-Type.

Avec le cross-origin activé, Gately renvoie l'`Origin` de la requête dans `Access-Control-Allow-Origin` et autorise les identifiants. Lorsque le site restreint ses visiteurs (authentification Basic, authentification web, authentification déléguée, transmission des cookies de connexion Gately, confiance dans le marqueur d'authentification du backend, liste d'IP autorisées sur le site ou dans une règle de chemin, ou knock obligatoire), seuls les domaines du site lui-même sont acceptés comme origine : d'autres pages web ne peuvent pas lire le site en profitant de la session ou du réseau du visiteur. Les autres sites acceptent toute origine.

Les entrées du journal d'accès enregistrent l'IP du client, la méthode, le domaine et le chemin, le code d'état, la durée et le nom du site, suivis du Referer et du User-Agent au format nginx (`-` s'ils manquent) : les appareils situés derrière une même IP publique se distinguent ainsi par leur User-Agent. Le journal peut être filtré par site, code d'état, IP source, etc. Voir [consulter et filtrer les journaux d'exécution](/fr/docs/guide/configuration#log-filter).

### Variables de redirection {#redirect-vars}

La cible d'un site de redirection peut utiliser les variables suivantes :

| Variable | Signification |
| --- | --- |
| `{host}` | Domaine demandé par le visiteur, sans le port ; une adresse IPv6 garde ses crochets, par ex. `[2001:db8::1]` |
| `{port}` | Port par lequel la requête est arrivée |
| `{hostAndPort}` | Domaine et port, identiques au Host de la requête |
| `{path}` / `{PATH}` | Chemin de la requête ; `{PATH}` sans le `/` initial |
| `{args}` / `{Args}` | Chaîne de requête ; `{args}` inclut le `?` initial (vide sans chaîne de requête), `{Args}` non |
| `{domainPartN}` / `{pathPartN}` | La N-ième partie du domaine (séparé par `.`) ou du chemin (séparé par `/`), à partir de 1 |
| `{ClientIP}` / `{RemoteIP}` | IP du client |
| `{time}` | Heure actuelle au format `2006-01-02 15:04:05`, l'espace étant écrit `%20` (`2006-01-02%2015:04:05`) pour que l'adresse de redirection reste une URL valide |
| `{1}` | La partie couverte par `*` dans un domaine de site comme `*.example.com` ; vide si un domaine exact correspond, le domaine complet si `*` ou le site par défaut correspond |
| `{STUN_NomRègle_PORT}` / `{STUN_NomRègle_IP}` / `{STUN_NomRègle_ADDR}` | Port, IP et `IP:port` publics actuels d'une règle de [Traversée STUN](/fr/docs/modules/stun) ; le nom est celui affiché dans la liste et peut contenir des tirets bas |

- Avec « Conserver le chemin », une cible contenant `{path}`, `{PATH}` ou `{pathPartN}` ne reçoit plus le chemin d'origine, et une cible contenant `{args}`, `{Args}` ou sa propre chaîne de requête ne reçoit plus la requête d'origine ; l'autre partie est toujours ajoutée ;
- Quand le port STUN change, inutile de modifier le site : la requête suivante va vers le nouveau port. Si la règle référencée n'existe pas, est désactivée, n'a pas encore réussi la traversée ou est en cours de nouvelle tentative, le site renvoie 503 et le journal d'exécution en indique la raison ;
- Si la cible n'a plus d'hôte une fois les variables remplacées (par exemple `{1}` est vide parce qu'un domaine exact correspond, alors que la cible est seulement `https://{1}`), le site renvoie 503 ; si l'hôte du visiteur contient des caractères absents des noms de domaine, comme `&`, `=`, `/` ou `@`, il renvoie 400 sans l'insérer dans la cible ; quand la cible utilise `{host}`, `{hostAndPort}`, `{1}` ou `{domainPartN}`, les requêtes sans en-tête Host (sondes HTTP/1.0, etc.) reçoivent aussi 400 ;
- Les domaines de site n'acceptent qu'un seul `*`, il n'existe donc que `{1}` ;
- Les cibles de redirection des règles de réécriture de chemin ne gèrent toujours que `{host}` ; un `{xxx}` inconnu est conservé tel quel.

Exemple : le CDN Cloudflare envoie `*.example.com` vers le port 2053 de cette machine, et cet écouteur a un site de redirection pour `*.example.com` avec la cible `https://{1}.v4.example.com:{STUN_web_PORT}{path}{args}`. Visiter `zly.example.com/a?b=1` redirige vers `https://zly.v4.example.com:<port STUN>/a?b=1` ; la règle STUN web transfère vers un autre écouteur, où des sites de proxy inverse sont créés pour les domaines sous `*.v4.example.com`.

### Variables du texte fixe et des en-têtes de requête {#text-vars}

Le contenu et les en-têtes de réponse des sites de texte fixe, ainsi que les en-têtes de requête des sites reverse proxy (règles de chemin comprises), acceptent les mêmes variables que les [variables de redirection](#redirect-vars), remplacées à chaque requête. Par exemple, l'en-tête de requête `X-Tenant: {1}` transmet au backend le sous-domaine couvert par le domaine générique `*.app.example.com`.

- L'adresse du backend du reverse proxy reste fixe et n'accepte pas de variables : laisser un fragment de domaine choisir le backend permettrait à n'importe quel visiteur de désigner une cible de connexion interne, et les contrôles de santé et la répartition de charge exigent des adresses connues à l'avance. Pour router chaque sous-domaine vers un backend différent, créez un site par sous-domaine ou utilisez des règles de chemin ;
- Le contenu du texte fixe échappe les valeurs selon le Content-Type : `text/html`, XML et SVG échappent `< > & " '`, JSON échappe pour un usage dans une chaîne, les autres types sont écrits tels quels ;
- Si une règle STUN référencée n'a pas encore d'adresse publique, le texte fixe renvoie 503 et la ligne d'en-tête de requête est ignorée ; un domaine de visiteur contenant des caractères illégaux renvoie 400 pour le texte fixe ;
- Les `{xxx}` inconnus et les numéros à partir de `{2}` restent tels quels : les regex JS comme `a{2}` et le contenu JSON ne sont pas affectés.

### Options du proxy inverse {#proxy-options}

Ce sont les « Options » de l'onglet « Général » de l'éditeur de site. L'icône point d'interrogation à côté affiche une courte explication dans l'interface et renvoie à cette section.

| Option | Effet | Quand l'activer |
| --- | --- | --- |
| Ignorer la vérification du certificat du backend | Ne vérifie pas le certificat lors de la connexion à un backend HTTPS | Le backend utilise un certificat auto-signé ou expiré, comme le port https d'un NAS ou de l'interface d'un routeur. L'identité du backend ne peut plus être confirmée : à réserver aux backends du réseau local |
| Utiliser l'adresse du backend comme Host | Remplace l'en-tête Host envoyé au backend par l'adresse du backend ; désactivé (par défaut), le Host de la requête du visiteur est conservé | Le backend n'accepte que sa propre adresse, par ex. erreur 400 / 403, redirection vers une mauvaise adresse ou Host non reconnu ; généralement nécessaire vers des sites publics ou des CDN. Laissez désactivé si le backend distingue les sites par domaine ou génère des liens avec le domaine visité |
| Désactiver la réutilisation des connexions | Ouvre une nouvelle connexion au backend pour chaque requête (Keep-Alive désactivé) | Le backend réinitialise parfois les connexions, des requêtes se bloquent ou il ne gère pas les connexions persistantes. Ajoute un peu de latence ; laissez désactivé en temps normal |
| Ajouter X-Forwarded-* | Écrit `X-Forwarded-For` / `X-Forwarded-Proto` / `X-Forwarded-Host` / `X-Forwarded-Port` et `X-Real-IP` pour transmettre au backend l'IP réelle, le protocole d'origine, le domaine et le port du visiteur ; le port source du visiteur est écrit dans `X-Real-Port` et `X-Forwarded-For-Port` (`X-Forwarded-Port` est le port utilisé par le visiteur pour joindre Gately) | Le backend journalise les vraies IP ou doit savoir que l'extérieur est en HTTPS pour générer des liens corrects (sinon il peut revenir en http ou boucler après connexion). Recommandé pour la plupart des applications |
| Envoyer PROXY v2 au backend | Ajoute un en-tête de protocole PROXY v2 au début de la connexion TCP pour transmettre l'IP réelle du client. Une fois activée, chaque requête ouvre une nouvelle connexion et HTTP/2 n'est plus utilisé vers le backend. Si le backend est Gately, activez la réception du protocole PROXY sur son écoute et ajoutez cette machine à ses sources PROXY de confiance. | Le backend ne lit pas les en-têtes HTTP mais gère le protocole PROXY : un autre Gately, haproxy ou nginx avec `proxy_protocol`. Si le backend n'est pas configuré pour l'accepter, toutes les requêtes échouent ; laissez désactivé en cas de doute |
| Utiliser le domaine visité comme SNI | Backends HTTPS uniquement : envoie lors de la négociation le domaine utilisé par le visiteur et vérifie le certificat avec, comme nginx `proxy_ssl_server_name on; proxy_ssl_name $host` | Le backend choisit certificat ou routage selon le domaine sur un même port, comme frp `vhost_https` ou un nginx hébergeant plusieurs sites HTTPS. Chaque backend a son propre pool de connexions, jamais partagé entre domaines |
| HTTP/2 en clair (h2c) pour les backends http:// | Backends http:// uniquement : se connecte au backend en HTTP/2 non chiffré (h2c) ; le streaming gRPC et les trailers sont transmis tels quels et de nombreux visiteurs partagent une connexion vers le backend. S'applique à tous les backends http:// du site, y compris les backends par chemin et par utilisateur ; les requêtes de mise à niveau de protocole comme WebSocket passent automatiquement par une connexion HTTP/1.1. Les backends HTTPS négocient HTTP/2 automatiquement, et les vérifications d'état utilisent aussi h2c | Le backend est un service gRPC qui ne parle que h2c, comme NetBird gestion/signalisation (le relais WebSocket sur le même port fonctionne aussi) ou un xray gRPC seul. Les requêtes renvoient 502 si le backend ne gère pas h2c |
| Se connecter aux backends via un proxy | Adresse commençant par `http://`, `https://` ou `socks5://` (`socks5h://`), avec éventuellement `utilisateur:motdepasse@` ; vide = direct ; `update` utilise le proxy de mise à jour de la page À propos. Les proxys HTTP et HTTPS emploient un tunnel CONNECT et le proxy résout les noms de domaine. Tous les backends du site (y compris par chemin et par utilisateur) et les contrôles de santé passent par lui ; l'IP du visiteur et l'en-tête PROXY ne changent pas | Le backend n'est joignable que via un proxy, par exemple pour un reverse proxy d'un site à l'étranger (`https://www.google.com`) inaccessible en direct depuis cette machine. Les visiteurs reçoivent 502 si le proxy est injoignable ou l'authentification échoue |
| Transmettre les cookies de connexion Gately | Transmet tels quels au backend les cookies de connexion propres à Gately (authentification unique `gately_sso`, session du site, nonce de connexion tierce) ; désactivé (par défaut), ces cookies ne sont pas envoyés au backend afin de ne pas divulguer d'identifiants. Les cookies de connexion de l'interface d'administration elle-même (`gately_token` et autres) ne dépendent pas de cette option : ils ne sont transmis qu'aux sites qui font proxy inverse vers le port d'écoute de l'interface d'administration de cette instance, et aucun autre backend ni service d'authentification déléguée ne les reçoit. Seuls les cookies d'administration émis par cette instance et encore acceptés sont retirés : quand le backend est un autre Gately, les cookies de même nom que le navigateur envoie pour ce domaine ont été émis par le backend et sont transmis. Avec cette option, un `gately_admin` que cette instance ne peut pas vérifier (l'identifiant « Ignorer l'authentification avec session d'administration » du Gately backend) est aussi transmis tel quel, afin que le Gately intérieur d'un déploiement à deux niveaux puisse utiliser cette option ; un `gately_admin` émis par cette instance n'est jamais transmis. | Le backend est un autre Gately chargé de l'authentification et ce site n'en a aucune. Par exemple un Gately public qui ne fait que WAF et contrôle d'accès et relaie vers un Gately du réseau local, chargé de l'authentification web et de l'authentification unique. Indisponible tant que ce site a une authentification ; à n'utiliser que si le backend est votre propre Gately |
| Transmettre les cookies d'administration | Transmet tels quels au backend les cookies d'administration de cette instance (session `gately_token`, marque d'entrée sécurisée `gately_entry`, nonce de connexion tierce). Par défaut, ils ne sont transmis que si l'adresse du backend est l'administration de cette instance (ou l'un de ses écouteurs web) ; tout autre backend les reçoit supprimés. | À activer quand le site atteint l'administration de cette instance via un autre programme, par exemple site de domaine → SafeLine → administration Gately : sinon l'administration ne reçoit ni la marque ni la session et réclame sans cesse l'entrée sécurisée ou une connexion. À utiliser seulement si toute la chaîne se termine à votre propre administration Gately : une application ordinaire recevant ces cookies pourrait réutiliser la connexion de l'administrateur |

Combinaisons courantes :

- Proxy vers une application web du réseau local (par ex. `http://192.168.1.10:5000`) : activez seulement « Ajouter X-Forwarded-* » ;
- Le backend est une adresse https avec certificat auto-signé : activez aussi « Ignorer la vérification du certificat du backend » ;
- Proxy vers un site public ou un service tiers : activez « Utiliser l'adresse du backend comme Host » ;
- Un service placé devant le backend route selon le SNI (par ex. frp `vhost_https`) : activez « Utiliser le domaine visité comme SNI ».
- Le backend est un service gRPC sur un port en clair (par ex. NetBird) : activez « HTTP/2 en clair (h2c) pour les backends http:// » et choisissez le mode TCP pour la vérification d'état.
- Un domaine sert des pages web et du gRPC (par ex. un NetBird auto-hébergé) : prenez le dashboard comme backend du site (par ex. `http://127.0.0.1:8080`, HTTP/1.1 uniquement) et laissez h2c du site désactivé ; dans « Backends par chemin », ajoutez les six chemins `/signalexchange.SignalExchange/`, `/management.ManagementService/`, `/api`, `/oauth2`, `/relay` et `/ws-proxy`, tous vers le serveur combiné (par ex. `http://127.0.0.1:8081`), et réglez « h2c pour ce chemin » sur Activé pour les deux chemins gRPC.
- Gately public uniquement pour le WAF, Gately du réseau local chargé de la connexion : pas d'authentification sur le site public, activez « Transmettre les cookies de connexion Gately » et, pour l'IP réelle, « Envoyer PROXY v2 au backend », le Gately local acceptant le protocole PROXY et faisant confiance au Gately public.

Lorsque le visiteur utilise HTTPS et que le backend redirige (`Location`) vers une adresse absolue `http://` sur le même domaine et le même port, Gately la remplace par `https://` avant de la transmettre au navigateur, comme `proxy_redirect http:// https://` de nginx. Les backends qui ignorent `X-Forwarded-Proto` (par exemple les applications Spring Boot / Tomcat sans gestion des en-têtes transférés) restent ainsi en HTTPS après les rappels de connexion et redirections similaires ; les redirections vers d'autres domaines ou ports sont transmises telles quelles.

### En-têtes de requête et de réponse {#headers}

Se règlent dans l'onglet « En-têtes » de l'éditeur de site. Les en-têtes de requête sont envoyés au backend et ne s'appliquent qu'aux sites en proxy inverse ; les en-têtes de réponse sont renvoyés au client et s'appliquent à tous les types de site.

- Édition par ligne : un clic dans le champ du nom liste les en-têtes courants et leur usage ; en choisir un remplit une valeur courante, et le champ valeur propose d'autres valeurs courantes. Les deux champs acceptent aussi la saisie libre. Une valeur vide supprime l'en-tête, et une ligne `Key: Value` collée dans le champ du nom est découpée automatiquement ;
- « Ajouter les en-têtes de sécurité courants » ajoute `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN` et `Referrer-Policy: strict-origin-when-cross-origin`, sans doubler les en-têtes déjà présents ;
- Le « Mode texte » permet de coller plusieurs lignes `Key: Value` d'un coup ; le contenu est conservé en revenant à l'édition par ligne ;
- Les en-têtes de requête supplémentaires de chaque chemin dans « Backends par chemin » se modifient de la même façon et s'appliquent après ceux du site ; à nom égal, le chemin l'emporte.

Chaque ligne reçoit un retour immédiat. Le rouge signale un enregistrement qui échouera ou un en-tête sans effet : nom manquant, nom contenant des espaces, deux-points ou autres caractères interdits, deux-points absent en mode texte. L'orange signale un réglage enregistrable mais au résultat peut-être inattendu :

- `Host` défini comme en-tête de requête n'a aucun effet ; pour le réécrire, activez « Utiliser l'adresse du backend comme Host » ;
- Une valeur fixe pour `X-Forwarded-For` ou `X-Real-IP` écrase l'IP réelle du client ; pour la transmettre, activez « Ajouter X-Forwarded-* » ;
- `Content-Length`, `Connection`, `Transfer-Encoding` et en-têtes similaires sont gérés par la connexion ; les définir à la main est ignoré ou perturbe le transfert ;
- Les valeurs sont envoyées telles quelles, les variables nginx comme `$host` ne sont pas prises en charge ; les espaces réservés comme `<token>` des valeurs proposées doivent être remplacés ;
- Les en-têtes de même nom s'appliquent dans l'ordre, le dernier l'emporte.

Pour les sites « Texte fixe », le `Content-Type` se choisit parmi les types courants ou se saisit librement. L'interface vérifie le format `type/sous-type; paramètre=valeur`, signale qu'un `text/*` sans `charset` peut mal afficher le texte non anglais, et utilise `text/plain; charset=utf-8` si le champ est vide.

### robots.txt et icône du site {#site-files}

Se règle sous les en-têtes dans la fenêtre d'édition du site et vaut pour tous les types de site sauf « Fermer la connexion ».

- **robots.txt** : « Ne pas modifier » conserve ce que le site sert ; « Bloquer les robots » fait répondre à Gately `User-agent: *` / `Disallow: /` ; « Personnalisé » accepte le contenu complet (jusqu'à 16 Ko).
- **Icône du site** : téléversez une image et Gately répond lui-même à `/favicon.ico`, en remplaçant le fichier du même nom du backend. Utile pour les sites qui ne peuvent pas changer leur icône. PNG, ICO, JPEG, GIF, WebP et SVG jusqu'à 64 Ko (les images matricielles sont réduites à 128 pixels au plus lors du téléversement). Les icônes vers lesquelles une page pointe avec `<link rel="icon">` ne sont pas touchées.

Les deux fichiers ne répondent qu'à `GET` et `HEAD` sur le chemin exact, n'atteignent jamais le backend et n'exigent pas de connexion (robots et navigateurs les demandent sans identifiants) ; le contrôle d'accès et le WAF restent appliqués. robots.txt n'est qu'une demande aux robots qui la respectent et n'arrête pas les autres clients ; pour restreindre l'accès, utilisez l'authentification ou le contrôle d'accès.

### Panneaux de navigation {#nav-panel}

L'onglet « Panneaux de navigation » (`#/web/panels`), en haut de la page « Web → Services Web » de la barre latérale, gère la bibliothèque de panneaux. Chaque panneau est un ensemble de liens regroupés. Ajoutez un site du service Web de type « Panneau de navigation », choisissez le panneau, et la racine du site (`/` ou `/index.html`) affiche la page ; les autres chemins renvoient 404. L’authentification, le contrôle d’accès par IP, le filtre par pays et le WAF du site s’appliquent normalement. Une page d’accueil est en général réservée à soi : activez l’authentification Web ou une liste blanche d’IP. Les modifications d’un panneau prennent effet dès l’enregistrement, sans redémarrer l’écoute.

La liste des panneaux peut être groupée : renseignez « Groupe » dans l'onglet « Page » de l'éditeur. Le groupe ne concerne que la liste des panneaux de l'interface d'administration et n'a rien à voir avec les groupes de liens d'un panneau. L'en-tête permet de chercher par nom, titre, groupe ou note, et « Tri et lot » fonctionne comme dans les autres listes : glisser ou monter et descendre pour réordonner (flèches sur mobile), et cocher plusieurs panneaux pour les déplacer dans un groupe, les activer, les désactiver ou les supprimer. Une suppression en lot ne supprime rien si l'un des panneaux est encore utilisé par un site, et indique les sites concernés.

- **Liens** : chaque lien a un nom, un groupe, une description, une adresse Internet et une adresse LAN facultative, une icône et une couleur, et peut s’ouvrir dans le même onglet ou être masqué. Les groupes apparaissent dans l’ordre de leur première occurrence dans la liste ; l’éditeur peut monter ou descendre un groupe entier. « Ajouter depuis les sites du service Web » liste les sites ayant une adresse concrète (premier domaine non générique, avec le schéma et le port d’accès de l’écoute ; une écoute atteinte par routage de protocole ou redirection de port utilise le port d’entrée de la redirection) et ajoute ceux cochés comme liens, le groupe du site devenant celui du lien. Les adresses sur le port 80 (HTTP) ou 443 (HTTPS) ne portent jamais de port. Si les domaines sont accessibles sur le port par défaut via une redirection de port du routeur ou un proxy en amont alors que l’écoute utilise un autre port, cochez « Liens sans numéro de port » dans la boîte de dialogue pour générer les adresses avec le port par défaut du schéma ; le choix est mémorisé dans ce navigateur. Vous pouvez aussi indiquer le port public dans l’adresse d’accès de l’écoute, ce qui corrige aussi les liens de la liste des sites. Pour les sites avec des backends par chemin ou des règles de chemin, chaque chemin est aussi listé en retrait sous le site (par exemple `https://nas.example.com/photos/`, nommé « nom du site /photos » et étiqueté selon l’origine du chemin) ; cochez ceux voulus, chacun devient un lien. Un backend par chemin qui retire le préfixe reste visité avec le préfixe d’origine, l’adresse le conserve donc. Les chemins se terminent par `/`, un préfixe en double n’apparaît qu’une fois, et les réécritures de chemin par expression régulière ne changent pas l’adresse publique et ne sont pas listées à part.
- **Ordre** : maintenez la poignée à gauche d’un lien et faites-la glisser (souris et écran tactile). Déposez-la sur la moitié haute ou basse d’un autre lien pour le placer avant ou après lui, ou sur le titre d’un groupe pour le placer à la fin de ce groupe ; un lien déposé dans un autre groupe rejoint ce groupe. La liste défile toute seule près de ses bords haut et bas, et `Échap` annule le glissement. « Sélectionner » permet de cocher plusieurs liens, y compris de groupes différents (la case du titre d’un groupe coche tout le groupe) ; faire glisser l’un d’eux déplace tous les liens cochés ensemble dans leur ordre actuel. La barre d’outils peut aussi déplacer les liens cochés vers un groupe (laisser vide pour les retirer de leur groupe) ou les supprimer. Les changements s’appliquent en cliquant sur « Enregistrer ».
- **Importer depuis Sun-Panel** : « Importer depuis Sun-Panel » dans la liste des panneaux crée un nouveau panneau, et le bouton du même nom dans l'onglet Liens de l'éditeur ajoute les liens au panneau en cours. Sont acceptés le `.sun-panel.json` de l'édition open source 1.x (ex. 1.3) obtenu via « Export/Import → Exporter la configuration » et le `.zip` de 2.x obtenu via « Paramètres → Export/Import → Exporter ». Les groupes, titres, descriptions, adresses publiques et LAN, le mode d'ouverture (les fenêtres surgissantes deviennent un nouvel onglet), les adresses personnalisées de 2.x (en autres modes d'accès) et la taille des cartes (1x1, 1x2 et 2x2 correspondent aux tailles du même nom) sont conservés. Les icônes texte restent telles quelles ; les icônes en ligne utilisent une icône intégrée quand elle correspond, sinon elles sont chargées depuis `api.iconify.design` (comme dans Sun-Panel). Les icônes téléversées sont intégrées si l'export 2.x coche « Inclure les fichiers d'icônes locaux » ; sinon, saisissez l'adresse de Sun-Panel pour les charger depuis celle-ci, ou l'initiale du nom s'affiche. Les adresses non prises en charge comme `javascript:` sont ignorées, les noms d'utilisateur et mots de passe sont retirés des adresses, et les exports 2.x ne contiennent ni descriptions de carte ni notes privées. Le résultat affiche d'abord des statistiques et des notes de conversion ; après confirmation, il est placé dans l'éditeur pour vérification avant enregistrement. Lors d'un ajout à un panneau existant, les liens de même adresse peuvent être ignorés. Les fichiers sont limités à 16 Mo ; l'API est `POST /api/webservice/panels/sunpanel` (conversion seule, rien n'est enregistré).
- **Autres modes d’accès** : un service a souvent plusieurs entrées, comme IPv6 direct, frp, STUN ou un tunnel Cloudflare. Chaque lien accepte jusqu’à 8 modes d’accès supplémentaires (noms de 20 caractères au plus ; adresses et variables comme ci-dessus). Ils sont affichés aux visiteurs LAN comme Internet. Cliquer sur un lien qui a d’autres modes d’accès ouvre un sélecteur listant l’« Adresse par défaut » et chaque mode d’accès avec son hôte ; le choix s’ouvre dans un nouvel onglet (l’onglet Disposition permet qu’un clic ouvre directement l’adresse par défaut, voir plus bas), et une entrée dont la variable n’a pas encore de valeur est barrée comme « Indisponible ». Sur ordinateur, le sélecteur est une bulle à côté du lien ; sur mobile, une feuille en bas de l’écran. Ctrl/⌘ + clic ou le clic central conserve le comportement du navigateur et ouvre l’adresse par défaut. Même si l’adresse principale est indisponible, cliquer sur le lien ouvre le sélecteur pour choisir une autre adresse, et la recherche porte aussi sur leurs noms.
- **Adresses** : `http`, `https`, `ftp`, `ftps`, `sftp`, `ssh`, `smb`, `afp`, `nfs`, `vnc`, `rdp` et `mailto` sont acceptés ; les mots de passe sont interdits. Les adresses peuvent utiliser `{host}`, `{port}`, `{hostAndPort}` (domaine et port utilisés par le visiteur pour ouvrir le panneau), `{1}`, `{domainPartN}` et `{STUN_règle_PORT}`, `{STUN_règle_IP}`, `{STUN_règle_ADDR}`, avec la même syntaxe que les [variables de redirection](#redirect-vars), par exemple `https://{host}:8443` ou `http://{STUN_web_ADDR}/`. Tant qu’une règle STUN n’a pas d’adresse publique, le lien est affiché comme indisponible. Les variables issues du chemin et de la requête, comme `{path}` et `{args}`, sont interdites : sinon n’importe qui pourrait fabriquer une URL du panneau dont la requête change la cible d’un lien. Tant que `{1}` n’a pas de valeur (le domaine du site du panneau n’est pas générique, ou dans l’aperçu), les liens qui l’utilisent sont affichés comme indisponibles. Lorsque le panneau est ouvert par une adresse IPv6, `{host}` est développé avec des crochets, par exemple `[2001:db8::1]`.
- **LAN et Internet** : si l’adresse du visiteur est de bouclage, privée (10/8, 172.16/12, 192.168/16, fc00::/7) ou lien-local, ou figure dans les « Adresses LAN supplémentaires » du panneau (par exemple `100.64.0.0/10` pour Tailscale), les liens utilisent leur adresse LAN ; ceux qui n’en ont pas gardent l’adresse Internet. Derrière un CDN ou un proxy inverse, configurez les [proxys de confiance](#real-ip), sinon l’adresse du visiteur sera celle du proxy. Lorsqu’un lien a une adresse LAN, le visiteur peut basculer entre LAN et Internet en haut à droite ; le choix est conservé dans un cookie et « Automatique » rétablit la détection.
- **Détection du LAN et visibilité** : LAN ou Internet est déterminé par l’adresse directe du visiteur. Lorsque des visiteurs d’Internet arrivent via frpc, cloudflared ou une redirection de ports Docker sur cette machine, l’adresse directe est cette machine ou un réseau de conteneurs, et ils sont traités comme des visiteurs du LAN. Dans ce cas, faites envoyer un en-tête PROXY par le relais et activez le protocole PROXY sur l’écouteur, ou configurez les [proxys de confiance](#real-ip) derrière un proxy HTTP. Les adresses LAN sont visibles par tout visiteur pouvant ouvrir le panneau, et chacun peut passer à la vue LAN avec `?net=lan` ; pour les garder privées, activez l’authentification ou le contrôle d’accès par IP sur le site.
- **Icônes** : un emoji ou un texte de 8 caractères au plus, une URL d’image `http(s)` ou une image importée (PNG, JPEG, GIF et WebP réduits à 256 pixels, ou à 128 pixels si la limite est dépassée ; SVG et ICO conservés tels quels ; 96 Ko par image et 3 Mo par panneau au plus). Vide : l’initiale du nom est affichée. « Récupérer l’icône » dans l’éditeur du lien fait essayer à Gately, dans l’ordre, l’adresse LAN, l’adresse Internet et les autres modes d’accès du lien (les adresses avec variables sont ignorées) et prend l’icône déclarée par la page (d’abord les icônes nettes comme SVG et apple-touch-icon ; le Web App Manifest est lu aussi), ou `/favicon.ico` à défaut ; le résultat est enregistré selon les mêmes règles qu’une image importée. La récupération se fait côté serveur : il suffit qu’un service du LAN soit joignable depuis Gately. Seul un contenu image est accepté, la quantité lue, le nombre de redirections et la durée sont plafonnés, et « Restriction des requêtes sortantes » s’applique lorsqu’elle est activée. L’API est `POST /api/webservice/panels/favicon` (renvoie seulement l’image, rien n’est enregistré). « Sites d’icônes » liste Dashboard Icons, selfh.st/icons, Seeklogo et Iconify et les ouvre dans un nouvel onglet ; copiez l’adresse de l’image d’une icône et collez-la, ou téléchargez-la puis importez-la. Quand l’icône est une image, « Rogner les marges » rogne dans le navigateur les marges transparentes ou de couleur unie pour que le logo soit centré et remplisse l’icône (les SVG ne changent que de viewBox et restent vectoriels ; les images matricielles deviennent un PNG carré ; une adresse d’image est d’abord téléchargée via le point d’accès ci-dessus et le résultat est enregistré dans la configuration ; si les quatre coins ont des couleurs différentes, la marge ne peut pas être déterminée et l’icône reste inchangée). Les icônes texte peuvent avoir une couleur de fond ; vide, elle est choisie d’après le nom. Vous pouvez aussi cliquer sur Choisir pour utiliser une icône intégrée : modules Gately et outils liés comme frp, Tailscale, NetBird et Cloudflare, applications comme Jellyfin, Home Assistant et qBittorrent, systèmes comme OpenWrt, Synology et Proxmox, et icônes génériques comme routeur et serveur (icônes de marque issues de Simple Icons, génériques de Lucide), enregistrées sous la forme `builtin:id`. Les icônes intégrées sont dessinées sur une tuile de leur propre couleur, modifiable ; sur une couleur claire, le motif devient sombre.
- **Page** : titre (le nom du panneau s’il est vide), sous-titre, icône de la page et thème (système, clair, sombre). La page propose une recherche : `/` place le curseur dans le champ, les mots-clés sont séparés par des espaces et recherchés dans les noms, descriptions, adresses et groupes ; Entrée ouvre le premier résultat et `Échap` efface. L’aperçu de l’éditeur génère la page pour un visiteur Internet ou LAN, `{host}` prenant le domaine de l’administration. « Titre de l’onglet » et « Icône de l’onglet » (même écriture que l’icône de la page) reprennent le titre et l’icône de la page quand ils sont vides ; la « Description de la page » va dans la meta description pour les moteurs de recherche et les aperçus de partage et n’apparaît pas sur la page ; le pied de page affiche le logo et le nom de Gately quand il est vide, peut être remplacé par votre propre texte avec un lien `http(s)` facultatif, ou désactivé avec « Masquer le pied de page ». Les groupes nommés se replient d’un clic sur leur titre, l’état est mémorisé par nom de groupe dans le navigateur du visiteur ; un lien cliqué au moins deux fois apparaît dans le groupe « Fréquents » en haut de la page (6 au plus, triés selon les clics comptés dans ce navigateur).
- **Icône d’écran d’accueil** : les pages du panneau déclarent une `apple-touch-icon` et un Web App Manifest (avec icônes 192/512 px et icône masquable), ce qui permet aux visiteurs d’ajouter la page à l’écran d’accueil sous iOS ou Android. Le champ « Icône d’écran d’accueil » de l’onglet « Page » de l’éditeur accepte PNG, JPEG, GIF, WebP, SVG ou ICO et le convertit dans le navigateur en PNG carré, au choix « Image entière » ou « Remplir et recadrer », avec une couleur d’arrière-plan ; un aperçu en direct montre l’icône effective et « Rétablir par défaut » supprime l’icône personnalisée. Ordre d’utilisation : l’icône d’écran d’accueil personnalisée, puis l’icône de la page ou de l’onglet (images bitmap, sur un carré blanc), enfin l’icône par défaut intégrée. Lorsque l’authentification web est activée sur le panneau, l’icône et le manifest restent accessibles sans connexion (ils ne contiennent que l’image de l’icône et le nom du panneau).
- **Moteurs de recherche** : l’onglet « Recherche » de l’éditeur accepte jusqu’à 12 moteurs (noms de 20 caractères au plus, ou choisis dans « Moteurs courants ») ; l’adresse commence par `http://` ou `https://` et utilise `{q}` pour les mots-clés, qui ne peuvent figurer que dans le chemin, la requête ou le fragment, par exemple `https://www.google.com/search?q={q}`. La « Portée de recherche par défaut » est « Cette page » ou l’un des moteurs. Sur la page visiteur, le bouton à gauche du champ de recherche change de portée : « Cette page » filtre seulement les liens de la page ; avec un moteur choisi, Entrée ou le bouton fléché lance la recherche dans un nouvel onglet, tandis que la saisie continue de filtrer la page. Le choix du visiteur est conservé dans le navigateur.
- **Arrière-plan** : « Image d’arrière-plan » accepte une adresse d’image `http(s)` ou une image téléversée (compressée automatiquement, 1 Mo au plus, comptée dans le total d’images du panneau) ; vide, le dégradé par défaut s’applique. « Flou de l’arrière-plan » va de 0 à 20 pixels et « Voile sur l’arrière-plan » de 0 à 90 : plus le voile est dense, plus le texte est lisible. L’« Aperçu » en dessous montre la page en réduit avec les couleurs du panneau et se met à jour quand vous déplacez les curseurs. « Rétablir l’arrière-plan par défaut » retire l’image. Une image téléversée est servie à part par le chemin `/__gately_panel/bg` du site et peut être mise en cache par le navigateur ; la page elle-même ne contient pas les données de l’image.
- **Taille** : chaque lien peut être en 1×1, 1×2 ou 2×2 (lignes × colonnes). En style cartes, 1×1 n’affiche que l’icône (le nom s’affiche au survol), 1×2 est l’icône avec titre et description (par défaut) et 2×2 un grand bloc de deux sur deux, avec l’icône agrandie et le titre et la description en dessous ; en style icônes, 1×1 est l’icône avec son nom (par défaut), 1×2 une tuile large (icône à gauche, nom et description à droite) et 2×2 une grande icône de deux sur deux. Les liens sans taille propre utilisent la taille par défaut de chaque style, y compris quand le visiteur change de style. Pour les tailles autres que 1×1, « Afficher le titre » et « Afficher la description » se décochent séparément, et masquer la description masque aussi l’adresse affichée à sa place.
- **Disposition** : l’onglet Disposition de l’éditeur règle le style des liens : Cartes (icône à gauche ; nom et description à droite ; par défaut) ou Icônes (comme les applis de bureau : grande icône avec le nom en dessous, sans description). Il règle aussi la taille des icônes (24 à 128 px ; 40 pour les cartes et 64 pour les icônes par défaut, 34 et 56 sur mobile ; une fois définie, elle vaut sur ordinateur et sur mobile), le nombre maximal de liens par ligne sur grand écran (1 à 12, moins quand la fenêtre rétrécit ; compté en grandes cartes pour le style cartes, une petite carte en occupe la moitié), le nombre par ligne sur mobile (1 à 8, à 640 px de large ou moins ; les icônes rétrécissent si elles ne tiennent pas), l’espacement (4 à 48 px) et la largeur maximale du contenu (640 à 3840 px, 1200 par défaut) ; vide signifie la valeur par défaut. L’aperçu bascule entre largeur ordinateur et mobile. Deux commutateurs, désactivés par défaut, activent Nombre par groupe (le nombre de liens à côté du titre de chaque groupe) et Pastille d’adresses (les liens ayant d’autres accès affichent le nombre total d’adresses dans une petite pastille au coin supérieur droit de l’icône). « Clic sur les liens à plusieurs adresses » vaut « Afficher la liste des adresses » par défaut ; avec « Ouvrir directement », un clic ouvre aussitôt l’adresse du réseau actuel (LAN ou Internet), et un clic droit (ou la touche menu) sur ordinateur ou un appui long sur le lien sur mobile ouvre le sélecteur d’adresses, sans l’aperçu de lien du système lors de l’appui long. « Noms des icônes » est activé par défaut ; désactivé, le style icônes n’affiche plus le nom sous les icônes (les noms des tuiles larges 1×2 restent affichés). Les visiteurs peuvent aussi passer des cartes aux icônes et changer la taille des icônes dans Réglages de la page ; le choix est enregistré uniquement dans leur navigateur, et Rétablir les valeurs par défaut revient aux paramètres du panneau.
- **Visible après connexion** : les liens cochés ne sont montrés qu’aux visiteurs connectés. Pour les autres, ils sont absents de la page (ni nom ni adresse ne sont envoyés) et l’en-tête a un bouton de connexion et la page indique « Connectez-vous pour voir plus de liens » uniquement lorsqu’elle serait sinon vide parce que tous les liens exigent une connexion ; une fois connecté, les cartes portent un cadenas, que le commutateur « Marque de cadenas » de l’onglet Disposition peut désactiver. Les visiteurs admis par un lien de partage ne comptent pas comme connectés. Le site a besoin de l’authentification web avec « Portée de l’authentification » (`authOptional`) pour que l’accueil du panneau soit public ; l’en-tête affiche alors un bouton de connexion qui ramène au panneau. Si tout le site exige l’authentification, tous les visiteurs sont déjà connectés ; sur un site sans authentification, ces liens ne s’affichent jamais.
- **Groupe visible après connexion** : chaque en-tête de groupe de la liste des liens a un cadenas. Une fois activé, tous les liens du groupe sont traités comme visibles après connexion, y compris ceux ajoutés plus tard, sans les cocher un par un ; les liens sans groupe se règlent de la même façon. Dans l’éditeur de ces liens, l’option apparaît cochée et non modifiable ; un nouveau clic sur le cadenas rend le groupe visible par tous. Enregistré dans `authGroups` du panneau (chaîne vide = sans groupe) ; un groupe sans liens est retiré à l’enregistrement.
- **Renommer un groupe** : le bouton crayon dans l'en-tête d'un groupe de la liste des liens renomme le groupe ; ses liens sont renommés avec lui et gardent leur ordre et leur position. Si le nouveau nom correspond à un groupe existant, les deux groupes sont fusionnés après confirmation. Le réglage « visible après connexion » du groupe est conservé ; quand un tel groupe est fusionné dans un groupe visible par tous, ses liens reçoivent un par un « Visible après connexion », si bien que le renommage ne les montre jamais aux visiteurs non connectés.
- **Langue et réglages du visiteur** : la page suit par défaut la langue du navigateur du visiteur. Avec « Sélecteur de langue » activé dans l’onglet Page, l’en-tête affiche un menu de langue et le choix est stocké dans le cookie `gately_panel_lang` (le cookie ne s’applique plus une fois le sélecteur désactivé). Dans « Réglages de la page », le visiteur peut utiliser sa propre image d’arrière-plan (conservée uniquement dans son navigateur), régler le flou et le voile, ou décocher « Afficher les liens fréquents ». Les visiteurs connectés ont dans l’en-tête un menu utilisateur avec les réglages de la page et la déconnexion, qui demande confirmation.
- **Thème** : les mêmes palettes que le sélecteur de thème de l’interface d’administration (créations Gately et palettes classiques), Émeraude par défaut ; l’éditeur définit le thème par défaut du panneau. Les visiteurs changent de thème avec le bouton palette en haut à droite : mode clair, sombre ou système, une palette (aperçu au survol, et diffusion depuis le point de clic une fois choisie), ainsi qu’une couleur d’accent et un arrondi personnalisés ; sur mobile, le sélecteur s’ouvre en bas de l’écran. Le choix est enregistré dans le navigateur du visiteur, le réglage du panneau s’applique tant qu’il n’a rien choisi, et le choix est partagé avec l’interface d’administration lorsque les deux sont sur le même domaine. Le commutateur « Bouton de thème » est activé par défaut ; désactivé, la page n’affiche pas le bouton palette et utilise toujours le thème et le mode clair ou sombre du panneau, et les choix enregistrés auparavant par le visiteur ne s’appliquent plus. L’aperçu de l’éditeur utilise le réglage du panneau et n’a pas de bouton de thème.
- **Sécurité** : la page est générée côté serveur et noms et descriptions sont échappés. Seuls les styles et le script intégrés portant un nonce aléatoire s’exécutent (`Content-Security-Policy`), les autres sites ne peuvent pas l’intégrer et les images des icônes se chargent avec `no-referrer`. La page dépend de l’adresse du visiteur ; les réponses portent donc `Cache-Control: no-store`. Les images d’arrière-plan téléversées sont versionnées par une empreinte du contenu et servies avec `Cache-Control: private, max-age=86400`, `X-Content-Type-Options: nosniff` et `Content-Security-Policy: sandbox`, si bien que les scripts d’un SVG ne s’exécutent jamais.

Une instance compte au plus 50 panneaux de 500 liens chacun ; un panneau encore utilisé par un site ne peut pas être supprimé. Les comptes et jetons en lecture seule peuvent les consulter. API : `GET|POST /api/webservice/panels`, `PUT|DELETE /api/webservice/panels/{key}`, `PUT /api/webservice/panels/{key}/enable`, `POST /api/webservice/panels/preview` et `POST /api/webservice/panels/favicon`.

## Transport et protocoles

- HTTPS : utilise un certificat du module [Certificats SSL](/fr/docs/modules/ssl) qui couvre le domaine ;
- HTTP sur le même port : un écouteur HTTPS peut aussi accepter le HTTP en clair, le protocole étant reconnu au premier octet de chaque connexion. *Rediriger vers HTTPS* renvoie `http://hôte:port` vers `https://hôte:port` (301 pour GET/HEAD, 308 pour les autres méthodes), utile quand un seul port est disponible et que les visiteurs peuvent se tromper de schéma ; *Servir* répond en HTTP non chiffré. Les validations ACME HTTP-01 restent prises en charge et modifier cette option redémarre l'écouteur ;
- Port HTTP : un écouteur peut ajouter un port HTTP en clair (par exemple 80 à côté d’un écouteur HTTPS sur 443) qui partage tous les sites et réglages avec le port principal, sans créer un autre écouteur HTTP avec les mêmes sites. Avec HTTPS activé, choisissez *Rediriger vers HTTPS* (par défaut) ou *Servir* : la redirection garde le domaine, le chemin et la requête du visiteur et remplace le port par celui de *Adresse d’accès* (le port d’écoute s’il est vide, omis pour 443), en 301 pour GET/HEAD et 308 pour les autres méthodes ; *Servir* répond en HTTP, pratique pour passer de `http://` à `https://`. Les domaines sans site correspondant ne sont pas redirigés : sans site par défaut ils reçoivent le 404 des domaines inconnus, et un site par défaut « fermer la connexion » la ferme, comme en HTTPS (de même pour la redirection HTTP sur le même port). Les validations ACME HTTP-01 restent servies, et le protocole PROXY comme l’ouverture automatique du pare-feu s’appliquent aussi à ce port. Si le port HTTP est occupé, le port principal continue de fonctionner et l’état de l’écouteur en indique la raison ;
- HTTP/3 (QUIC) : à activer sur un écouteur HTTPS pour servir aussi HTTP/3 en UDP sur le même numéro de port, annoncé au navigateur par l'en-tête de réponse `Alt-Svc` ; ce port UDP doit être autorisé dans le pare-feu et la redirection de ports ;
- WebSocket : pris en charge automatiquement par le proxy inverse ;
- Protocole PROXY : un écouteur peut accepter les en-têtes PROXY envoyés par des composants en amont (comme haproxy et frp). Il ne fait confiance qu'aux IP ou sous-réseaux listés dans « Paramètres globaux → Sources PROXY de confiance » ; une liste vide ne fait confiance à aucune source. Le proxy inverse peut envoyer des en-têtes PROXY au backend. `X-Forwarded-Proto: https` sur les connexions d'une source de confiance est aussi pris en compte : les cookies de session reçoivent Secure, les ports qui redirigent le HTTP en clair ne redirigent plus et, avec « Ajouter X-Forwarded-* », https est transmis au backend.

### SNI chiffré (ECH) {#ech}

ECH (Encrypted Client Hello, RFC 9849) chiffre le vrai nom du serveur (SNI) dans la poignée de main TLS. Les équipements sur le chemin ne voient qu'un nom public : scanners et sondes ne peuvent pas déduire du SNI quels sites ce serveur héberge. Activez « ECH » sur un écouteur HTTPS et renseignez le « Nom public » :

1. Le nom public est celui affiché dans la poignée de main externe, par exemple `public.example.com`. Un certificat qui le couvre doit exister dans le module de certificats : quand la configuration ECH d'un visiteur est périmée ou indéchiffrable, le serveur termine la poignée de main avec le certificat de ce nom et renvoie la configuration actuelle pour que le visiteur réessaie ;
2. Après l'enregistrement, Gately génère une paire de clés X25519 pour l'écouteur et affiche l'ECHConfigList (base64). Publiez-la dans le paramètre `ech` de l'enregistrement HTTPS du domaine du site, par exemple `example.com. 300 IN HTTPS 1 . alpn="h2,http/1.1" ech="..."` ; le bouton « Copier l'enregistrement HTTPS » fournit une ligne à adapter ;
3. Quand le navigateur trouve l'enregistrement HTTPS via le DNS, il chiffre le vrai nom dans le ClientHello. Les clients sans ECH et les visiteurs sans enregistrement se connectent comme avant avec un SNI en clair, et les clients TLS 1.2 ne sont pas affectés ;
4. « Renouveler la clé » crée une nouvelle clé courante effective immédiatement, tandis que la précédente continue de déchiffrer jusqu'à la rotation suivante : les visiteurs qui ont l'ancienne configuration en cache fonctionnent pendant la mise à jour du DNS. Modifier le nom public crée aussi une nouvelle clé et conserve la précédente ; désactiver ECH supprime toutes les clés ;
5. La clé privée reste sur le serveur, n'est jamais renvoyée par l'API et n'est pas reprise lors de la copie d'un écouteur (la copie génère les siennes). Modifier les réglages ECH ne redémarre pas l'écouteur et ne coupe pas les connexions existantes.

ECH ne protège que la poignée de main TLS sur TCP ; celle de HTTP/3 (QUIC) transporte toujours un SNI en clair. Les visiteurs doivent aussi disposer d'un résolveur DNS qui renvoie les enregistrements HTTPS (résolveurs DoH/DoT recommandés, sinon la requête elle-même révèle le nom).

### IP réelle du visiteur (derrière un CDN / WAF) {#real-ip}

Lorsqu'un site est derrière un proxy HTTP comme Cloudflare, Alibaba Cloud CDN ou Tencent Cloud CDN, les connexions proviennent des adresses de retour à l'origine du proxy. Renseignez les proxys de confiance (IP ou plages de retour à l'origine du proxy, plusieurs fournisseurs possibles) dans **Paramètres globaux → IP réelle du visiteur** et choisissez les en-têtes d'IP réelle. Gately lit alors l'adresse du visiteur dans les en-têtes et l'utilise pour les journaux d'accès, les listes d'IP autorisées/bloquées, l'accès LAN uniquement, le filtrage par pays, les bannissements après échecs d'authentification, les statistiques, la détection de sondes et les `X-Real-IP` / `X-Forwarded-For` envoyés aux backends.

- Les en-têtes ne sont lus que si le pair d'origine est un proxy de confiance. Le pair d'origine est l'adresse après traitement du protocole PROXY : celle de l'en-tête PROXY pour une connexion venant d'une source PROXY approuvée, sinon le pair TCP. Les en-têtes envoyés par un client connecté directement sont toujours ignorés ;
- Les en-têtes sont vérifiés dans l'ordre choisi et le premier qui donne une adresse valide l'emporte ; sans choix, `X-Forwarded-For` est utilisé. Les en-têtes à plusieurs valeurs comme `X-Forwarded-For` sont lus de droite à gauche en ignorant les proxys de confiance, et la première adresse non approuvée est retenue : les valeurs usurpées à gauche par le client ne sont jamais prises ;
- Ne choisissez que des en-têtes que votre proxy écrase. Cloudflare écrase `CF-Connecting-IP`, par exemple, alors que d'autres proxys transmettent souvent tel quel un en-tête du même nom fourni par le client ; `X-Forwarded-For` est alors plus sûr ;
- Avec Cloudflare, choisissez `CF-Connecting-IP` comme en-tête d'IP réelle : Cloudflare y écrit directement l'adresse du visiteur. `X-Forwarded-For` est lu de droite à gauche en ignorant les proxys de confiance ; si les proxys de confiance contiennent toutes les plages de Cloudflare, une requête envoyée par la sortie propre de Cloudflare (comme Workers) peut porter une adresse usurpée à gauche ;
- `0.0.0.0/0` et `::/0` sont refusés à l'enregistrement ;
- Si le Routage par protocole transmet les connexions aux Services Web via la boucle locale, activez l'envoi de l'en-tête PROXY dans le Routage par protocole et sa réception sur l'écouteur au lieu d'ajouter `127.0.0.1` aux proxys de confiance ; sinon, un visiteur se connectant directement au Routage par protocole pourrait usurper les en-têtes. Les routes de transfert direct du Routage par protocole restent un simple relais TCP et ne sont pas affectées ;
- Les requêtes d'un proxy de confiance portant `X-Forwarded-Proto: https` sont traitées comme HTTPS ;
- Port source du visiteur : quand l'adresse du visiteur vient d'un en-tête, le port source vient uniquement de l'en-tête défini dans « En-tête du port réel » (par exemple `X-Real-Port` écrit par le proxy avec `proxy_set_header X-Real-Port $remote_port` ; l'élément le plus à droite s'il y en a plusieurs). S'il n'est pas défini ou absent, le port est inconnu : les sites avec « Ajouter X-Forwarded-* » n'envoient pas `X-Real-Port` / `X-Forwarded-For-Port` au backend, et les connexions en direct n'affichent que l'adresse. N'indiquez qu'un en-tête que votre proxy écrase, sinon les visiteurs peuvent falsifier le port ;
- Sans proxy de confiance, le comportement est inchangé. Les bannissements au niveau connexion (règles de pare-feu écrites par la Prévention des intrusions) visent la source TCP et sont sans effet sur les visiteurs derrière un CDN ; les bannissements propres aux Services Web s'appliquent à l'adresse réelle.

## Authentification

À configurer dans la page « Sécurité » de l'éditeur de site :

- Authentification web : le navigateur affiche une page de connexion ;
- Authentification Basic : HTTP Basic ;
- Utilisateurs : un `username:password` par ligne, le mot de passe pouvant être un hash bcrypt. Les mots de passe en clair sont convertis en hash bcrypt à l'enregistrement ; l'API et l'interface n'affichent que `********` et le mot de passe d'origine ne peut plus être consulté. En modification, laissez `username:********` ou écrivez seulement `username:` pour conserver le mot de passe de cet utilisateur. Les mots de passe en clair enregistrés par des versions antérieures continuent de fonctionner et sont convertis au prochain enregistrement de leur écoute ; les visiteurs connectés avec ces utilisateurs doivent alors se reconnecter une fois. L'authentification Basic exige au moins un utilisateur lorsqu'elle est activée ; l'authentification web exige au moins un utilisateur ou une identité de connexion tierce lorsqu'elle est activée ;
- Connexion tierce : GitHub, Google, QQ et OIDC sont pris en charge, à partir de vos propres applications OAuth. Les identités autorisées s'écrivent une par ligne sous la forme `provider:account`, par exemple `github:octocat` et `google:me@gmail.com`. Un `#` en fin de ligne ajoute un commentaire, et `github:*` désigne n'importe quel compte de ce fournisseur.

Les fournisseurs de connexion tierce se configurent dans « Paramètres globaux » : saisissez votre propre Client ID / Secret ; après l'enregistrement, le fournisseur est utilisable dans les sites (il n'a pas d'interrupteur d'activation propre ; supprimez-le si vous ne l'utilisez pas), puis définissez aussi une adresse de rappel (elle doit être servie par l'un des écouteurs de Gately, par exemple `https://auth.example.com`). L'URL de rappel à déclarer auprès de GitHub / Google / QQ est :

```text
https://auth.example.com/__gately_auth/oauth/callback
```

Une fois connecté, le navigateur revient à l'adresse du site depuis laquelle la connexion a été lancée, avec un ticket à usage unique ; la connexion tierce ne peut donc être lancée que depuis des adresses qui pointent vers cette instance : le domaine doit correspondre à un domaine saisi dans le site (exact ou générique). Le site par défaut et les sites dont le domaine est `*` reçoivent n'importe quel domaine et n'acceptent que les domaines saisis dans les sites de n'importe quelle écoute, le domaine de l'adresse de rappel, les domaines disposant d'un certificat dans le module Certificats ou l'IP locale sur laquelle la connexion est arrivée. Si l'adresse comporte un port, ce doit être le port de l'écoute, le port HTTP ou le port saisi dans « Adresse d'accès » ; si les visiteurs arrivent par un autre port via une redirection de port du routeur, l'aiguillage de protocoles ou le transfert de port, saisissez le port externe dans l'adresse d'accès de l'écoute. Sinon la connexion est refusée et la raison est écrite dans le journal d'exécution de l'écoute.

La connexion tierce pour l'interface d'administration elle-même se configure séparément dans « Paramètres → Compte et sécurité ».

### Authentification déléguée (Authelia et similaires)

Confiez l'authentification à un service externe, comme `auth_request` de nginx ou `forwardAuth` de Traefik. Cochez « Authentification déléguée » dans la page « Sécurité ». Elle ne peut pas être combinée avec l'authentification Basic ou web sur le même site.

| Champ | Description |
| --- | --- |
| `url` | Le point de vérification, comme `http://127.0.0.1:9091/api/authz/auth-request` pour Authelia |
| `loginUrl` | Où envoyer les visiteurs lorsque le point répond 401, comme `https://auth.example.com/?rd={url}&rm={method}`. `{url}` est l'adresse d'origine (encodée en URL) et `{method}` la méthode de la requête. Lorsqu'il est vide, la réponse du point est renvoyée telle quelle |
| `loginFromLocation` | Si `loginUrl` est vide et que le point répond 401 avec une seule `Location` http(s) absolue, le visiteur y est redirigé en 302, avec `Set-Cookie` et `Cache-Control`. Prévu pour les services qui placent une adresse de connexion dynamique dans le 401, comme le `/api/forward-auth` natif de Casdoor ; toute autre `Location` est ignorée et le 401 est renvoyé tel quel. Désactivé par défaut |
| `copyHeaders` | En-têtes d'identité copiés de la réponse du point vers la requête envoyée au backend ; par défaut `Remote-User`, `Remote-Groups`, `Remote-Email` et `Remote-Name` |

Fonctionnement :

- Chaque requête est d'abord envoyée à `url` en GET sans corps, avec les en-têtes du visiteur (cookies, `Authorization`, etc.) plus `X-Original-Method`, `X-Original-URL`, `X-Original-URI`, `X-Forwarded-Method`, `X-Forwarded-Proto`, `X-Forwarded-Host`, `X-Forwarded-Uri`, `X-Forwarded-For` et `X-Real-Ip`. Le délai d'attente est de 10 secondes ;
- Une réponse 2xx laisse passer la requête, avec les en-têtes d'identité ajoutés ; un 401 redirige vers `loginUrl` (statut 302) ; les autres réponses, comme 403 ou une redirection, sont renvoyées au visiteur ; un service injoignable donne 502 ;
- Les en-têtes d'identité envoyés par les visiteurs sont toujours supprimés, ils ne peuvent donc pas être falsifiés ;
- Elle fonctionne avec les règles de chemin et le « Périmètre d'authentification », de sorte que seuls certains chemins (par exemple `/admin`) exigent une connexion, ainsi qu'avec les liens de partage temporaires.

### Utilisateurs partagés : TOTP et authentification unique {#shared-users}

Définissez les comptes une seule fois et utilisez-les sur plusieurs sites, avec une vérification en deux étapes TOTP facultative. Cela couvre ce pour quoi beaucoup de gens font tourner Authelia.

Sur la page « Web → Utilisateurs d'auth » de la barre latérale (la boîte de dialogue des paramètres globaux du service web n'affiche qu'un résumé et un lien) :

- Ajoutez des utilisateurs avec un nom d'utilisateur et un mot de passe. Les mots de passe sont stockés sous forme de hash bcrypt et ne sont jamais renvoyés par l'API. Pour ajouter le TOTP, cliquez sur « Activer le TOTP », scannez le QR code avec une application d'authentification (Google Authenticator, 1Password, etc.) puis enregistrez. Régénérer la clé invalide l'ancienne ;
- Indiquez éventuellement une adresse e-mail, un nom affiché et des groupes ; l'[authentification unique OIDC](/fr/docs/modules/oidc) les transmet aux applications sous forme de revendications `email`, `name` et `groups`, et les utilisateurs autorisés d'un client OIDC peuvent accorder l'accès par groupe avec `group:nom` ;
- Domaine SSO, comme `example.com` : après connexion sur n'importe quel site de ce domaine ou de ses sous-domaines, les autres sites n'exigent plus de connexion. Il repose sur un cookie de domaine parent (`gately_sso`, valable 7 jours) qui n'est jamais transmis aux backends. Laissez vide pour vous connecter séparément sur chaque site. Plusieurs domaines SSO peuvent être saisis (comme `example.com` et `example.org`) ; les sites de chaque domaine partagent la connexion au sein de ce domaine, les domaines sont indépendants et ne peuvent pas se contenir (comme `example.com` et `a.example.com`).

Sur un site, cochez « Utiliser les utilisateurs partagés » à côté de l'authentification web ou Basic. Les utilisateurs propres au site continuent de fonctionner. Vous pouvez aussi cocher des sites en masse dans la liste des sites de la page Utilisateurs d'auth, regroupée par écoute et filtrable : cocher un site sans authentification active aussi l'auth Web ; décocher un site qui ne s'authentifie qu'avec les utilisateurs partagés l'indique « Authentification désactivée à l'enregistrement », et Enregistrer liste ces sites pour confirmation ; une fois confirmé, leur authentification est désactivée et ils deviennent accessibles sans connexion ; les sites en authentification déléguée ne peuvent pas utiliser les utilisateurs partagés. Les modifications des utilisateurs, d'OIDC et des sites sur la page s'appliquent ensemble quand vous cliquez sur Enregistrer en bas ; si l'une d'elles échoue à la validation, rien n'est enregistré, et quitter la page avec des modifications non enregistrées demande d'abord une confirmation.

Comportement :

- La page de connexion affiche un champ de code de vérification dès qu'un utilisateur partagé a le TOTP. Chaque code ne sert qu'une fois ;
- Changer le mot de passe ou la clé TOTP d'un utilisateur met fin à ses sessions ;
- L'authentification Basic n'accepte que les utilisateurs partagés sans TOTP, car l'invite de mot de passe du navigateur ne permet pas de saisir un code ;
- Les échecs comptent dans la même limitation de débit et le même bannissement automatique que les autres connexions.

Pour que Gitea, OpenList, Grafana et les autres applications sachent quel utilisateur s'est connecté, proposez-leur les utilisateurs partagés via l'[authentification unique OIDC](/fr/docs/modules/oidc).

### Changement de mot de passe en libre-service {#self-service-password}

Activez Changement de mot de passe en libre-service sur la page Utilisateurs d'auth : les utilisateurs partagés peuvent alors changer leur mot de passe sans passer par l'administrateur.

- Rendez-vous sur `https://domaine-du-site/__gately_auth/password` sur un site où Utiliser les utilisateurs partagés est activé ; la page de connexion affiche aussi un lien Changer le mot de passe. Les utilisateurs de l'[authentification unique OIDC](/fr/docs/modules/oidc) peuvent utiliser `/__gately_oidc/password` sur le domaine émetteur ;
- Saisissez le nom d'utilisateur, le mot de passe actuel et deux fois le nouveau (8 à 128 caractères, différent de l'actuel) ; les utilisateurs avec TOTP saisissent aussi un code de vérification ;
- Ensuite, les sessions de l'utilisateur sur tous les sites prennent fin immédiatement et il se reconnecte avec le nouveau mot de passe ; les jetons d'actualisation OIDC émis sont révoqués et les anciens Access Tokens ne permettent plus de lire les informations de l'utilisateur ; les jetons que les applications valident elles-mêmes restent valables jusqu'à leur expiration, et les sessions propres aux applications sont conservées ;
- Après un changement réussi, le même compte ne peut pas changer à nouveau son mot de passe pendant 1 minute, pour éviter que des changements répétés fassent recharger sans cesse FTP et SMB et coupent les connexions des autres ; quand une vérification du service refuse l'enregistrement, le détail est écrit uniquement dans le journal du service web et la page invite à contacter l'administrateur ;
- Un mot de passe actuel ou un code erroné compte dans la même limitation et le même bannissement automatique que les échecs de connexion, et les formulaires envoyés depuis d'autres sites sont refusés ; le journal du service web enregistre l'utilisateur et l'IP source ;
- La même page change aussi le mot de passe des [utilisateurs de fichiers partagés](/fr/docs/modules/tools#shared-users). Chaque type de compte a son propre interrupteur ; si les deux sont activés, la page permet de choisir le type de compte. Les comptes des deux types portant le même nom sont indépendants.

### Connexion par Passkey {#passkey}

Une fois « Connexion par Passkey » activée sur la page Utilisateurs d'authentification, les utilisateurs partagés peuvent se connecter par empreinte, visage ou code PIN de l'appareil au lieu de saisir un mot de passe :

- Ouvrez `https://domaine-du-site/__gately_auth/passkey` sur un site où « Utiliser les utilisateurs partagés » est activé (le lien « Gérer les Passkeys » de la page de connexion y mène) ; les utilisateurs de l'[authentification unique OIDC](/fr/docs/modules/oidc) utilisent `/__gately_oidc/passkey` sur le domaine émetteur. Vérifiez d'abord votre identité avec le nom d'utilisateur et le mot de passe (avec TOTP, saisissez aussi le code), puis ajoutez, consultez ou supprimez vos Passkeys, jusqu'à 10 par utilisateur ;
- Ensuite, cliquez sur « Se connecter avec une Passkey » sur la page de connexion, laissez le navigateur lister les Passkeys disponibles et confirmez par empreinte, visage ou PIN. Ni mot de passe ni code de vérification ne sont demandés (une Passkey inclut la vérification de l'utilisateur). La page de connexion du domaine émetteur OIDC fonctionne de la même façon et poursuit l'autorisation d'origine ;
- Avec un domaine d'authentification unique configuré, la Passkey appartient à ce domaine : enregistrée sur un site quelconque en dessous, elle fonctionne sur tous. Sans domaine, elle n'est valable que sur le domaine du site d'enregistrement. Si le domaine d'authentification unique change, les anciennes Passkeys doivent être réenregistrées . Avec plusieurs domaines d'authentification unique, chaque Passkey fonctionne dans le domaine du site où elle a été enregistrée;
- Les Passkeys ne sont proposées que sur les domaines exacts renseignés dans les sites et sur le domaine émetteur OIDC ; les sites à domaine générique (comme `*.example.com`) et le site par défaut n'offrent ni enregistrement ni connexion par Passkey ;
- HTTPS (ou localhost) et un accès par nom de domaine sont requis, les adresses IP ne fonctionnent pas ; si le navigateur ne prend pas en charge les Passkeys, la page de connexion masque l'entrée ;
- Seule la clé publique est stockée, la clé privée reste sur l'appareil de l'utilisateur. Enregistrer, consulter et supprimer exigent de vérifier d'abord le mot de passe, les authentificateurs qui fournissent un compteur de signatures sont contrôlés contre le clonage, les échecs de connexion partagent la limitation et le blocage automatique des connexions par mot de passe, et les requêtes venant d'autres sites sont refusées ;
- En cas de perte d'un appareil, un administrateur peut modifier l'utilisateur sur la page Utilisateurs d'authentification et supprimer sa Passkey (effet immédiat). Seuls les utilisateurs peuvent enregistrer leurs Passkeys. Lorsqu'un administrateur modifie le mot de passe ou la clé TOTP d'un utilisateur sur la page Utilisateurs d'authentification et enregistre, toutes les Passkeys de cet utilisateur sont supprimées et doivent être réenregistrées ; le changement de mot de passe en libre-service par l'utilisateur conserve ses Passkeys ;
- Le journal du service web enregistre l'ajout, la suppression, la connexion et les échecs des Passkeys avec l'adresse IP d'origine.

### Apparence de la page de connexion {#login-page}

Les pages de connexion, de changement de mot de passe et de gestion des Passkeys de l’authentification web (y compris la page de connexion du domaine émetteur [OIDC](/fr/docs/modules/oidc)) peuvent changer d’apparence. Sur la page « Utilisateurs d'auth », ouvrez « Apparence de la page de connexion → Personnaliser » :

- **Style** : en plus du style par défaut, 9 styles sont intégrés : Écran verrouillé, Scindé, Minimal, Terminal, Lettre, Brutaliste, Aurore, Pixel et Plan. Par défaut, Scindé, Minimal et Lettre suivent le mode clair ou sombre du visiteur, Brutaliste est uniquement clair et les autres uniquement sombres. Un site peut choisir son propre style dans « Sécurité → Style de la page de connexion » ; laissé vide, il suit le réglage global ;
- **Identité visuelle** : couleur principale, image de fond (URL d’image ou envoi jusqu’à 1 Mo, avec assombrissement réglable), logo (remplace l’icône de cadenas, jusqu’à 256 Ko), titre et description (affichés tels quels, non traduits pour les visiteurs) et masquage de la mention Gately en pied de page. Ces réglages s’appliquent à tous les styles ;
- **CSS personnalisé** : ajouté après le style choisi, jusqu’à 32 Ko. La structure de la page est identique pour tous les styles ; les classes courantes sont `body.skin-<style>`, `.bg`, `.card`, `.icon`, `.fields`, `.btn.primary`, `.btn.ghost`, `.otp`, `.modal` et `.foot`. Le caractère `<` du CSS est échappé, il ne peut donc pas insérer de balises ni de scripts. Les images et polices externes référencées dans le CSS sont chargées directement par le navigateur du visiteur et révèlent son IP à ce serveur ; préférez des data URLs ou des adresses du même site ;
- L’aperçu à droite bascule entre les états connexion, vérification en deux étapes et échec, entre clair et sombre et une taille de téléphone, sans exécuter de scripts. Une fois enregistrée, l’apparence s’applique immédiatement à tous les sites avec authentification web ; la logique de connexion et la limitation des tentatives sont les mêmes pour tous les styles.

## Contrôle d'accès

### Liste d'autorisation et liste de blocage d'IP

Le « Contrôle d'accès par IP » de la page « Sécurité » du site peut être désactivé, en liste d'autorisation ou en liste de blocage. La liste accepte une IP ou un sous-réseau par ligne (comme `192.168.1.0/24`), et peut aussi référencer des listes d'IP abonnées.

La « Liste de refus prioritaire » (`ipDenyList` / `ipDenySets`) de la page « Sécurité » du site fonctionne indépendamment du mode d'accès : une source qui correspond est toujours refusée, avant la liste d'autorisation et la liste de blocage, et les règles de chemin ne peuvent pas la contourner ; une adresse également présente dans la liste d'autorisation est refusée aussi. Pour refuser d'abord, placez une liste abonnée d'IP malveillantes dans la liste de refus prioritaire et laissez passer vos propres sous-réseaux avec la liste d'autorisation.

### En cas de refus

**En cas de refus**, dans l'onglet Sécurité du site, détermine le traitement des requêtes rejetées par un bannissement, le contrôle d'accès par IP (règles de chemin comprises) ou le filtre par pays : **Renvoyer 403** par défaut ; **Fermer la connexion** n'envoie rien et coupe la requête, journalisée en 444, comme un site Fermer la connexion. Associé à une liste d'autorisation, cela laisse passer vos propres IP et coupe toutes les autres. La limitation de débit (429) et les blocages du WAF ne changent pas.

Le site par défaut se configure de la même façon : type **Proxy inverse** avec un backend, liste d’autorisation ou de blocage dans Contrôle d’accès par IP (les listes d’IP abonnées décrites plus bas sont utilisables) et **En cas de refus** sur **Fermer la connexion**. Les requêtes présentes dans la liste d’autorisation, ou absentes de la liste de blocage, sont transmises au backend et les autres coupées ; une liste abonnée rafraîchie s’applique immédiatement. Le type de site Fermer la connexion n’a pas de backend et coupe toutes les requêtes.

Fermer la connexion, comme type de site ou comme action de refus, retient seulement la réponse HTTP et ne masque pas que le service fonctionne :

- la poignée de main TCP est terminée, le client sait donc que le port écoute ;
- HTTP/1.x ferme la connexion, alors que HTTP/2 et HTTP/3 ne réinitialisent que la requête et gardent la connexion ouverte, réutilisable ;
- en HTTPS, les domaines sans certificat échouent déjà pendant la poignée de main TLS : les requêtes qui atteignent le site par défaut ont reçu le certificat et les noms de domaine qu'il contient.

Pour que les scanners ne voient ensuite que des délais d'attente, bannissez leurs adresses dans [Prévention d'intrusion](/fr/docs/modules/guard) ; avec la synchronisation du pare-feu, leur trafic est rejeté dans le noyau.

### Admission par frappe et autorisation après connexion {#knock}

La page « Sécurité » du site peut référencer des règles du [Port Knocking](/fr/docs/modules/knock), de deux façons :

- **Admission par frappe** : seules les adresses source disposant d'une autorisation valide de la règle de port knocking choisie peuvent accéder à ce site ; les autres requêtes sont traitées selon « En cas de refus » (renvoyer 403 ou fermer la connexion), comme un refus du contrôle d'accès par IP. Les autorisations proviennent de paquets de knock ou d'une connexion sur un site d'entrée d'autorisation. L'option « Les adresses LAN n'ont pas besoin d'autorisation » laisse passer directement les adresses privées et de lien local (sauf le bouclage). L'admission décide seulement qui peut se connecter au site ; la connexion propre au site et à l'application reste exigée, et les autres personnes derrière la même IP publique peuvent se connecter mais doivent toujours s'identifier. Réglez aussi « En cas de refus » sur « Fermer la connexion » : les visiteurs non autorisés et les scanners ne voient alors pas ce site ;
- **Autoriser après connexion** (`knockGrant`) : ce site sert d'entrée d'autorisation ; lorsqu'un visiteur réussit l'authentification basique ou web de ce site, son IP source obtient une autorisation de la règle de port knocking choisie, et les sites, redirections de ports, routages par protocole et autres entrées qui utilisent cette règle laissent aussitôt passer cette IP. La durée est de 360 minutes par défaut (5 minutes à 7 jours) ; en IPv4, une seule adresse est autorisée, en IPv6 le /64 qui la contient par défaut (ce qui couvre la rotation des adresses temporaires, réglable de /48 à /128). Un visiteur connecté qui continue de visiter ce site renouvelle automatiquement l'autorisation. Le site par défaut ne peut pas servir d'entrée d'autorisation, et une entrée d'autorisation ne peut pas exiger l'admission par la même règle (sinon les visiteurs pas encore autorisés ne pourraient pas se connecter).

La page d'autorisation `https://domaine-d-entree/__gately_knock` (connexion requise) affiche les adresses autorisées et leur expiration, et permet de révoquer le réseau actuel ou toutes les autorisations. Sur mobile, le navigateur se connecte souvent en IPv6 alors que l'application passe par IPv4 : indiquez dans « Sonde double pile » deux domaines de ce site, l'un résolu uniquement en IPv4 (enregistrement A seul) et l'autre uniquement en IPv6 (enregistrement AAAA seul), ajoutés à ce site et couverts par son certificat ; la page d'autorisation visite chacun une fois par un lien signé à usage unique et autorise aussi l'autre famille d'adresses.

Les autorisations sont révoquées automatiquement dans les cas suivants :

- Déconnexion du site d'entrée : le réseau actuel est révoqué ;
- Suppression de l'utilisateur ou changement de son mot de passe, retrait d'une identité de connexion tierce de la liste d'autorisation ;
- Désactivation du site d'entrée, ou site qui ne sert plus d'entrée d'autorisation ; les autorisations obtenues par un administrateur via « Ignorer l'authentification avec session d'administration » sont révoquées quand cette option est désactivée sur le site d'entrée ;
- Désactivation ou suppression de la règle de port knocking. Modifier une règle qui reste active (nom, ports, etc.) révoque seulement les autorisations obtenues par paquet de knock et conserve celles obtenues par connexion web.

Points d'attention :

- Les adresses de bouclage, internes, de lien local et de NAT d'opérateur (100.64.0.0/10, utilisées par Tailscale et NetBird) ne sont jamais autorisées : à travers ce genre de tunnel, tous les visiteurs apparaissent avec la même adresse, et l'autoriser reviendrait à autoriser tout le monde ;
- Si un CDN ou un proxy inverse se trouve devant Gately, configurez les [proxys de confiance](#real-ip) pour obtenir l'IP réelle du visiteur ; faute de quoi c'est l'adresse du proxy qui est autorisée ;
- Lorsque Gately tourne sur un réseau Docker bridge, les visiteurs externes peuvent apparaître avec l'adresse du pont (172.x) : activer alors « Les adresses LAN n'ont pas besoin d'autorisation » laisse passer tout le monde ; il en va de même pour un relais par frp, un tunnel, etc. qui ne transmet pas l'IP réelle ;
- Chaque utilisateur détient au plus 16 autorisations simultanées par règle ; au-delà, celle qui expire le plus tôt est remplacée ;
- Les autorisations sont conservées en mémoire : après un redémarrage de Gately, il faut rouvrir la page d'autorisation (ou n'importe quelle page authentifiée du site d'entrée) pour être de nouveau autorisé.

Lorsque la règle de port knocking a le blocage par le pare-feu activé, les autorisations obtenues par connexion web sont aussi inscrites dans les ensembles d'autorisation du pare-feu du système : après connexion, vous pouvez par exemple vous connecter directement au port SSH protégé. Voir [Port Knocking](/fr/docs/modules/knock#web-grant).

### Listes d'IP abonnées

Ajoutez des listes dans « Paramètres globaux → Listes d'IP abonnées » : indiquez l'URL de téléchargement et l'intervalle d'actualisation (24 heures par défaut) ; si l'URL (par exemple GitHub) est inaccessible en direct, choisissez le proxy global de mise à jour ou saisissez une adresse de proxy dans « Proxy de téléchargement ». Gately télécharge la liste périodiquement et la met en cache dans le répertoire de configuration, elle reste donc utilisable après un redémarrage sans accès à Internet. Le contenu comporte une IP, un CIDR ou une plage `début-fin` par ligne ; tout ce qui suit `#`, `;` ou `//` est un commentaire. Pour les plages d'IP des provinces et villes chinoises, vous pouvez par exemple utiliser `https://metowolf.github.io/iplist/data/cncity/440000.txt` (province du Guangdong) de [metowolf/iplist](https://github.com/metowolf/iplist).

- Les listes d'autorisation et de blocage des sites et des règles de chemin peuvent référencer plusieurs listes, vérifiées avec les plages saisies à la main : correspondre à l'une d'elles suffit pour être dans la liste ;
- Si le contenu téléchargé est illisible (par exemple une page d'erreur), la liste précédente est conservée, la raison est affichée sur la liste et un nouvel essai a lieu une heure plus tard ;
- Tant qu'une liste n'a pas été téléchargée, elle est traitée comme vide : une liste d'autorisation refuse alors l'accès, et une liste de blocage ne bloque rien de plus ;
- Désactiver une liste encore référencée fait refuser toutes les sources aux listes d'autorisation qui l'utilisent, et les listes de blocage qui l'utilisent ne bloquent plus aucune source ;
- La suppression d'une liste référencée est refusée.

### Règles de chemin

Dans « Règles de chemin » de la page « Sécurité », remplacez l'authentification et les paramètres d'IP du site par préfixe de chemin :

| Champ | Valeurs |
| --- | --- |
| `prefix` | Un préfixe de chemin commençant par `/`, comme `/admin` |
| `auth` | Hériter du site (vide), `off` (aucune authentification), `on` (authentification requise) |
| `ipMode` / `ipList` | Hériter du site (vide), `whitelist` ou `blacklist`, avec une liste d'IP ou de sous-réseaux |

Règles de correspondance :

- Le préfixe le plus long l'emporte ;
- La correspondance respecte les frontières de segments de chemin : `/admin` correspond à `/admin` et `/admin/x`, mais pas à `/administrator` ;
- Le chemin de la requête est d'abord normalisé (`.`, `..` et les barres obliques en double sont supprimés) puis comparé, de sorte que `/public/../admin` est traité comme `/admin` ;
- Une seule règle peut être configurée pour un même préfixe.

L'option « Portée de l'authentification » (`authOptional`) : une fois cochée, l'authentification ne s'applique qu'aux chemins marqués « Requis » dans les règles, et tous les autres chemins sont publics. Cette option nécessite d'activer d'abord l'authentification Basic ou web.

L'option « Ignorer l'authentification avec session d'administration » (`adminPass`) : lorsqu'elle est cochée, les administrateurs connectés à la console Gately n'ont plus à s'authentifier sur ce site (authentification basique ou web). Elle suppose un domaine d'authentification unique défini dans les [utilisateurs partagés](#shared-users) et l'ouverture de la console en HTTPS via un site de ce domaine (l'ouvrir directement par IP et port, ou en HTTP, ne produit aucun justificatif) : quand l'administrateur visite la console, le site écrit dans le domaine un justificatif `gately_admin` qui ne vaut que pour l'authentification des sites, n'est pas transmis aux applications backend et ne permet pas d'appeler les API d'administration. Le justificatif est lié à cette session et cesse d'être valide immédiatement après la déconnexion, la déconnexion de tous les appareils, un changement de mot de passe ou l'expiration de la session ; les comptes en lecture seule n'en reçoivent pas. L'identité du visiteur est enregistrée sous `gately:utilisateur` et les comptes propres du site continuent de fonctionner.

Avec plusieurs domaines d'authentification unique, l'identifiant n'est écrit que dans le domaine du site par lequel l'administrateur a ouvert l'administration ; pour que les sites d'un autre domaine se passent aussi d'authentification, ouvrez une fois l'administration via un site de ce domaine. Les sites hors de tout domaine d'authentification unique (par exemple l'administration sur `vanjay.cn`, le site sur `thevast.uk` et seul `vanjay.cn` configuré) ne sont pas concernés par l'option et gardent leur propre authentification.

L'option « Faire confiance aux utilisateurs connectés » (`trustAuthUsers`) : une fois cochée, les visiteurs authentifiés par l'authentification Gately de ce site contournent le WAF et leurs requêtes ne sont pas comptées par le sondage de chemins web de la prévention d'intrusion. Elle sert quand le WAF ou les règles 404 / chemins leurres bloquent vos propres utilisateurs par erreur. Seuls les identifiants émis par Gately comptent : sessions d'authentification web et de connexion tierce, authentification unique des utilisateurs partagés et authentification basique (les identifiants basiques ne sont considérés comme fiables qu'après une première vérification réussie et cessent de l'être dès que le mot de passe change ou que l'utilisateur est supprimé) ; l'authentification déléguée et les liens de partage ne comptent pas. Pour la connexion tierce, seules les identités listées une à une dans la liste d'autorisation sont fiables (comparées au compte ou à l'un de ses alias, comme l'ID numérique GitHub ou le sub OIDC) ; les identités autorisées par un joker comme `github:*` se connectent et accèdent au site normalement, mais leurs requêtes passent toujours par le WAF et le sondage de chemins, car un joker admet quiconque peut créer un compte chez ce fournisseur. Les adresses bannies, le contrôle d'accès par IP et par pays et la limitation de débit restent appliqués, et les échecs de connexion sont toujours comptés. Cette option nécessite d'activer d'abord l'authentification Basic ou web ; les requêtes des utilisateurs connectés ne sont alors plus protégées par le WAF, n'activez-la que pour des utilisateurs de confiance.

Avec un Gately à deux niveaux (un Gately externe, par exemple sur un VPS, ne fait que WAF et proxy inverse, un Gately interne gère la connexion), l'instance externe ne peut pas vérifier les sessions émises par l'interne : utilisez plutôt le marqueur d'authentification. Saisissez la même « Clé du marqueur d'authentification » dans les paramètres globaux du service web des deux (au moins 16 caractères ; cliquez sur « Générer » et copiez-la de l'autre côté), activez « Faire confiance aux utilisateurs connectés » sur le site interne, et cochez « Transmettre les cookies de connexion Gately » et « Faire confiance au marqueur d'authentification du backend » (`trustBackendAuth`, disponible quand le site n'active pas lui-même d'authentification) sur le site de proxy inverse externe. Pour les utilisateurs connectés de confiance, l'instance interne renvoie un marqueur signé dans l'en-tête de réponse `X-Gately-Auth`, lié à un hachage de l'identifiant utilisé par la requête (cookie de session ou en-tête Authorization), valable 5 minutes et renouvelé à chaque réponse. Une fois que l'instance externe a vérifié la signature et confirmé que le marqueur est lié à l'identifiant de la requête en cours, les requêtes suivantes avec cet identifiant contournent le WAF externe et ne sont pas comptées par le sondage de chemins. La première requête avec un identifiant passe encore par le WAF externe (le WAF vérifie la requête avant qu'elle soit transmise au backend). Un Gately dont la clé est configurée supprime l'en-tête du même nom écrit par les applications backend, et le marqueur n'est jamais renvoyé au visiteur ; un marqueur intercepté ou rejoué depuis un cache ne peut pas laisser passer un autre identifiant. Modifier ou vider la clé met immédiatement fin à ce que l'instance externe laissait passer ; après la fin d'une session interne, l'instance externe peut encore contourner le WAF pour cet identifiant pendant 5 minutes au plus, mais la requête elle-même est rejetée par l'authentification interne.

### Liens de partage temporaires

Une fois l'authentification Basic ou web activée, vous pouvez créer des liens de partage pour un site afin que des visiteurs y accèdent sans compte :

| Champ | Description |
| --- | --- |
| Nom | Une étiquette, par exemple « Pour Alice » |
| Expiration | Laissez vide pour aucune expiration |
| Utilisations `maxUses` | Nombre maximal de fois où le lien peut être utilisé ; 0 signifie illimité. Le compteur est réinitialisé après un redémarrage |
| Limite de chemin `pathPrefix` | Lorsqu'il n'est pas vide, le lien ne donne accès qu'aux chemins sous ce préfixe ; il doit commencer par `/` |

Un visiteur ouvre `https://domain/any-path?_gs=token` pour obtenir une session. Après une utilisation réussie, le serveur dépose un cookie d'accès sans connexion et redirige vers l'adresse sans le paramètre `_gs`. La session dure au plus 24 heures et jamais au-delà de l'expiration du lien. Un jeton invalide est traité comme une visite normale et ne révèle pas la cause de l'échec. Les sessions déjà émises deviennent immédiatement invalides une fois le lien supprimé. Le jeton est généré après l'enregistrement (16 caractères au minimum), et le lien complet peut être copié dans l'interface.

### Limitation de débit des échecs d'authentification et bannissement automatique

- Après 10 échecs d'authentification depuis la même IP source en 15 minutes, les tentatives suivantes sont rejetées pendant un certain temps ;
- Sous « Paramètres globaux → Bannissement automatique → Bannir après échec d'authentification », saisissez un nombre de minutes (0 à 43200) ; l'IP source est bannie à 10 échecs. 0 signifie aucun bannissement, limitation de débit uniquement ;
- Un événement `AuthBanned` est publié lorsqu'un bannissement automatique se déclenche, et il peut être envoyé via le [Centre de notifications](/fr/docs/modules/notify) ;
- Les adresses IPv6 sont comptées et bannies par sous-réseau /64.

### Liste de bannissement

La liste de bannissement dans « Paramètres globaux » affiche les IP actuellement bannies, la raison (échecs d'authentification répétés ou bannissement manuel) et l'heure d'expiration, et chaque entrée peut être levée avec « Débannir ». Vous pouvez aussi bannir manuellement : saisissez une IP et un nombre d'heures (1 à 720, soit 30 jours au maximum) ; l'API utilise 24 heures par défaut. Les adresses de bouclage et celles des proxys de confiance ne peuvent pas être bannies manuellement, pour la raison indiquée plus bas sous **Fermer et bannir**. Cochez **Permanent** pour bannir sans expiration (seconds à -1 dans l'API).

La liste de bannissement est partagée avec la [prévention d'intrusion](/fr/docs/modules/guard) : quand ce module est activé, cette section n'affiche que le nombre de bannissements et renvoie à sa page pour les gérer. Les bannissements s'appliquent aussi à la redirection de ports, à STUN et aux autres services, et sont rejetés dans le pare-feu du système quand la synchronisation est activée ; avec « Ignorer les adresses du LAN », ces adresses ne sont jamais bannies automatiquement.

### Filtre de pays GeoIP

Le « Filtre de pays » d'un site propose trois modes : désactivé, autoriser uniquement et refuser. Saisissez des codes pays ISO à deux lettres séparés par des virgules, comme `CN, HK, US`. Au moins un pays est requis lorsque le filtre est activé.

- Le filtrage dépend d'une base GeoIP, que vous devez d'abord importer sous « Paramètres globaux → Base GeoIP » : téléversez un fichier `.mmdb` (un `.mmdb.gz` ou l'archive `.tar.gz` fournie par MaxMind conviennent aussi), ou saisissez une URL de téléchargement (« Proxy de téléchargement » utilise par défaut le proxy global de mise à jour ; sans proxy de mise à jour configuré, la connexion est directe). MaxMind GeoLite2, DB-IP et d'autres bases de pays ou de villes sont pris en charge ; la limite de téléversement est de 257 Mo, et la base décompressée peut atteindre 256 Mo ;
- Lorsqu'aucune base n'est chargée, le filtrage n'a aucun effet (tous les visiteurs passent) et l'interface affiche un avertissement ;
- Les adresses de réseaux privés sont toujours autorisées ;
- En mode « Refuser », les adresses dont le pays est introuvable dans la base sont autorisées.

### Localisation des IP {#ip-geo}

Avec une base GeoIP importée, l'interface d'administration indique la localisation des adresses IP partout où elle les affiche : audit des visiteurs, principales IP sources des statistiques de site, connexions en cours, listes de bannissement (y compris la protection contre les intrusions), journaux des modules, IP actives de la topologie réseau (masquées pendant l'anonymisation), audit des opérations et adresses autorisées par le port knocking.

- Une base de pays n'affiche que le pays ; une base de villes (comme DB-IP City Lite ou MaxMind GeoLite2-City) affiche aussi la région et la ville. Les noms suivent la langue de l'interface, avec repli sur l'anglais quand la base ne la fournit pas. La base de villes DB-IP ne contient que des noms anglais ;
- Les adresses privées et locales sont marquées « LAN » sans base ; les journaux ne les marquent pas ;
- Les recherches utilisent uniquement la base importée sur cette machine : les adresses des visiteurs ne sont transmises à aucun tiers ;
- Désactivable dans « Paramètres globaux → Afficher la localisation des IP » ; le réglage s'applique à ce navigateur uniquement ;
- La région et la ville proviennent de bases d'adresses publiques. Les adresses IPv6 et mobiles sont souvent rattachées au lieu d'enregistrement de l'opérateur : considérez-les comme une indication.

## Backends par chemin

Pour un site en proxy inverse, envoyez les requêtes sous un préfixe de chemin vers d'autres backends, comme `location /api/ { proxy_pass ...; }` de nginx. Ajoutez-les sous « Backends par chemin » dans la page « Général » de l'éditeur de site.

| Champ | Description |
| --- | --- |
| `prefix` | Un préfixe de chemin comme `/api/`. La correspondance respecte les frontières de segments de chemin : `/api` et `/api/` correspondent tous deux à `/api` et `/api/x`, mais pas à `/apix` |
| `targets` | Les backends de ce chemin, écrits comme les backends du site. Lorsque le champ est vide, les backends du site sont utilisés et seuls les en-têtes ci-dessous sont ajoutés |
| `requestHeaders` | En-têtes de requête ajoutés pour ce chemin, un `Key: Value` par ligne. Ils sont appliqués après ceux du site, et un en-tête du même nom remplace celui du site |
| `stripPrefix` | Si activé, le préfixe du chemin est retiré avant la transmission : `/api/zyqd/abc` arrive au backend sous la forme `/abc`, comme nginx `proxy_pass http://backend/;`. Le chemin de l'adresse du backend est placé devant le chemin restant ; la query est conservée. Désactivé par défaut |
| `upstreamH2c` | Indique si ce chemin se connecte aux backends http:// en HTTP/2 en clair (h2c) : non défini, le réglage du site s'applique ; `true` l'active, `false` le désactive. Quand un domaine sert des pages web et du gRPC (comme NetBird), laissez le réglage du site désactivé et mettez `true` uniquement sur les chemins gRPC. Un chemin qui suit le backend du site et ne change que h2c ouvre ses propres connexions vers ce même backend |

- Le préfixe le plus long l'emporte. Par défaut le chemin est transmis tel quel ; avec `stripPrefix`, le préfixe est d'abord retiré (le chemin est normalisé pour `//`, `.` et `..` avant le retrait, les segments point ne peuvent donc pas contourner le préfixe) ;
- À l'import nginx, un `proxy_pass` avec URI comme `location /api/ { proxy_pass http://backend/; }` devient une règle avec `stripPrefix` activé ; si l'URI est identique au préfixe ou absent, le chemin est transmis tel quel ;
- Les autres réglages du site, comme l'option Host, la vérification du certificat, les en-têtes transmis, le protocole PROXY, la politique de répartition de charge et les vérifications d'état, s'appliquent à chaque backend par chemin ;
- La compression, la limitation de débit, le cache et les réécritures s'appliquent à l'ensemble du site.

## Répartir par utilisateur {#user-routes}

Pour un site en proxy inverse, envoyez les requêtes de chaque utilisateur connecté vers ses propres backends, comme `map $remote_user $backend` de nginx. Le site doit d'abord avoir l'authentification Basic, l'authentification web ou l'authentification déléguée activée. Ajoutez ensuite des règles sous « Répartir par utilisateur » dans la page « Sécurité » de l'éditeur de site : chaque règle indique un ensemble d'utilisateurs et les backends de ces utilisateurs, écrits comme les backends du site.

Les sites de redirection, de fichiers statiques, de panneau de navigation et de texte fixe peuvent aussi router par utilisateur : les utilisateurs correspondant à une règle passent par le proxy inverse vers ses backends, tandis que les utilisateurs non listés et les visiteurs non connectés sur les chemins publics reçoivent la réponse normale du type de site. Par exemple, les administrateurs accèdent au backend d'administration et les autres utilisateurs connectés sont redirigés vers une page d'aide ou voient un texte fixe « accès refusé ». Les options de backend de l'onglet Général ainsi que l'équilibrage de charge, les délais du backend et les contrôles de santé de l'onglet Trafic s'appliquent alors aux backends par utilisateur ; le cache des réponses reste réservé aux sites en proxy inverse. Les sites qui ferment la connexion ne passent pas par l'authentification et ne peuvent pas router par utilisateur.

Les utilisateurs sont reconnus par ces identifiants :

- Le nom d'un utilisateur du site ou d'un [utilisateur partagé](#shared-users) ;
- Pour une connexion tierce, `fournisseur-key:identifiant`, par exemple `github:octocat` ; les autres identifiants de cette identité correspondent aussi ;
- Pour l'authentification déléguée, le `Remote-User` copié depuis la réponse du service d'authentification.

Répartition :

- Les utilisateurs non listés, ainsi que les visiteurs non connectés sur les chemins publics (chemins qui ne demandent aucune authentification), utilisent les backends du site. Sur les chemins publics, un visiteur déjà connecté par l'authentification web est lui aussi réparti selon son identité, si bien que les pages d'une même application arrivent sur le même backend ;
- Les backends par chemin qui ont leurs propres backends (voir la section précédente) sont prioritaires ; ceux qui ajoutent seulement des en-têtes utilisent les backends de l'utilisateur ;
- Avec le cache de réponses en mémoire activé, la clé de cache inclut la règle utilisateur choisie et, si [Transmettre l’identité](#identity-headers) est configuré, l'identité transmise au backend, afin que les réponses de backends ou d'utilisateurs différents ne se mélangent pas.

L'enregistrement vérifie que l'authentification est activée sur le site, que chaque règle comporte au moins un utilisateur et des backends valides, et qu'aucun utilisateur ne figure dans deux règles. Dans la liste des sites, un site doté de règles par utilisateur affiche une étiquette avec le nombre de règles.

### Transmettre l’identité {#identity-headers}

« Transmettre l’identité » place l'identité de l'utilisateur connecté dans des en-têtes de requête pour le backend, pour les applications qui identifient les utilisateurs par en-tête ; Firefly III, par exemple, identifie les comptes par `Remote-Email`. Chaque ligne choisit un champ et un nom d'en-tête :

| Champ | En-tête courant | Source |
|---|---|---|
| Nom d’utilisateur | `Remote-User` | Le nom de l'utilisateur du site ou de l'utilisateur partagé ; `clé-fournisseur:id` pour la connexion tierce ; `Remote-User` pour l'authentification déléguée |
| E-mail | `Remote-Email` | L'e-mail de l'utilisateur partagé, ou le `Remote-Email` recopié par l'authentification déléguée |
| Nom affiché | `Remote-Name` | Le nom affiché de l'utilisateur partagé, ou le `Remote-Name` recopié par l'authentification déléguée |
| Groupes | `Remote-Groups` | Les groupes de l'utilisateur partagé (séparés par des virgules), ou le `Remote-Groups` recopié par l'authentification déléguée |

- « Ajouter les en-têtes Remote-* courants » ajoute en une fois les lignes du tableau pour les champs que fournit la méthode de connexion actuelle ;
- L'e-mail, le nom affiché et les groupes ne peuvent être choisis que sur les sites utilisant des [utilisateurs partagés](#shared-users) ou l'authentification déléguée ; les utilisateurs du site et la connexion tierce n'ont qu'un nom d'utilisateur. Quand les informations d'un utilisateur partagé changent, les sessions ouvertes transmettent aussitôt les nouvelles valeurs ; un utilisateur du site portant le même nom qu'un utilisateur partagé ne transmet que le nom d'utilisateur lorsqu'il se connecte avec le mot de passe de l'utilisateur du site ;
- L'authentification déléguée ne fait confiance qu'aux en-têtes qu'elle recopie : si `Remote-Email` et consorts ne figurent pas dans la liste de copie, les mêmes en-têtes envoyés par le visiteur ne sont jamais pris comme identité ; si le service d'authentification ne renvoie pas `Remote-User`, rien d'autre n'est transmis ;
- Les mêmes en-têtes envoyés par le visiteur sont toujours supprimés, y compris les écritures avec un tiret bas à la place du tiret (comme `Remote_Email`), ils ne peuvent donc pas être falsifiés ; les visiteurs non connectés ou arrivant par un lien de partage ne reçoivent aucune identité, et un en-tête n'est pas envoyé si sa valeur est vide ;
- L'enregistrement vérifie que les noms d'en-tête sont valides et uniques (sans tenir compte de la casse, `-` et `_` étant considérés comme identiques), qu'ils ne font pas partie des en-têtes qui influent sur la transmission ou l'authentification, comme `Host`, `Cookie`, `Authorization` ou `X-Forwarded-For`, et qu'ils ne reprennent pas un en-tête de requête du site ou d'une règle de chemin, qui écraserait le résultat de l'authentification ; 16 lignes au plus ;
- « Transmettre le nom d’utilisateur » des versions précédentes apparaît comme une ligne de nom d'utilisateur lors de la modification du site et rejoint cette liste à l'enregistrement.

## Améliorations du proxy inverse

Ces options se trouvent dans la page « Trafic » de l'éditeur de site.

### Backends, poids et secours

La liste des backends accepte une adresse par ligne, éventuellement suivie de paramètres :

```text
http://10.0.0.2:8080 weight=3
http://10.0.0.3:8080 backup
```

- `weight=N` : poids, un entier de 1 à 100, 1 par défaut ;
- `backup` : un backend de secours, utilisé uniquement lorsque tous les backends hors secours sont indisponibles. Lorsque tous les backends sont indisponibles, tous ceux hors secours sont réessayés.
- Quand un backend est injoignable (connexion refusée, hôte inaccessible ou délai de connexion dépassé), la même requête est relancée aussitôt sur le backend suivant, d'abord les autres backends principaux puis les secours, avec au plus 3 backends. La requête n'a pas encore été envoyée à ce stade, renvoyer un POST ou une requête similaire est donc sûr. Les échecs après l'établissement de la connexion ne sont pas relancés, et le backend en échec compte toujours pour la vérification passive.

### Politique de répartition de charge

| Option de l'interface | `lbPolicy` | Description |
| --- | --- | --- |
| Tourniquet (pondéré) | Vide | Par défaut |
| Aléatoire (pondéré) | `random` | |
| Hash d'IP (sessions persistantes) | `ip_hash` | Une même IP cliente va toujours vers le même backend |
| Moins de connexions | `least_conn` | Choisit la plus petite valeur de connexions / poids |

### Vérifications d'état

L'interrupteur de vérification active est désactivé par défaut. Champs et valeurs par défaut une fois activée :

| Champ | Valeur par défaut | Plage |
| --- | --- | --- |
| Mode `mode` | `http` | `http` (requête sur le chemin de vérification ; un code de statut inférieur à 400 est considéré comme sain) ou `tcp` (teste seulement la connexion) |
| Chemin `path` | `/` | Commence par `/`, mode http uniquement |
| Intervalle `interval` | 10 secondes | 1 à 3600 |
| Délai d'attente `timeout` | 3 secondes | 1 à 60 |
| Échecs consécutifs `fails` | 3 échecs le marquent indisponible | 1 à 20 |
| Succès consécutifs `passes` | 2 succès le rétablissent | 1 à 20 |

Lorsque l'envoi du protocole PROXY au backend est activé, les vérifications HTTP passent automatiquement en TCP.

Les vérifications passives sont toujours actives : parmi plusieurs backends, un backend ayant subi 3 échecs de connexion consécutifs est mis en pause 30 secondes avant d'être sondé de nouveau (un backend unique sans vérification active n'est jamais retiré). Une fois les vérifications actives activées, le rétablissement dépend entièrement de leurs résultats. Lorsque l'état d'un backend change, des événements upstream-down et upstream-recovered sont publiés, et ils peuvent être envoyés via le [Centre de notifications](/fr/docs/modules/notify).

### Délais du backend {#backend-timeouts}

Délais des connexions d'un site proxy inverse vers ses backends, en secondes ; 0 utilise la valeur par défaut. Les backends par chemin et par utilisateur utilisent les mêmes réglages.

| Champ | Défaut | Plage | Signification |
| --- | --- | --- | --- |
| Connexion `timeouts.connect` | 10 s | 1 à 300 | Établir la connexion TCP avec le backend |
| Négociation TLS `timeouts.tlsHandshake` | 10 s | 1 à 300 | Terminer la négociation TLS avec un backend HTTPS |
| En-têtes de réponse `timeouts.responseHeader` | Aucune limite | 1 à 86400 | Attendre les en-têtes de réponse du backend une fois la requête et son corps envoyés |

- Le délai des en-têtes ne couvre que l'attente avant leur arrivée ; le corps de la réponse, les téléchargements et les connexions longues comme WebSocket et SSE ne sont pas concernés ensuite. Pour les gros envois, le décompte commence une fois le corps de la requête entièrement envoyé ;
- Un dépassement renvoie 504 (Gateway Timeout) ; les autres erreurs, comme une connexion refusée, renvoient 502. Les dépassements comptent pour la vérification passive comme les échecs de connexion ;
- Augmentez le délai de connexion pour les backends lents à démarrer ou derrière des liens lents ; définissez un délai d'en-têtes quand un backend bloqué doit échouer vite.

### Délais des visiteurs {#client-timeouts}

Délais d'inactivité envers les visiteurs, en secondes ; 0 utilise la valeur par défaut de 60 secondes (comme les valeurs par défaut de `client_body_timeout` et `send_timeout` dans nginx). Tous les types de site sauf Fermer la connexion peuvent les définir.

| Champ | Défaut | Plage | Signification |
| --- | --- | --- | --- |
| Corps de requête `clientTimeouts.readIdle` | 60 s | 1 à 3600 | Attente maximale d'une seule lecture du corps de requête |
| Réponse `clientTimeouts.writeIdle` | 60 s | 1 à 3600 | Attente maximale d'une seule écriture de la réponse |

- Seule une lecture ou écriture bloquée est chronométrée : les gros envois et téléchargements qui progressent, l'attente du backend et les connexions longues comme WebSocket ne sont pas concernés ;
- Les visiteurs qui envoient le corps ou lisent la réponse extrêmement lentement (slowloris, slow read) sont déconnectés et ne peuvent pas occuper les connexions longtemps ;
- Un dépassement à la lecture du corps renvoie 408 et ferme la connexion sans compter pour la vérification passive du backend ; un dépassement à l'écriture ferme la connexion ;
- S'applique à HTTP/1, HTTP/2 et HTTP/3.

### Compression

La compression peut être activée pour les sites en proxy inverse, en fichiers statiques et en texte fixe (pas pour les sites de redirection). Selon `Accept-Encoding`, `br` est préféré, puis `gzip`.

- Seul le contenu de type texte est compressé : `text/*`, JSON, JavaScript, XML, XHTML, RSS / Atom, WebAssembly et SVG ; `text/event-stream` est exclu ;
- Les réponses dont le `Content-Length` déclaré est inférieur à 256 octets sont laissées telles quelles ;
- Les réponses ayant déjà un `Content-Encoding` sont laissées telles quelles ; les requêtes de mise à niveau WebSocket passent directement ;
- Après compression, les ETag forts sont convertis en ETag faibles.

### Limitation de débit par IP

Limitation de débit à jeton (token bucket) par IP cliente. Champs :

| Champ | Description |
| --- | --- |
| `rate` | Requêtes autorisées par seconde |
| `burst` | Capacité de rafale. Lorsque `rate` est défini et que `burst` vaut 0, il prend par défaut la valeur de `rate` arrondie à l'inférieur plus 1 |
| `maxConns` | Nombre maximal de requêtes simultanées par IP ; 0 signifie illimité |

Lorsque la limitation de débit est activée, au moins l'un de `rate` et `maxConns` doit être défini.

### Cache de réponses en mémoire

S'applique uniquement aux sites en proxy inverse. Le cache réside en mémoire et utilise l'éviction LRU.

| Champ | Valeur par défaut | Plage |
| --- | --- | --- |
| `ttl` durée par défaut | 0 | 0 à 30 jours (en secondes). Lorsque l'amont ne déclare aucune directive de cache, les réponses 200 sont mises en cache pendant cette durée ; 0 signifie que seules les réponses explicitement autorisées par l'amont sont mises en cache |
| `maxMb` capacité du cache | 64 | 1 à 4096 Mo |

Règles de mise en cache :

- Seules les requêtes GET sont mises en cache, et la requête ne doit contenir ni en-tête `Range`, ni `Cache-Control: no-cache` ;
- Les requêtes avec identifiants ne sont pas mises en cache : un en-tête parmi `Authorization`, `Proxy-Authorization`, `Cookie`, `X-Api-Key`, `X-Auth-Token`, `X-Access-Token`, `X-CSRF-Token`, `X-Emby-Token`, `X-Emby-Authorization`, `X-MediaBrowser-Token`, `X-Plex-Token`, `X-Jellyfin-Token`, ou un paramètre de requête `api_key`, `X-Plex-Token`, `token`, `access_token` (noms de paramètres insensibles à la casse) ;
- Un en-tête `Cookie` qui ne contient que les cookies de connexion propres à Gately ne compte pas comme identifiant et est mis en cache normalement : toujours pour le cookie `gately_admin` de la session d'administration émis par cette instance (avec la transmission des cookies de connexion Gately activée, un identifiant de même nom que cette instance ne peut pas vérifier est transmis au backend et compte comme identifiant), et pour `gately_sso` de l'authentification unique, la session du site `gately_site_*` émise par cette instance (un cookie de ce nom non émis par cette instance parvient tel quel au backend et compte toujours comme identifiant) et `gately_oauth_nonce` de la connexion tierce quand le site n'active pas « Transmettre les cookies de connexion Gately » (le cache se trouve après l'authentification, les visiteurs non connectés ne l'atteignent jamais) ; tout autre cookie ou un en-tête illisible empêche toujours la mise en cache ;
- Les requêtes dont le chemin brut contient `;`, `\`, `%2F`, `%5C` (insensible à la casse) ne sont pas mises en cache, car après normalisation le backend peut comprendre ces chemins autrement ;
- Seules les réponses de statut 200 sont mises en cache ; une réponse est ignorée si elle contient `Set-Cookie`, `Vary: *`, ou un `Cache-Control` valant `no-store` / `private` / `no-cache` ;
- Le `Vary` de la réponse ne peut contenir que `Accept-Encoding`, plus `Origin` quand le CORS est activé sur le site ; tout autre en-tête dans `Vary` exclut la réponse du cache, de même qu'un `Access-Control-Allow-Origin` du backend autre que `*` ;
- Quand le CORS est activé sur le site, les entrées en cache ne conservent pas les en-têtes CORS écrits par Gately pour l'origine du visiteur ; lors d'un succès, ils sont recalculés à partir de l'`Origin` de la requête courante ;
- `s-maxage` est respecté en priorité, puis `max-age` ;
- Une entrée unique est limitée à 4 Mo et à au plus un quart de la capacité totale ;
- Un succès (hit) renvoie les en-têtes `X-Cache: HIT` et `Age`, et un échec (miss) renvoie `X-Cache: MISS` ;
- La clé de cache inclut Host, l'URI complète de la requête et `Accept-Encoding` ; avec la [répartition par utilisateur](#user-routes), elle inclut aussi la règle utilisateur choisie, ainsi que l'identité transmise au backend lorsque [Transmettre l’identité](#identity-headers) est configuré.

Cache par chemin (`rules`, « Cache par chemin » dans l'onglet « Trafic » de l'éditeur de site, jusqu'à 200 règles) :

| Champ | Description |
| --- | --- |
| `path` | Chemin à faire correspondre. Il commence par `/`, ne contient ni espace, ni `?`, ni `#`, ni segment `.` ou `..`, ni `/` consécutifs, et est unique dans le site. Il ne doit pas contenir `%` (saisissez le chemin décodé, par exemple `/中文/*`), et la correspondance respecte la casse. Sans `*`, il correspond comme préfixe aux limites de segment : `/api` correspond à `/api` et `/api/x`, et laisse `/apix` de côté ; avec `*`, tout le chemin est comparé comme un motif, et `*` correspond à n'importe quels caractères, `/` compris, par exemple `/api/products/*` ou `/static/*.js` |
| `noCache` | Activé, c'est « Pas de cache » : le chemin ne lit ni n'écrit le cache |
| `ttl` | Durée de cache, de 0 à 30 jours (en secondes) ; 0 reprend la durée par défaut du site |
| `override` | Activé, c'est « Cache forcé » : `no-store`, `no-cache` et `max-age` du `Cache-Control` du backend sont ignorés et les réponses 200 sont mises en cache pendant la durée indiquée ; une réponse `private` du backend reste exclue du cache ; la règle ou le site doit avoir une durée supérieure à 0 |

- L'interface propose trois modes : « En cache » suit le `Cache-Control` du backend et utilise la durée quand le backend ne déclare rien ; « Cache forcé » correspond à `override` ; « Pas de cache » correspond à `noCache` ;
- La règle la plus précise l'emporte : les règles comptant le plus de caractères hors `*` sont testées en premier, l'ordre configuré départage les égalités ; les chemins sans règle correspondante utilisent les valeurs par défaut du site. Pour ne mettre en cache que certains chemins, réglez `/` sur pas de cache ;
- Les règles comparent le chemin de requête normalisé : `//api` et `/x/../api` sont traités comme `/api` ;
- Dans tous les modes, les requêtes avec identifiants listées plus haut, les requêtes dont le chemin contient `;` et autres caractères de ce type, et les réponses avec `Set-Cookie`, `Vary: *` ou `Cache-Control: private` ne sont jamais mises en cache ;
- Les réponses en cache forcé sont partagées entre tous les visiteurs : réservez-le au contenu identique pour tous, comme les ressources statiques. Ne l'utilisez pas si le backend dispense d'authentification selon l'IP source (par exemple sans connexion depuis le LAN), sinon le contenu vu par les visiteurs du LAN serait servi depuis le cache aux visiteurs d'Internet.

Consulter et vider le cache : lors de l'édition d'un site enregistré, l'onglet « Trafic » affiche le nombre d'entrées et la taille du cache en service du site (« Cache actuel »), avec « Actualiser » et « Tout vider », et chaque règle peut vider le cache de son chemin. L'API correspondante :

- `GET /api/webservice/cache?listener=&site=` renvoie `enabled`, `entries`, `bytes` et `maxBytes` ; `site` est la clé du site, `default` pour le site par défaut ; renvoie 404 si le site n'existe pas ou si son écouteur ne tourne pas ;
- `POST /api/webservice/cache/purge` avec le corps `{"listener", "site", "path"}` : un `path` vide vide tout le cache du site ; sinon seules les entrées dont le chemin correspond sont supprimées, avec la même syntaxe et la même correspondance que le `path` d'une règle ; renvoie le nombre d'entrées supprimées `removed` et l'état du cache ensuite, et 400 si le cache n'est pas activé pour le site.

### Réécriture et redirection de chemin

Les règles sont évaluées dans l'ordre, et l'évaluation s'arrête à la première correspondance.

| Champ | Description |
| --- | --- |
| `pattern` | Une expression régulière comparée au chemin de la requête, comme `^/old/(.*)$` |
| `to` | Le résultat de remplacement ; utilisez `$1` pour référencer les groupes |
| `redirect` | Désactivé pour une réécriture interne (le chemin réécrit est envoyé au backend, et la cible doit commencer par `/`) ; activé pour une redirection |
| `code` | Code de statut de redirection 301 / 302 / 307 / 308, 302 par défaut |

Les redirections conservent les paramètres de requête d'origine. La cible d'une redirection peut contenir `{host}`, le domaine utilisé par le visiteur. Les règles de redirection s'exécutent avant l'authentification, comme `location = / { return 302 ...; }` de nginx, de sorte qu'un chemin tel que `/` peut renvoyer les visiteurs ailleurs sans leur demander de se connecter.

## Pages d'erreur {#error-pages}

L'onglet « Pages d'erreur » de l'éditeur de site détermine les pages 404 et 5xx que voient les visiteurs. Le style intégré de Gately est utilisé par défaut ; vous pouvez le remplacer par l'un des 10 styles intégrés (Minimal, Terminal, Néon, Ciel étoilé, Journal, Brutaliste, Aurore, Pixel, Plan, Chaîne d'état) ou utiliser votre propre page. Tous les styles s'adaptent aux écrans de téléphone, le texte suit la langue du navigateur du visiteur, et le bouton en forme d'œil en bas à droite de la carte permet de prévisualiser différents codes d'état en taille bureau et téléphone.

- Portée : les pages 404 et 5xx que Gately génère pour un site, par exemple le 502 quand le backend est injoignable, le 404 quand un fichier statique n'existe pas, le 503 quand la cible d'une redirection est momentanément indisponible, et l'erreur quand le service d'authentification de transfert est indisponible. Lorsqu'un site statique a une « Page 404 », elle reste prioritaire pour les fichiers introuvables. Le 403 du contrôle d'accès et le 429 de la limitation de débit ne sont pas concernés.
- Site par défaut : son réglage s'applique aussi au 404 affiché lorsqu'aucun site ne correspond au domaine demandé, même si le site par défaut est désactivé.
- Les clients autres que les navigateurs (`curl`, appels d'API, etc.) reçoivent toujours une erreur en texte brut, comme avant.

### Intercepter les erreurs du backend {#intercept-errors}

Un site de proxy inverse peut activer « Intercepter les erreurs du backend » pour remplacer les codes d'état indiqués renvoyés par le backend par la page choisie ci-dessus, comme `proxy_intercept_errors on` avec `error_page` dans nginx. Séparez les codes par des virgules ; les plages et les notations abrégées sont prises en charge, par exemple `404, 500-599` ou `5xx`, et seules les valeurs de 400 à 599 sont acceptées.

- Seules les requêtes par lesquelles le navigateur ouvre une page (`Accept` contient `text/html`) sont remplacées. Les requêtes d'API, d'images, de scripts, etc. gardent la réponse du backend, si bien que le 404 JSON d'une application monopage n'est jamais remplacé par une page web.
- Le code d'état et les en-têtes comme `Set-Cookie` et `Retry-After` sont conservés ; les en-têtes qui décrivent le corps d'origine (encodage du contenu, `ETag`, etc.) sont retirés. Les requêtes `HEAD` ne renvoient que les en-têtes.
- « Options en lot » permet de modifier le style de la page d'erreur de plusieurs sites à la fois ; le réglage d'interception de chaque site reste inchangé.

### Pages personnalisées {#custom-error-pages}

Les pages personnalisées sont conservées dans une bibliothèque de pages, gérée dans « Paramètres globaux → Pages d'erreur personnalisées » ou via « Gérer les pages personnalisées » dans l'onglet « Pages d'erreur » d'un site ; plusieurs sites peuvent partager une même page. Une page provient de l'une de ces deux sources :

- Téléversement ou collage : choisissez un fichier `.html` / `.htm` (UTF-8, 256 Ko maximum) ou collez directement le code. Le contenu est stocké dans la configuration et reste modifiable.
- Fichier du serveur : saisissez le chemin absolu d'un fichier `.html` / `.htm` (un chemin interne au conteneur avec Docker). Le fichier est vérifié à chaque utilisation pour détecter les modifications. Un lien symbolique doit lui aussi pointer vers un fichier HTML, et les fichiers dont le contenu ne ressemble pas à du HTML sont refusés. Si le fichier est supprimé ou si son contenu devient invalide, les visiteurs voient le style par défaut et la page est marquée comme indisponible dans la bibliothèque.

Une page peut utiliser des espaces réservés, remplacés à la sortie par les informations de l'erreur en cours et échappés en HTML :

| Espace réservé | Contenu |
| --- | --- |
| `{code}` | Code d'état, par exemple 502 |
| `{status}` | Libellé d'état en anglais, par exemple Bad Gateway |
| `{title}`, `{detail}` | Titre et description de l'erreur, dans la langue du visiteur |
| `{host}`, `{path}` | Domaine et chemin demandés |
| `{time}` | Heure de l'erreur (UTC) |

La sécurité et l'utilisabilité sont vérifiées automatiquement avant l'enregistrement, et un aperçu est affiché :

- Une page d'erreur est de même origine que le site. Pour éviter qu'elle serve à voler des cookies ou à falsifier des actions, l'enregistrement retire les scripts, les attributs d'événement comme `onclick`, les liens `javascript:`, les iframes, les objets de plugin, les formulaires, `<base>`, `<meta http-equiv>` (redirections automatiques, etc.) et les constructions de style dangereuses ; le résultat de la vérification énumère ce qui a été retiré.
- La sortie porte `Content-Security-Policy: sandbox; default-src 'none'; ...` : la page s'exécute dans un bac à sable isolé, si bien que des scripts injectés ne peuvent pas s'exécuter, et seuls les styles en ligne et les images ou polices intégrées en `data:` sont chargés, de sorte que l'adresse du visiteur ne fuit pas vers des tiers. Les feuilles de style, images et polices externes ainsi que les adresses relatives du site ne sont pas chargées, et la vérification le signale ; placez les styles dans `<style>` et intégrez les images et polices en `data:`.
- L'enregistrement est refusé lorsque le contenu est vide, n'est pas en UTF-8, dépasse la taille maximale ou n'est pas du HTML. L'absence de `viewport`, une déclaration d'encodage autre que UTF-8 ou l'absence d'espace réservé donnent lieu à une suggestion.

## Statistiques d'accès et supervision

### Statistiques de site {#site-stats}

Pour un écouteur en cours d'exécution, cliquez sur « Statistiques » sur la ligne d'un site pour ouvrir la fenêtre de statistiques, où vous pouvez choisir la dernière heure, les 6 dernières heures ou les 24 dernières heures :

- Statistiques d'accès à la minute : un point par minute, conservées sur les dernières 24 heures, avec une courbe du nombre de requêtes et des courbes d'erreurs 4xx / 5xx ;
- Temps jusqu'au premier octet : P50 / P95 par minute et le P95 maximal de la plage choisie. La latence va de l'arrivée de la requête à l'envoi des en-têtes de réponse, sans le transfert du corps ; WebSocket et les autres changements de protocole ainsi que les requêtes coupées ne sont pas comptés, et les centiles sont estimés à partir du temps moyen de chaque tranche fine. Pour les alertes par seuil, voir [Performances](/fr/docs/modules/perf) ;
- Répartition des codes de statut (2xx / 3xx / 4xx / 5xx) et trafic cumulé des réponses ;
- Top 10 des IP sources et top 10 des pays (les statistiques par pays nécessitent une base GeoIP importée) ;
- Les sites en proxy inverse affichent l'état de santé, le poids, l'indicateur de secours, le nombre de connexions actuelles et le nombre de requêtes transmises de chaque backend, y compris les backends par chemin et par utilisateur (marqués de leur chemin ou de leurs utilisateurs) ;
- Si des requêtes ont été bloquées, les totaux par motif : bannissement, liste d'IP, filtre pays, limitation de débit et WAF (les échecs de connexion ne sont pas comptés).

Les statistiques sont conservées en mémoire et repartent de zéro après un redémarrage ou après la modification des paramètres de l'écouteur lui-même. Modifier un site conserve ses compteurs. Les classements suivent au plus 5000 sources distinctes.

### Connexions en direct {#connections}

Pour un listener en cours d’exécution, chaque ligne de site (y compris le site par défaut) affiche « N actives » après ses statistiques : le nombre de requêtes que le site traite en ce moment, mis à jour au rafraîchissement de la page. Cliquez sur **Connexions** pour ouvrir la fenêtre des connexions ; elle s’actualise toutes les 2 secondes et permet de rechercher par IP :

- **En direct** : adresse et port source, protocole (h1 / h2 / h3, WebSocket marqué WS), requête (méthode, hôte et chemin, sans la chaîne de requête), heure de début, durée écoulée et trafic (↑ montant : données envoyées au visiteur ; avec un corps de requête ou un WebSocket, aussi ↓ descendant : données envoyées par le visiteur). Triées de la plus longue à la plus courte, 500 lignes au maximum. Avec des [proxys de confiance](#real-ip) configurés, la source est l’adresse réelle du visiteur et le proxy traversé est indiqué.
- **Historique** : connexions récemment terminées avec heures de début et de fin, durée, trafic et résultat (terminée / fermée). Seules les connexions ayant duré au moins 1 seconde ou fermées manuellement sont conservées, les 200 plus récentes par site, vidées au redémarrage ; consultez le journal d’accès pour les requêtes courtes.

La liste compte les requêtes en cours : une connexion HTTP/1.1 persistante n’appartient à aucun site entre deux requêtes, et une connexion HTTP/2 ou HTTP/3 peut porter plusieurs requêtes à la fois ; la requête est donc l’unité qui correspond exactement à un site. Un WebSocket mis à niveau reste listé jusqu’à la fermeture de la connexion.

**Fermer** sur une ligne termine cette requête dès confirmation : en HTTP/1.x toute la connexion est fermée ; en HTTP/2 et HTTP/3 seule cette requête est réinitialisée et les autres requêtes de la même connexion continuent ; un WebSocket mis à niveau est fermé avec sa connexion au backend. Cela prend aussi effet immédiatement quand le visiteur ne lit plus et que l’envoi est bloqué. Une requête fermée est journalisée en 444 (ou garde son code si la réponse avait commencé) et ne compte ni comme erreur du backend ni pour la détection de chemins. Le visiteur peut se reconnecter aussitôt ; pour l’en empêcher, utilisez **Fermer et bannir**, qui ajoute l’adresse source (sa plage /64 en IPv6) à la [liste de bannissement](#liste-de-bannissement) et ferme ses requêtes en cours sur tous les listeners et tous les sites. Les adresses de bouclage (les requêtes arrivées par frp ou par une redirection locale sans protocole PROXY apparaissent toutes avec elles) et les adresses comprises dans les proxys de confiance (par /64 en IPv6) ne peuvent pas être bannies, car les bannir bloquerait un grand nombre de visiteurs sans rapport ; fermer sans bannir n’a pas cette restriction. Le bannissement dure de 1 à 720 heures, ou cochez **Permanent**.

Les comptes et jetons en lecture seule peuvent consulter la liste ; fermer et bannir exigent l’accès en écriture et sont consignés dans le journal d’audit.

### Topologie réseau {#topology}

L'onglet **Topologie** (`#/web/topology`), en haut de la page **Web → Services Web** de la barre latérale, ouvre le schéma ; le bouton **Topologie** de l'en-tête de la page Services web l'ouvre aussi. Elle déroule Internet → Gately → écouteurs → sites / actions de l'écouteur → backends / issues, s'actualise toutes les 2 secondes, se met en pause lorsque la page est en arrière-plan, et le canevas suit le mode clair ou sombre du thème actuel :

- **Nœuds** : les écouteurs affichent leur adresse et leur état d'exécution, en rouge s'ils n'ont pas pu démarrer ; les sites indiquent leur mode de correspondance (exact, joker, tout domaine, site par défaut), leurs QPS et leurs requêtes en cours ; les sites en proxy inverse se déploient en tous leurs backends, y compris les backends par chemin et par utilisateur (marqués de leur chemin ou de leurs utilisateurs), les backends indisponibles étant en rouge ; les sites de redirection, de fichiers statiques, de texte fixe et de fermeture de connexion mènent chacun à un nœud d'issue. Un site par défaut qui ferme les connexions, les requêtes HTTP en clair redirigées sur un port HTTPS (301 / 308) et le 404 renvoyé lorsqu'aucun site ne correspond et qu'aucun site par défaut n'est activé sont des comportements attendus et apparaissent en gris. Les écouteurs et sites désactivés sont aussi listés, affichés comme arrêtés.
- **Liens** : l'épaisseur augmente avec les QPS, et les liens qui portent du trafic affichent une animation de flux. Au-delà de 120 liens, seul le chemin mis en évidence est animé, et rien n'est animé lorsque le système demande de réduire les animations.
- **Mise en évidence** : survoler ou cliquer un nœud met en évidence tout son chemin, en remontant jusqu'à Internet et en descendant jusqu'aux backends, affiche les QPS et le trafic sur les liens de ce chemin et estompe le reste ; cliquez sur une zone vide pour réinitialiser.
- **Panneau de détails** : pour le nœud sélectionné, les QPS et le trafic montant et descendant (moyenne des 10 dernières secondes par défaut ; **Période de moyenne** en haut du panneau passe aux 1, 5, 10, 30 ou 60 dernières secondes et est mémorisée par appareil, la relecture utilisant toujours 10 secondes), les requêtes en cours, le total des requêtes, les erreurs de backend, les requêtes bloquées par motif, la répartition des codes de statut, les courbes par seconde des requêtes et du trafic montant et descendant sur les 60 dernières secondes, et les IP actives qui y sont passées. Le ⓘ à côté de chaque métrique explique comment elle est mesurée. Pour un site, le panneau ouvre aussi ses fenêtres de statistiques, de connexions, de journal d'accès et de modification ; un backend ouvre le journal d'accès et l'éditeur de son site, et un écouteur se modifie directement. Montant et descendant sont comptés du point de vue de Gately : le montant correspond aux données que Gately envoie (réponses aux visiteurs), le descendant à celles qu'il reçoit (corps de requête et données envoyées par les visiteurs après passage en WebSocket ou autre protocole) ; pour un nœud backend, montant et descendant sont les corps de requête envoyés au backend et les corps de réponse qu'il renvoie.
- **Consulter le journal d'accès** : après avoir sélectionné un nœud de site ou de backend, **Journal d'accès** ouvre le journal d'accès de ce seul site (correspondance exacte du nom du site). Si vous avez déjà filtré sur une IP en haut de la page, le bouton devient **Journal d'accès de cette IP** et filtre aussi sur cette adresse. L'icône de journal à droite de chaque IP active du panneau affiche le journal d'accès de cette adresse sur le site sélectionné ; si le nœud sélectionné n'est pas de la famille des sites, elle l'affiche sur tous les sites. Les conditions de filtre de la fenêtre de journal restent modifiables, et la condition de site apparaît sous forme d'étiquette « Site : … » amovible. La fenêtre ne montre en outre que les visiteurs de l'écouteur du site : un site du même nom sur un autre écouteur (par exemple des écouteurs IPv4 et IPv6 séparés tous deux nommés HTTPS) ne s'y mélange pas, et cette condition apparaît sous forme d'étiquette « Écouteur : … » amovible. Seuls les sites dont le journal d'accès est activé disposent d'un historique complet ; s'il est désactivé, la fenêtre l'indique en haut. Un site sans nom est filtré sur son premier domaine. Le bouton **Journaux** de chaque ligne de site de la page Service Web ouvre la même fenêtre.
- **IP actives** : les adresses des visiteurs ayant envoyé des requêtes au cours des 60 dernières secondes, plus celles qui ont encore des requêtes en cours. Le canevas n'affiche que des nombres ; les adresses complètes sont listées dans le panneau de détails. Saisissez ou choisissez une adresse en haut (ou cliquez-en une dans le panneau) pour ne mettre en évidence que le chemin qu'elle a suivi, jusqu'au backend exact ; **Effacer le filtre** réinitialise. Chaque site, backend et action d'écouteur garde jusqu'à 1024 adresses récentes et l'API en renvoie au plus 500 ; avec trop de sources, le panneau signale que la liste est incomplète. Avec des [proxys de confiance](#real-ip) configurés, ce sont les adresses réelles des visiteurs.
- **Masquer** : interrupteur activé, les catégories choisies s’affichent avec `*` pour partager des captures ; cela ne touche que cette page et la recherche utilise toujours le texte complet. Les catégories sont les IP des visiteurs (liste des IP actives et filtre ; la dernière partie d’une IPv4, les 64 derniers bits d’une IPv6), les adresses des backends (IP et noms d’hôte des backends et des cibles de redirection), les adresses d’écoute (IP d’écoute, messages d’erreur de l’écouteur et sites utilisant une IP comme domaine) et les domaines (domaines des sites et domaines présents dans leurs noms ; le premier libellé et le suffixe restent visibles, par exemple `nas.***.com`). Les trois premières sont cochées par défaut et le choix est mémorisé.
- **Mode de masquage** : en haut du menu Masquer, choisissez **Astérisques** ou **Alias**. Les astérisques cachent une partie de la valeur et gardent le réseau et les extrémités ; les alias remplacent la valeur entière par un numéro constant sur cette page : les IP des visiteurs deviennent `Visitor-01`, les IP des backends et des cibles de redirection `Backend-01`, les adresses d’écoute `Listen-01`, et les domaines ne gardent que le suffixe, la partie enregistrable et la partie hôte étant numérotées séparément : `nas.home.example.com` devient `host-01.domain-01.com` et les sous-domaines d’un même domaine partagent son numéro `domain`. Une même valeur reçoit toujours le même alias et des valeurs différentes des alias différents, on voit donc toujours quels nœuds sont identiques. Les numéros sont attribués dans l’ordre d’apparition, conservés uniquement dans la page ouverte et réattribués après un rechargement.
- **Filtrer** : **Filtrer**, en haut à droite, limite l’affichage à certains écouteurs ; **Problèmes uniquement** affiche les écouteurs qui n’ont pas démarré (avec tous leurs sites), les sites activés mais arrêtés et les sites dont un backend est en échec, les écouteurs et sites désactivés étant considérés comme attendus ; **Avec blocages** affiche, par motif (banni, liste d’IP, filtre par pays, limitation de débit, WAF), seulement les sites qui ont bloqué des requêtes pour ce motif depuis le démarrage de Gately. Les conditions s’appliquent ensemble et se combinent avec la recherche de l’en-tête ; filtrer par problèmes ou blocages masque les actions au niveau de l’écouteur et les écouteurs sans site restant. Les filtres ne valent que tant que la page reste ouverte.
- **Actifs uniquement** : avec beaucoup de services, cliquez sur **Actifs uniquement** en haut à droite pour n’afficher que les sites et actions d’écouteur ayant reçu des requêtes au cours des 60 dernières secondes, ayant des requêtes en cours ou traversés par des IP actives ; les sites proxy ne gardent que leurs backends actifs (un site dont les backends n’ont reçu aucune requête, par exemple bloquée par le contrôle d’accès, s’affiche comme nœud terminal) et les écouteurs sans activité sont masqués. Dans ce mode, le repli des écouteurs et les nœuds de synthèse « N de plus » ne s’appliquent pas, et le canevas s’ajuste pour afficher ces nœuds en entier (au moins 50 % pour Arbre, Vertical et Sankey), en se mettant à jour quand des services deviennent actifs ou inactifs. Le nombre sur le bouton indique les sites actifs en ce moment, suit le filtre et la recherche, et reste affiché même mode désactivé. Le mode se combine avec le filtre, la recherche, la mise en évidence par IP et toutes les dispositions, et il est mémorisé par appareil ; si rien n’a reçu de requête depuis 60 secondes, le canevas l’indique et **Tout afficher** quitte le mode.
- **Relecture** : cliquez sur **Relecture** en haut à droite pour ouvrir une frise chronologique et revoir la topologie à un instant passé. L’enregistrement est désactivé par défaut ; un administrateur l’active avec **Démarrer l’enregistrement** sur la frise ou dans **Paramètres d’enregistrement**. Une fois activé, toute la topologie (débits, compteurs, santé des backends, adresses IP actives) est enregistrée sous forme d’image toutes les 5 secondes, compressée et conservée uniquement en mémoire dans la **Limite de mémoire** (8 Mio par défaut, de 1 à 256), les images les plus anciennes étant supprimées au-delà ; les images consécutives identiques (par exemple sans trafic) ne sont stockées qu’une fois, si bien qu’avec peu de trafic on remonte loin et avec beaucoup de trafic moins loin. La frise trace le trafic en graphique en aires, marque en rouge en bas les périodes où un écouteur n’a pas démarré ou un backend était défaillant, et grise les périodes sans enregistrement (module désactivé ou aucun écouteur actif). Cliquez ou faites glisser la frise pour vous positionner, survolez-la pour voir le QPS et les adresses IP actives à cet instant ; avancez image par image avec les boutons ou ← →, appuyez sur Espace pour lire ou mettre en pause, choisissez une vitesse de 1× à 60× et cochez **Sauter l’inactivité** pour passer les périodes sans trafic ni visiteurs ; la frise peut couvrir tout l’enregistrement ou les 15 dernières minutes jusqu’à 24 heures, mémorisé par appareil. Pendant la relecture, les sept dispositions, le filtre, Actifs seulement, le masquage et la mise en évidence par IP fonctionnent normalement, et la courbe du panneau de détails couvre les 60 secondes précédant l’instant choisi (un point toutes les 5 secondes) ; **Connexions** reflète l’état actuel et n’est donc pas affiché en relecture. Cliquez sur **Revenir au direct** pour quitter. Les données enregistrées contiennent les adresses IP des visiteurs et sont effacées au redémarrage de Gately ou à la désactivation ; enregistrer une image prend environ 0,4 ms (mesuré avec 40 sites et 200 adresses IP actives) pour environ 1 à 2 Ko après compression.
- **Disposition** : le menu de disposition en haut à droite en propose sept ; le choix est mémorisé, et le changement se fait en fondu avec un réajustement du canevas. **Arbre** dispose cinq colonnes de gauche à droite, le plus détaillé ; **Vertical** se déploie de haut en bas comme un organigramme, s’ouvre centré sur Gately et se parcourt en faisant glisser sur les côtés ; **Radial** place Gately au centre avec les écouteurs, les sites et les backends sur trois anneaux concentriques et les noms le long du rayon ; **Sankey** dessine chaque nœud comme une barre et chaque lien comme une bande, découpe la barre du parent selon la part de QPS de chaque enfant, la hauteur des barres et la largeur des bandes suivant le trafic tandis que les nœuds restent en place ; **Sunburst** place Gately au centre avec les écouteurs, les sites et les backends en trois anneaux de segments ; **Treemap** et **Bulles** imbriquent Gately, les écouteurs, les sites et les backends en blocs ou en cercles, chaque backend (ou issue) ayant la même surface. Sunburst, Treemap et Bulles n’ont pas de liens et sont plus sombres quand le trafic est élevé, pratiques pour un aperçu de nombreux sites. Sankey, Sunburst, Treemap et Bulles n’ont pas de bouton de repli sur le canevas ; repliez ou dépliez un écouteur depuis son panneau de détails.
- **Nœuds en trop repliés** : par défaut chaque écouteur affiche ses 8 premiers sites et chaque site ses 6 premiers backends ; les autres sont regroupés dans un nœud « N sites / backends de plus » qui affiche leur QPS total et les requêtes en cours. Cliquez dessus pour tout déplier, puis sur le nœud **Replier** ajouté à la fin pour les regrouper à nouveau. Les IP actives des nœuds repliés comptent pour ce nœud et la mise en évidence par IP s'arrête sur lui. Les sites et backends ayant reçu des requêtes au cours des 60 dernières secondes ou ayant des requêtes en cours ne sont jamais repliés : ils restent visibles dans leur ordre d’origine même au-delà de la limite, si bien que le nœud de synthèse ne regroupe que les inactifs et que son sous-titre indique « Aucune requête au cours des 60 dernières secondes ».
- **Déplacement, zoom et taille du canevas** : faites glisser le canevas pour le déplacer et utilisez la molette pour monter ou descendre (la page défile une fois le bord atteint) ; maintenez Ctrl/⌘ en faisant défiler, ou pincez sur le pavé tactile ou l’écran tactile, pour zoomer entre 15 % et 250 % autour du pointeur ou du centre du pincement. Les commandes en bas à droite zooment, dézooment, reviennent à 100 % et ajustent au canevas (tout afficher, icône de cible) ; le bouton le plus à droite étend le canevas à toute la fenêtre du navigateur, et Échap ou le même bouton le rétablit. Faites glisser la barre sous le canevas pour changer sa hauteur (fonctionne aussi au toucher) ; la hauteur est mémorisée par appareil, et un double-clic sur la barre ou **Hauteur automatique** revient au dimensionnement automatique.
- Le champ de recherche de l'en-tête filtre les sites dans la topologie (nom, domaine, groupe, adresse de backend) ; les écouteurs se replient un par un ou tous à la fois. Le bouton de repli d'un écouteur pointe vers l'endroit où vont ses enfants au clic : dans l'arbre, vers la gauche quand il est déplié (replier) et vers la droite quand il est replié (déplier), dans la vue verticale vers le haut et vers le bas, et dans la vue radiale il affiche moins et plus. **Modifier** et **Modifier l'écoute** dans le panneau de détails ouvrent sur cette page le même éditeur que la page Service Web ; après l'enregistrement, la topologie se met à jour immédiatement sans quitter la page. Les fenêtres de statistiques, de connexions et de journal d'accès s'ouvrent aussi ici.

Tous les chiffres proviennent des compteurs en mémoire de cette instance : ils repartent de zéro au redémarrage, modifier un site conserve ses compteurs, modifier les paramètres d'un écouteur comme le port remet à zéro les compteurs de cet écouteur, et les autres instances de Gately ne sont pas agrégées. La vue lit `GET /api/webservice/topology`, accessible aux comptes et jetons en lecture seule. La relecture lit `GET /api/webservice/topology/replay` (vue d’ensemble et frise) et `GET /api/webservice/topology/replay/frame` (l’instantané d’un instant), accessibles aussi aux comptes en lecture seule ; modifier les paramètres d’enregistrement passe par `PUT /api/webservice/topology/replay/settings` et nécessite le droit d’écriture.

### Audit des visiteurs {#visitor-audit}

L'onglet « Audit des visiteurs » (`#/web/visitors`), en haut de la page « Web → Services Web » de la barre latérale, regroupe les accès à tous les sites par adresse du visiteur : qui a visité quels sites et chemins, quand, sous quelle identité et combien de fois il a été bloqué. Tous les sites sont comptés, y compris le site par défaut et les requêtes qui ne correspondent à aucun site, que le journal d'accès du site soit activé ou non ; avec des [proxys de confiance](#real-ip), l'adresse réelle du visiteur est enregistrée.

- **Résumé et tendance** : choisissez la période dans l'en-tête (aujourd'hui, 7 jours, 30 jours, toute la durée de conservation). Les cartes affichent les visiteurs (dont les nouveaux), les requêtes, les blocages et leur part, les visiteurs authentifiés sur un site, les visiteurs bannis actuellement et les adresses de type scanner ; cliquez sur une carte pour filtrer, puis à nouveau pour annuler. Dans l'histogramme quotidien, la hauteur est le nombre de requêtes et la partie rouge les blocages ; cliquez ou survolez un jour pour voir ses visiteurs, requêtes et blocages.
- **Liste** : chaque visiteur indique sa [localisation](#ip-geo) (les adresses privées et locales affichent « LAN »), les requêtes et blocages de la période, les sites les plus visités, les identités, la première et la dernière visite et la dernière requête (statut, méthode, chemin, domaine et User-Agent). Recherche par adresse, identité, site, domaine, chemin ou User-Agent ; filtres « Avec blocages », « Authentifiés », « Administrateurs », « Bannis », « Type scanner » et par site ; tri par dernière visite, plus de requêtes, plus de blocages ou première visite. Les sites de même nom sur deux écoutes portent le nom de l'écoute.
- **Identité** : après une authentification réussie sur le site (connexion web, authentification basique, utilisateurs partagés, connexion tierce, authentification déléguée), le nom d'utilisateur est enregistré ; les requêtes portant une session de la console d'administration de cette instance sont enregistrées comme « admin ». Les tentatives avec un mauvais mot de passe et les requêtes bloquées n'enregistrent aucune identité.
- **Type scanner** : adresses uniquement bloquées ou n'ayant visité que des sites non reconnus, jamais authentifiées.
- **Détail** : cliquez sur une ligne pour ouvrir le visiteur : première et dernière visite, total des requêtes, blocages, octets envoyés à ce visiteur, connexions fermées (444), histogramme quotidien sur la durée de conservation, répartition des statuts et motifs de blocage (bannissement, liste d'IP, filtre pays, limitation de débit, WAF), sites visités, chemins les plus demandés (10 au maximum), identités et User-Agent. Vous pouvez bannir ou lever le bannissement (IPv6 par /64), voir le journal d'accès de cette adresse ou supprimer l'enregistrement.

**Ce qui est conservé et où** : seuls des compteurs agrégés par visiteur sont stockés, jamais les requêtes individuelles ; seule la partie chemin est enregistrée, et chaînes de requête, corps de requête, cookies et identifiants restent toujours exclus. Chaque visiteur conserve jusqu'à 12 sites, 10 chemins, 6 identités et 4 User-Agent ; au-delà, l'entrée ayant le moins de requêtes est remplacée. Pour les requêtes individuelles, activez le journal d'accès du site. Les données sont dans `visitors/visitors.jsonl.gz` sous le répertoire de configuration (droits 0600), écrites environ 10 minutes après un changement et immédiatement à l'arrêt, et ne font pas partie des sauvegardes de configuration.

**Paramètres** : « Paramètres » dans l'en-tête désactive l'enregistrement (les données existantes sont conservées), règle la conservation en jours (1-180, 30 par défaut) et le nombre maximal de visiteurs (100-100000, 10000 par défaut), et permet d'effacer toutes les données. Les visiteurs dont la dernière visite dépasse la conservation sont supprimés automatiquement ; réduire la conservation supprime immédiatement les données en trop, après confirmation. Au-delà de la limite, les adresses de type scanner partent en premier, puis celles absentes depuis le plus longtemps. Les comptes et jetons en lecture seule peuvent consulter ; bannir, supprimer et modifier les paramètres demandent l'accès en écriture. API : `GET /api/webservice/visitors`, `GET /api/webservice/visitors/detail`, `POST /api/webservice/visitors/delete` et `GET|PUT /api/webservice/visitors/settings`.

### Métriques Prometheus

Le point de terminaison global `GET /api/metrics` regroupe les métriques de tous les modules ; voir [Métriques de supervision](/fr/docs/reference/monitoring). Le point de terminaison du module décrit ci-dessous ne contient que les métriques des services Web.

Le point de terminaison des métriques est `GET /api/webservice/metrics`, au format texte Prometheus, et il exige des identifiants de connexion ou un [jeton d'API](/en/docs/reference/api-reference).

```bash
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/webservice/metrics
```

| Métrique | Type | Description |
| --- | --- | --- |
| `gately_site_requests_total` | counter | Requêtes cumulées d'un site |
| `gately_site_errors_total` | counter | Erreurs de backend d'un site |
| `gately_site_active_requests` | gauge | Requêtes en cours |
| `gately_site_response_bytes_total` | counter | Octets de réponse cumulés |
| `gately_site_responses_total` | counter | Réponses comptées par classe de statut (étiquette `class` : `2xx` à `5xx`) |
| `gately_site_blocked_total` | counter | Requêtes bloquées par motif (étiquette `reason` : `ban` bannissement, `ip` liste d'IP, `country` filtre pays, `rateLimit` limitation de débit, `waf`) |
| `gately_upstream_up` | gauge | Indique si un backend est sain : 1 sain, 0 indisponible (avec l'étiquette `upstream`) |
| `gately_upstream_requests_total` | counter | Requêtes transmises à un backend (avec l'étiquette `upstream`) |
| `gately_upstream_response_bytes_total` | counter | Octets du corps de réponse renvoyés par un backend, hors données après passage en WebSocket (avec l'étiquette `upstream`) |
| `gately_listener_requests_total` | counter | Requêtes traitées par l'écouteur lui-même sans site, étiquette `action` : `https_redirect` (HTTP en clair redirigé sur un port HTTPS) ou `not_found` (404 lorsqu'aucun site ne correspond) ; ne porte que l'étiquette `listener` |

À l'exception de `gately_listener_requests_total`, les métriques portent les étiquettes `listener` (nom de l'écouteur#clé de l'écouteur) et `site` (nom du site, ou premier domaine s'il n'a pas de nom). Les backends par chemin et par utilisateur portent en plus une étiquette `route` sur `gately_upstream_*` : le préfixe de chemin, ou `@` suivi de la liste des utilisateurs. L'étiquette `upstream` est l'adresse du backend, débarrassée de son nom d'utilisateur, de son mot de passe et de sa chaîne de requête.

## Importer une configuration nginx {#import-nginx}

Le bouton « Importer nginx » en haut de la page convertit des sites nginx existants en écouteurs et sites Gately. Le plus simple est d'exécuter `nginx -T` sur l'hôte nginx et d'en coller la sortie complète : elle contient tous les fichiers chargés par include, et Gately développe les include comme nginx.

- Aperçu d'abord : les sites sont regroupés par port d'écoute, avec pour chacun le type, le backend ou le répertoire, le fichier source et le numéro de ligne, ainsi que les points d'attention (directives utilisant des variables, location en expression régulière, domaines sans certificat, etc.) ; les sites non convertibles sont listés avec la raison ;
- Les sites d'un même port sont ajoutés à l'écouteur existant, sinon un nouvel écouteur est créé ; les domaines déjà présents sont ignorés, l'import peut donc être relancé sans risque ;
- Par défaut, les sites sont importés désactivés, pour être vérifiés un par un en parallèle de nginx avant activation ; cochez « Activer dès l'import » pour qu'ils s'appliquent immédiatement (si nginx occupe encore le même port, le nouvel écouteur ne démarre pas) ;
- Éléments convertis : `proxy_pass` (y compris poids, secours et politique de répartition de charge des upstream), répertoires statiques `root` / `alias` (`autoindex`, `try_files $uri.html`, `error_page 404`), redirections et contenu fixe `return`, redirections `rewrite` de tout le site, `add_header`, `proxy_set_header`, `gzip`, `allow` / `deny`, backends par chemin, contrôle d'accès et redirections au niveau des location, `listen ... proxy_protocol` et `quic` ;
- `proxy_connect_timeout` et `proxy_read_timeout` deviennent les [délais de connexion et d'en-têtes de réponse](#backend-timeouts) du site ; la valeur de location / l'emporte sur le niveau server et les valeurs au-delà de la limite sont importées à la limite. Les valeurs différentes dans d'autres locations ne sont pas importées, l'aperçu le signale ;
- `client_body_timeout` et `send_timeout` deviennent les [délais des visiteurs](#client-timeouts) du site, pour tous les types de site ;
- `auth_request` est converti en authentification déléguée : l'adresse de vérification est reprise du `proxy_pass` de la location de la sous-requête d'authentification (variables `set` prises en charge), et la redirection de connexion de `error_page 401 =302` ; les configurations Authelia courantes se convertissent directement. Si l'authentification n'est active que sur certaines location, le « Périmètre d'authentification » est limité aux chemins concernés ;
- `auth_basic` est converti en authentification Basic avec les utilisateurs partagés ; le fichier d'utilisateurs de nginx n'est pas lu, et personne ne peut passer tant que les utilisateurs n'ont pas été ajoutés ;
- Les variables définies par `set` dans `proxy_pass` et les cibles de redirection sont substituées, un `set` de la location l'emportant sur celui du server ; un `$request_uri` final revient à transmettre le chemin sans modification. Les variables affectées dans un `if` ou dont la valeur dépend de la requête restent non convertibles, et l'aperçu le signale ;
- Les redirections TCP/UDP du bloc `stream` se configurent dans la [Redirection de ports](/fr/docs/modules/portforward) ; les certificats ne sont pas importés : quand un site HTTPS n'a pas de certificat, l'aperçu indique les fichiers de certificat utilisés par nginx, que vous pouvez ajouter par chemin de fichier dans la page [Certificats](/fr/docs/modules/ssl).

### Importer Nginx Proxy Manager {#import-npm}

La configuration générée par Nginx Proxy Manager (NPM) s'importe directement. Sur l'hôte NPM, exécutez la commande ci-dessous (avec le nom du conteneur NPM) et collez la sortie complète dans « Importer nginx » :

```bash
docker exec <conteneur-npm> nginx -T
```

Vous pouvez aussi coller uniquement les fichiers de site du répertoire de données de NPM, comme `nginx/proxy_host/*.conf` et `nginx/redirection_host/*.conf` ; les fragments propres à NPM manquants sont complétés automatiquement.

- Les proxy hosts deviennent des sites de proxy inverse dont le backend provient de `set $forward_scheme`, `set $server` et `set $port` ; les redirection hosts deviennent des sites de redirection, les 404 hosts des sites à contenu fixe renvoyant 404, et les locations personnalisées des backends par chemin.
- Force SSL devient un site sur le port HTTP qui redirige vers HTTPS, HSTS un en-tête de réponse et Cache Assets un cache de 30 minutes pour les ressources statiques (les autres chemins ne sont pas mis en cache) ; Websockets Support et HTTP/2 ne demandent aucun réglage.
- Les règles IP d'Access List deviennent une liste d'autorisation ou de blocage, et les utilisateurs et mots de passe une authentification Basic avec les utilisateurs partagés ; ajoutez de nouveau les utilisateurs dans Gately. « Satisfy Any » laisse entrer sans mot de passe les IP de la liste dans nginx ; Gately ne permet pas d'exempter des IP de l'authentification, seule l'authentification est donc importée et l'aperçu indique ces IP.
- Block Common Exploits n'est pas importé et l'aperçu le signale une fois ; pour une protection similaire, choisissez une [instance WAF](/fr/docs/modules/waf) dans l'onglet Sécurité du site. La page par défaut, le serveur de repli 443 et l'interface d'administration (port 81) de NPM sont ignorés. Les Streams se configurent dans la [Redirection de ports](/fr/docs/modules/portforward).
- Les certificats ne sont pas importés. Les fichiers se trouvent dans le conteneur NPM sous `/etc/letsencrypt/live/npm-N/` (Let's Encrypt) ou `/data/custom_ssl/npm-N/` (certificats personnalisés), c'est-à-dire les répertoires `letsencrypt` et `data` que NPM monte sur l'hôte. Ajoutez-les dans la page [Certificats](/fr/docs/modules/ssl) avec la source « Lire depuis un fichier » (montez d'abord ces répertoires si Gately tourne dans Docker), ou émettez-en de nouveaux.

## Remplacer haproxy et nginx

Le routage par protocole et les Services Web réunis peuvent remplacer un duo haproxy + nginx. Une organisation courante : une règle de [Routage par protocole](/fr/docs/modules/protoroute) sur le port 443 qui envoie le VPN et les autres services TLS directement vers leurs backends et tout le reste vers un écouteur de Services Web acceptant le protocole PROXY, plus un écouteur de Services Web sur le port 80 avec un site de redirection (`https://{host}`).

Conversion des réglages nginx :

| nginx | Gately |
| --- | --- |
| `server` avec `server_name` | un site avec ces domaines |
| `location` avec un `proxy_pass` différent | backends par chemin |
| `auth_request` (Authelia) | authentification déléguée, ou utilisateurs partagés avec TOTP |
| `proxy_ssl_name $host` | utiliser le domaine visité comme SNI |
| `return 301 https://$host$request_uri` | un site de redirection avec `https://{host}` et « Conserver le chemin et la requête » |
| `return 302 /admin` dans `location = /` | une réécriture avec « Redirection » activée, motif `^/$` |
| `try_files $uri $uri.html $uri/index.html` et `error_page 404` | fichiers statiques avec « URL sans extension » et « Page 404 » |
| `try_files $uri $uri/ /index.html` | Fichiers statiques : repli application monopage |
| `error_page 502 503 504 /50x.html` et `proxy_intercept_errors on` | le réglage des [pages d'erreur](#error-pages) du site et l'interception des erreurs du backend |
| `add_header` | en-têtes de réponse |
| `return 444` | un site Fermer la connexion |
| `error_page 497 https://$host:$server_port$request_uri` dans un server HTTPS | « HTTP sur le même port » d'un nouvel écouteur réglé sur « Rediriger vers HTTPS » ; en cas de fusion avec un écouteur existant, seul un avertissement s'affiche et ses réglages restent inchangés |

## Ouvrir le port dans le pare-feu {#auto-firewall}

Quand Gately tourne sur un routeur comme OpenWrt ou sur un hôte Linux avec pare-feu, le pare-feu du système bloque par défaut les connexions venant de l’extérieur, et le port d’une écoute doit être autorisé pour être joignable. Avec « Ouvrir le port dans le pare-feu » activé sur une écoute, Gately autorise dans le pare-feu de cet hôte uniquement le port de cette écoute :

- Seuls les ports réellement en écoute sont autorisés. Si le port est pris par un autre programme et que l’écoute ne démarre pas, rien n’est autorisé et ce programme (la page d’administration du routeur, par exemple) reste fermé à l’extérieur.
- Le réseau de l’écoute fixe la famille d’adresses : « IPv6 uniquement » autorise IPv6, « IPv4 uniquement » autorise IPv4, la double pile autorise les deux. Avec une adresse d’écoute renseignée, seules les connexions vers cette adresse sont autorisées. Les écoutes sur 127.0.0.1 ou ::1 n’ont besoin de rien.
- Avec HTTP/3 activé, le port UDP de même numéro est aussi autorisé.
- La règle est retirée quand l’écoute est désactivée, supprimée, ne démarre pas ou que l’interrupteur est coupé, ainsi qu’à l’arrêt de Gately.
- nftables (OpenWrt fw4, firewalld, etc.) : la règle est insérée en tête des chaînes de filtrage input. iptables / ip6tables (OpenWrt fw3, ufw, etc.) : en tête de la chaîne INPUT. Les règles portent le commentaire `gately-open:` et sont rétablies dans les 30 secondes après un rechargement du pare-feu.
- Les noyaux sans nf_tables (comme Synology DSM) utilisent iptables (legacy) : les règles sont placées dans une chaîne filter propre à Gately (commençant par `GTLY_OPEN_`), vers laquelle saute la première règle d'INPUT ; si le pare-feu du système place ses règles devant, le saut est remis en tête dans les 30 secondes. L'image Docker inclut iptables (legacy).
- Linux uniquement. Sous Docker, il faut le réseau host et `cap_add: NET_ADMIN`. La carte de l’écoute affiche le résultat ; en cas d’échec, l’étiquette « Pare-feu » passe en orange.

Les règles de [Redirection de ports](/fr/docs/modules/portforward#auto-firewall) et de [Routage par protocole](/fr/docs/modules/protoroute#auto-firewall) ont le même interrupteur, et les règles [STUN](/fr/docs/modules/stun#auto-firewall) autorisent leur port de canal.

### Autoriser les ports à la main {#manual-firewall}

Pour autoriser des ports à la main, ajoutez une règle pour chaque port à exposer et laissez l’entrée de la zone wan rejetée. Passer toute l’entrée de la zone wan en acceptation expose aussi à Internet la page d’administration du routeur (80 / 443), SSH et d’autres services. Sur OpenWrt, ajoutez-la dans Réseau → Pare-feu → Règles de trafic, ou dans `/etc/config/firewall` :

```
config rule
	option name 'Allow-Gately-HTTPS'
	option src 'wan'
	option family 'ipv6'
	option proto 'tcp'
	option dest_port '50663'
	option target 'ACCEPT'
```

- Si Gately tourne avec le réseau bridge de Docker, le conteneur ne voit pas le pare-feu du routeur ; autorisez le port mappé sur l’hôte ou le routeur.
- Si Gately tourne sur un autre appareil du LAN (par exemple un conteneur avec sa propre adresse IPv6 via macvlan), le trafic est transféré par le routeur : ajoutez sur le routeur une règle de transfert avec lan comme zone de destination, l’adresse de l’appareil et les ports utilisés. Le préfixe IPv6 attribué par le FAI change ; faites correspondre l’adresse par son suffixe, par exemple `option dest_ip '::1234/::ffff:ffff:ffff:ffff'`.

## Conseil de déploiement

Les Services Web doivent écouter sur des ports de l'hôte tels que 80 / 443. Pour un déploiement Docker, `--network host` est recommandé.
