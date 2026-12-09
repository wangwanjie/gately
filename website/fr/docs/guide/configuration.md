# Configuration et options d'exécution

## Options de ligne de commande

| Option | Description |
| --- | --- |
| `-c` | Dossier de configuration ; peut aussi être défini avec la variable d'environnement `GATELY_CONFIG_DIR` |
| `-listen` | Remplace l'adresse d'écoute de l'interface d'administration, p. ex. `:16680` |
| `-safe-path` | Remplace l'entrée de sécurité de l'interface d'administration, p. ex. `-safe-path /x7k2`. Elle prime sur la valeur du fichier de configuration ; l'enregistrement d'autres réglages conserve la valeur du fichier, et une entrée modifiée dans l'interface prend effet une fois l'option retirée. Une valeur invalide est ignorée avec un avertissement dans le journal système. Le plugin LuCI d'OpenWrt l'utilise pour définir l'entrée de sécurité |
| `-apply` | Dossier de configuration déclarative ; peut aussi être défini avec la variable d'environnement `GATELY_APPLY_DIR`, voir ci-dessous |
| `-gateway-socket` | Sert aussi l'interface d'administration sur ce socket Unix, par exemple pour la passerelle unifiée de fnOS |
| `-gateway-prefix` | Préfixe de chemin utilisé lors d'un accès via la passerelle, par exemple `/app/gately` |
| `-api-docs` | Exporte la documentation de l'API (`openapi.json` et `API.md`) dans le dossier indiqué, puis quitte |
| `-version` | Affiche les informations de version |

| Variable d'environnement | Description |
| --- | --- |
| `GATELY_INITIAL_PASSWORD` | Mot de passe administrateur initial au premier démarrage (8 caractères minimum) ; à défaut, le mot de passe par défaut `gately.cn` est utilisé. Sans effet si le compte existe déjà. S'il compte moins de 10 caractères ou n'est pas assez robuste, son changement est exigé à la première connexion |
| `GATELY_LANG` | Code de langue lu en premier lorsque la langue du serveur est « Suivre le système » ; `LC_ALL`, `LC_MESSAGES` et `LANG` viennent ensuite, dans cet ordre |
| `GATELY_LOG_LEVEL` | Niveau minimal des journaux d'exécution enregistrés : `debug`, `info`, `warn` ou `error`. S'applique lorsque « Niveau de journalisation » sous « Paramètres des journaux » de la page Journaux vaut « Par défaut » ; `info` si elle n'est pas définie |

## Dossier de configuration

Toute la configuration réside dans le dossier de configuration, avec un fichier texte `<nom>.json` par module, écrit de façon atomique avec les droits 0600. Vous pouvez donc :

- l'inspecter avec n'importe quel éditeur de texte ;
- placer le dossier dans git, auditer chaque changement avec des diff et revenir en arrière à tout moment ;
- le sauvegarder en copiant simplement le dossier.

::: warning Attention
`ssl.json` contient les clés privées des certificats. Avant de le valider dans un gestionnaire de versions, assurez-vous que le dépôt est privé, ou ajoutez le fichier à votre liste d'exclusion.
:::

**Paramètres → Général → Utilisation du stockage** affiche la capacité de la partition contenant le répertoire de configuration, la taille totale du répertoire de configuration et l'utilisation par usage : journaux d'exécution, audit des visiteurs, journal d'audit des opérations, historique de configuration, sauvegardes de configuration, données de protection, file de renvoi des notifications (`notify/`), données de réseau overlay, listes d'IP, certificats, base GeoIP, programmes gérés (`bin/`), données File Browser (`filebrowser/`), données et cache des montages rclone (`rclone/`), fichiers de configuration (y compris les projets Docker Compose dans `compose/`) et autres, pour savoir ce qui remplit le disque. Seules les tailles sont comptées et les liens symboliques ne sont pas suivis ; un **Répertoire des journaux** situé hors du répertoire de configuration est listé à part et n'est pas compté dans sa taille. Le comptage a lieu à l'ouverture de l'onglet ; cliquez sur **Actualiser** pour recompter.

## Configuration déclarative {#apply}

Avec `-apply <dossier>`, chaque démarrage copie les fichiers `<nom>.json` de ce dossier par-dessus le dossier de configuration ; les fichiers au contenu identique ne sont pas réécrits. C'est pratique pour distribuer la configuration depuis un dépôt git, un ConfigMap Kubernetes ou un script de déploiement.

- Chaque fichier est vérifié comme JSON valide avant l'écriture ; si un seul fichier est invalide, Gately refuse de démarrer ;
- `account.json` et `tokens.json` ne peuvent pas être écrasés : le compte et les jetons se gèrent uniquement dans l'interface d'administration ;
- L'ancien contenu écrasé est conservé dans l'[historique de configuration](/fr/docs/guide/audit) et peut être restauré à tout moment.

## Dossier des programmes externes

Tailscale, frp, cloudflared, File Browser et rclone supervisent les programmes externes officiels. Gately cherche chaque exécutable dans cet ordre :

1. Le chemin défini dans les paramètres du module ;
2. Le sous-dossier `bin/` du dossier de configuration ;
3. `PATH`.

Chaque page de module permet l'installation, la mise à jour et le retour arrière en ligne : les programmes sont installés dans `bin/` et les anciennes versions conservées dans `bin/.versions/`. Voir [Installation, mise à jour et retour arrière en ligne](/fr/docs/modules/tunnels#install). Vous pouvez aussi placer les binaires vous-même dans le dossier de configuration, avec Docker par exemple `./gately-data/bin/frpc` ; Tailscale nécessite à la fois `tailscale` et `tailscaled`.

## Journaux d'exécution

Les journaux d'exécution du système et de chaque module sont écrits par défaut dans `logs/` du répertoire de configuration ; ils restent donc consultables dans l'onglet « Journaux système » de la page « Supervision et diagnostic → Journaux système » et dans chaque module après un redémarrage ou une mise à jour :

- Un fichier JSON Lines par source : `logs/<ID du module>.log`, et `logs/gately.log` pour le système. Au démarrage, les entrées les plus récentes, dans la limite de « Lignes de journal conservées », sont restaurées depuis le fichier ;
- Les nouvelles entrées sont écrites par lots, au plus 1 seconde plus tard. Un fichier qui dépasse la limite (2 Mo par défaut) est renouvelé en `.1` et seul ce fichier précédent est conservé : chaque source occupe au plus le double de la limite ;
- Les journaux d'accès du Service Web, volumineux et souvent consultés après coup, sont archivés par jour : quand le fichier courant change de jour (ou dépasse le quart de la taille totale, 16 Mo au plus), il est renommé en `logs/webservice.<heure de début>.log` puis compressé en arrière-plan en `.log.gz` ; les archives les plus anciennes sont supprimées selon « Conservation des journaux d'accès (jours) » (7 par défaut) et « Taille totale des journaux d'accès (Mo) » (fichier courant et toutes les archives compressées, 32 Mo par défaut et au plus 5 % de la partition qui contient les journaux) ;
- Chaque module enregistre les sources de journal apparues dans `logs/<ID du module>.sources`, conservé après un redémarrage ;
- Les réglages liés aux journaux sont réunis sous « Paramètres des journaux », en haut à droite de l'onglet « Journaux système » : vous pouvez désactiver « Conserver les journaux sur disque », modifier « Limite du fichier journal », « Conservation des journaux d'accès (jours) » et « Taille totale des journaux d'accès (Mo) », ou déplacer « Répertoire des journaux » vers un autre chemin absolu (par exemple un répertoire sur un disque externe ; créé s'il n'existe pas, accessible uniquement à l'utilisateur sous lequel tourne Gately), avec effet immédiat. Après un changement de répertoire, les nouveaux journaux vont dans le nouveau répertoire et les fichiers de l'ancien restent en place. Désactivés, les journaux restent uniquement en mémoire et sont effacés au redémarrage ;
- « Niveau de journalisation » détermine quels journaux d'exécution sont enregistrés. La valeur par défaut est « Info et supérieur » : les journaux de débogage ne sont pas enregistrés et n'atteignent ni les pages de journaux, ni les fichiers journaux, ni la sortie d'erreur standard. La ligne par connexion de la redirection de ports et du routage par protocole, les déconnexions de clients et les échecs de handshake TLS pour des domaines étrangers sont de niveau débogage ; pour les voir, passez « Niveau de journalisation » sous « Paramètres des journaux » à « Débogage et supérieur (tout) ». Le changement s'applique dès l'enregistrement et ajoute une charge sensible lorsque les connexions sont nombreuses. Les journaux d'accès des services Web sont de niveau info et ne sont plus enregistrés avec « Avertissement et supérieur » ou « Erreurs uniquement ». La variable d'environnement `GATELY_LOG_LEVEL` fixe aussi le niveau ; un niveau précis choisi dans les paramètres est prioritaire ;
- Les journaux d'exécution sont également envoyés sur la sortie d'erreur standard (ce qu'affichent `docker logs` et `journalctl`), dans la langue du serveur. Cette sortie est écrite par lots en arrière-plan et terminée avant que le processus ne s'arrête normalement ou ne redémarre ; lorsque la sortie d'erreur standard est bloquée ou trop lente et que plus de 1 Mo est en attente, les nouvelles lignes sont abandonnées et une ligne indique leur nombre, sans effet sur les pages de journaux ni sur les fichiers journaux. Le pilote de journalisation par défaut de Docker ne limite pas la taille des journaux du conteneur ; l'exemple de déploiement [docker-compose.yml](https://github.com/wangwanjie/gately/blob/main/deploy/docker-compose.yml) fixe une limite avec `max-size` et `max-file` sous `logging.options` ;
- Effacer les journaux d'un module dans l'interface supprime aussi ses fichiers, le fichier renouvelé, les archives compressées et la liste des sources ;
- Les sauvegardes de configuration n'incluent ni `logs/` ni le journal d'audit `audit.log`.

### Consulter et filtrer {#log-filter}

L'onglet « Journaux système » de la page « Journaux » et la carte de journaux en bas de chaque page de module utilisent le même visionneur. Les conditions suivantes se combinent ; les modifications s'appliquent immédiatement et seules les nouvelles entrées correspondantes sont ajoutées :

- Niveau et source (la liste déroulante propose toutes les sources de la configuration du module et celles apparues dans les journaux, par exemple tous les écouteurs du Service Web, y compris ceux encore sans accès ou dont les journaux sont seulement sur disque ; la saisie directe reste possible) ;
- Mots-clés : les termes séparés par des espaces doivent tous correspondre, les guillemets doubles regroupent une expression, un `-` initial exclut un terme, par exemple `GET "timeout" -debug` ; les correspondances sont surlignées. Si l'interface est dans une autre langue, recherchez avec le texte traduit affiché à l'écran ;
- Exclure : les entrées contenant l'un des termes sont masquées, en plus des mots-clés ; même syntaxe (termes séparés par des espaces, guillemets doubles pour une expression), par exemple `debug "health check"`. Pour exclure un terme qui commence lui-même par `-`, mettez-le entre guillemets doubles, comme `"-v"` ;
- IP dans Plus de filtres : adresse complète, plage (comme `10.0.0.0/8`) ou partie d'adresse, séparées par des virgules ; lorsqu'une entrée n'a pas de champ IP propre, les adresses sont reconnues dans le texte, ce qui couvre aussi les échecs de connexion et les journaux de protection contre les intrusions ; le préfixe `!` ou `-` exclut, par exemple `!1.2.3.4, !10.0.0.0/8` masque ces sources, et il peut être combiné avec des éléments inclus (`10.0.0.0/8, !10.0.0.5`) ;
- Période dans Plus de filtres : des 15 dernières minutes aux 7 derniers jours, ou un début et une fin personnalisés ;
- La barre d'outils du Service Web propose aussi deux interrupteurs d'affichage qui n'agissent que sur ce qui est montré (les journaux sont conservés et le choix est mémorisé dans le navigateur) : Masquer les sources bannies masque les requêtes refusées parce que la source est bannie (derrière un CDN, les bannissements du noyau ne s'appliquent pas aux connexions du CDN, les visiteurs bannis sont donc refusés au niveau web et laissent des entrées 403 / 444), ainsi que toutes les requêtes des sources encore bannies, y compris celles qui ont déclenché le bannissement (elles réapparaissent quand le bannissement est levé ou expire) ; Masquer les requêtes de la console masque les requêtes portant une session de la console d'administration de cette instance, comme l'interrogation de la page des journaux lorsque vous ouvrez la console via un site du Service Web, et est activé par défaut. Ces entrées portent l'étiquette « Bloqué par=Banni » ou « Utilisateur de la console=… », et les paramètres de l'API sont `hideBanned=1` et `hideAdmin=1` (seules les sessions administrateur comptent, pas les comptes en lecture seule ; les requêtes bloquées ne portent jamais l'étiquette d'utilisateur de la console) ;
- Les journaux du Service Web se filtrent aussi par nom de site ou domaine et par code d'état (`404`, `4xx`, `500-599`, séparés par des virgules) ; ceux du Pare-feu WAF par domaine, et les détections enregistrent le domaine et l'ID de la règle.

Cliquez sur une source dans le journal, ou sur une étiquette comme « Site=… » ou « Domaine=… » en fin de ligne, pour filtrer sur cette valeur ; dans les journaux du Service Web, « Site=… » filtre sur le nom du site avec une correspondance exacte et la barre d'outils affiche une étiquette « Site : … » amovible (paramètre d'API `site`), de sorte que les entrées de sites aux noms proches ne se mélangent pas. L'API accepte aussi un paramètre `listener` (clé de l'écouteur, correspondance exacte) ; quand deux écouteurs portent le même nom, leurs noms de source dans les journaux reçoivent l'adresse d'écoute, par exemple `HTTPS (0.0.0.0:443)` et `HTTPS ([::]:443)`, et les noms uniques restent inchangés. Quand les entrées en mémoire ne suffisent pas, Charger les journaux plus anciens poursuit dans l'historique conservé dans les fichiers journaux (y compris les archives compressées du Service Web ; avec un filtre de période, les archives hors période sont ignorées) : avec la persistance des journaux activée, le filtrage n'est donc pas limité par le nombre de lignes conservées. `GET /api/logs` et `GET /api/<module>/logs` acceptent les mêmes paramètres de filtre ; voir la [référence de l'API](/fr/docs/reference/api-reference).

La hauteur de la zone des journaux est réglable : faites glisser la barre située en dessous (sur écran tactile, maintenez puis faites glisser), double-cliquez sur la barre pour rétablir la hauteur par défaut, ou utilisez les flèches quand la barre a le focus. Les cartes de journaux des pages et la boîte de dialogue des journaux du site mémorisent leur hauteur séparément, dans le navigateur actuel. Le bouton plein écran à droite de la barre d’outils fait occuper toute la fenêtre aux journaux ; cliquez à nouveau ou appuyez sur Échap pour quitter. Lorsque vous remontez dans l’historique, les nouveaux journaux continuent d’être ajoutés sans ramener la vue en bas ; « Aller au plus récent » apparaît en bas à droite de la zone avec le nombre de journaux arrivés entre-temps. Revenir en bas ou cliquer sur le bouton relance le défilement automatique.

### Exporter {#log-export}

« Exporter » dans la barre d'outils des journaux exporte toutes les entrées correspondant aux filtres actuels, y compris l'historique conservé dans les fichiers journaux et les archives compressées, de la plus ancienne à la plus récente, et le navigateur les télécharge directement :

- CSV (tableur) : UTF-8 avec BOM, s'ouvre directement dans Excel ; les colonnes sont l'heure, le niveau, la source, le message et des champs comme l'IP, le domaine, le site et le code d'état ; les cellules commençant par `=`, `+`, `-` ou `@` sont précédées d'une apostrophe afin que le tableur n'exécute jamais comme formule les chemins envoyés par les visiteurs ;
- JSON Lines : une entrée par ligne, avec les mêmes champs que l'API des journaux ;
- Les messages sont exportés dans la langue de l'interface ; les comptes en lecture seule et les jetons d'API disposant seulement de la permission de lecture peuvent aussi exporter, et les mots de passe et jetons présents dans les adresses sont masqués comme à l'affichage ;
- L'API est `GET /api/logs/export` et `GET /api/<module>/logs/export`, avec `format` à `csv` ou `jsonl` et les autres paramètres de filtre identiques à ceux de la consultation des journaux ; l'API de la liste des sources est `GET /api/logs/sources` et `GET /api/<module>/logs/sources`.

## Statistiques de trafic des interfaces {#net-traffic}

La carte Réseau de l'aperçu a un bouton Statistiques de trafic qui affiche le trafic des interfaces par jour ou par heure :

- Chaque minute, Gately lit les octets reçus et envoyés cumulés des interfaces affichées dans l'aperçu, les additionne par heure et les ajoute à `nettraffic.jsonl` dans le répertoire de configuration (écriture toutes les 10 minutes et à la sortie). Les interfaces virtuelles comme docker et veth sont masquées comme dans l'aperçu, et tout le trafic est compté, y compris celui qui ne passe pas par le proxy de Gately ;
- Par défaut, les 30 derniers jours sont affichés, une barre par jour (7 à 365 jours au choix). Cliquez sur un jour, ou choisissez un jour dans le sélecteur de date, pour voir son trafic heure par heure ; avec plusieurs interfaces, vous pouvez n'en regarder qu'une ;
- Les jours et les heures suivent le fuseau horaire actuel du serveur. Après un redémarrage du système, les compteurs repartent de 0 et la nouvelle valeur est comptée telle quelle ; le trafic pendant que Gately ne tourne pas n'est pas rattrapé ; si le système ne peut pas lire les compteurs (par exemple macOS), la fenêtre l'indique ;
- Les enregistrements sont conservés 90 jours par défaut et occupent très peu de place (environ 100 octets par heure et par interface). Les administrateurs peuvent régler l'interrupteur des statistiques de trafic et la durée de conservation (jusqu'à 365 jours) en bas de la fenêtre des statistiques ; désactivé, plus rien n'est enregistré et les enregistrements existants sont conservés, et la fenêtre propose Vider les enregistrements ;
- L'API est `GET /api/system/nettraffic` (paramètres `days`, `date` et `nic`) ; pour vider, utilisez `DELETE /api/system/nettraffic`. Voir la [référence de l'API](/fr/docs/reference/api-reference).

## Confirmation après enregistrement et retour automatique {#confirm}

Lorsque vous administrez Gately à distance via un domaine, modifier la redirection de ports, le routage par protocole, le service web ou les paramètres globaux peut couper le chemin même qu’emprunte l’interface d’administration. Après l’enregistrement de ces réglages, l’interface vérifie donc, via une connexion nouvellement ouverte, qu’elle atteint toujours Gately :

- si l’accès fonctionne, la confirmation se fait discrètement en arrière-plan ;
- sinon, une boîte de dialogue avec compte à rebours s’affiche et confirme d’elle-même dès que l’accès revient ; « Revenir maintenant » est proposé tant que Gately reste joignable, sinon cette requête ne passe pas non plus : attendez la fin du compte à rebours ou lancez `gately rollback -pending` sur le serveur ;
- si rien n’est confirmé à l’échéance, Gately redémarre et restaure la configuration précédente au démarrage. La version modifiée est conservée dans l’[historique de configuration](/fr/docs/guide/audit). La page se recharge une fois Gately revenu et indique quelles modifications ont été annulées.

La confirmation passe par un WebSocket : le navigateur ouvre toujours une nouvelle connexion pour lui, qui traverse donc la redirection et les écoutes modifiées. Les connexions persistantes ouvertes avant la modification atteignent encore l’ancienne cible après une mise à jour à chaud et ne prouvent rien sur la nouvelle configuration.

Quand le WebSocket de confirmation ne s’ouvre pas, la page envoie une requête ordinaire pour vérifier que Gately est joignable. S’il l’est, seule la nouvelle connexion WebSocket a échoué, et la fenêtre indique qu’un proxy ou un CDN placé devant, les réglages de proxy du navigateur ou des extensions bloquent peut-être les WebSockets (sauf si la modification touche aux certificats, aux versions de TLS ou aux ports, qui peuvent à eux seuls faire échouer les nouvelles connexions). « Conserver » affiche alors un message correspondant.

Les réglages qui ne s’appliquent qu’après redémarrage (adresses d’écoute de l’interface, activation des modules) sont enregistrés lorsque vous redémarrez depuis l’interface d’administration, et le délai démarre après le redémarrage. Si Gately démarre 3 fois de suite sans confirmation (par exemple parce que la nouvelle configuration l’empêche de fonctionner), la modification est aussi annulée. Si vous ouvrez l’interface à une nouvelle adresse alors qu’une modification est en attente, une boîte de dialogue propose « Conserver » ou « Revenir maintenant ».

Le délai se règle dans « Paramètres → Accès d'administration → Écouteur de la console → Confirmer après enregistrement » (30 à 600 secondes, 90 par défaut), et la fonction peut être désactivée. Elle ne s’applique qu’aux enregistrements faits depuis l’interface d’administration ; les modifications faites avec des jetons d’API et des scripts ne sont pas concernées. L’API est `GET /api/system/confirm`.

### Avertissement avant l’enregistrement : chemin d’accès actuel {#access-path}

Gately sait par quelles de ses propres redirections passe votre connexion à l’interface d’administration : la redirection de ports et le routage par protocole enregistrent un saut lorsqu’ils se connectent à une cible sur cette machine, et le service web ajoute des informations de chemin signées lorsqu’il relaie vers l’interface (impossibles à falsifier de l’extérieur). La carte « Chemin d’accès actuel », en haut de « Paramètres → Accès d'administration », affiche ce chemin, par exemple `Visiteur → Routage par protocole « vps-443 » → Service web « main » › site « admin.example.com » → Interface d’administration`. Les programmes de cette machine comme frp ou Cloudflare Tunnel apparaissent comme « Cette machine ».

Avant l’enregistrement, l’interface demande au serveur si la modification touche ce chemin. Si c’est le cas, une boîte de dialogue en donne les raisons et met en évidence le saut concerné ; vous pouvez annuler ou « Enregistrer quand même » :

- modification des réglages de redirection d’une règle, d’un écouteur ou d’un site du chemin (changer seulement le nom, le groupe ou la remarque ne compte pas), désactivation ou suppression, ou déplacement du site vers un autre écouteur ;
- désactivation d’un module du chemin (son interrupteur général ou le réglage « Modules ») ;
- modification de l’adresse d’écoute de l’interface que vous utilisez ;
- activation de « Réseau local uniquement » depuis l’extérieur, ou de « Forcer HTTPS » en HTTP.

En plus de l’avertissement, la confirmation et le retour automatique ci-dessus restent actifs, si bien que les chemins que Gately ne voit pas (par exemple un autre proxy inverse devant) sont aussi protégés. L’API est `GET /api/system/access-path` et `POST /api/system/access-path/check`.

### Série de modifications : plusieurs changements qui ne marchent qu’ensemble {#changeset}

Certaines modifications ne fonctionnent qu’ensemble, par exemple passer à 18081 le port vers lequel le routage par protocole envoie au service web, puis déplacer l’écouteur du service web sur 18081. Si vous n’enregistrez que la première, votre accès actuel est coupé et vous ne pouvez plus faire la seconde. Utilisez alors une série de modifications :

1. Dans l’avertissement avant enregistrement, choisissez « Mettre en attente, appliquer ensemble », ou cliquez sur « Démarrer une série de modifications » dans la carte « Chemin d’accès actuel » de « Paramètres → Accès d'administration » ;
2. Ensuite, les enregistrements de la redirection de ports, du routage par protocole et du service web ne font que mettre à jour la configuration : les pages affichent les nouvelles valeurs, mais les règles et écouteurs en service restent inchangés et votre chemin d’accès actuel reste utilisable. Un bandeau en haut de la page liste les règles et écouteurs en attente, et aucun avertissement n’apparaît avant l’enregistrement pendant ce temps ;
3. Une fois terminé, cliquez sur « Tout appliquer » dans le bandeau : les modifications en attente s’appliquent d’un coup dans l’ordre d’enregistrement, puis sont confirmées via une nouvelle connexion comme un enregistrement isolé ; sans confirmation, toute la série revient à la configuration d’avant son démarrage ;
4. Pour y renoncer, cliquez sur « Abandonner » : Gately restaure la configuration d’avant la série et redémarre.

Avant « Tout appliquer », Gately vérifie que les adresses d’écoute des règles et écouteurs en attente sont utilisables sur cette machine et, sinon, les liste avec la raison donnée par le système pour que vous décidiez ; l’avertissement avant enregistrement signale lui aussi une nouvelle adresse d’écoute inutilisable. Si la modification ne peut pas être confirmée ou a été annulée, la boîte de dialogue et l’avis de retour en arrière listent les erreurs signalées par les modules entre-temps, par exemple un écouteur qui ne démarre pas. Notez que macOS ne configure que 127.0.0.1 par défaut ; pour utiliser 127.0.0.2 ou une autre adresse de bouclage, lancez d’abord `sudo ifconfig lo0 alias 127.0.0.2`. Sous Linux, toute la plage 127.0.0.0/8 fonctionne telle quelle.

Les paramètres globaux ne font pas partie des séries et s’appliquent toujours immédiatement. Si Gately redémarre pendant une série, il démarre avec la nouvelle configuration et attend la confirmation comme pour un enregistrement isolé. L’API est `POST /api/system/changeset/begin`, `/apply` et `/discard`.

### Retour en arrière en ligne de commande {#rollback-cli}

Si l’interface d’administration est déjà inaccessible, lancez `gately rollback` sur le serveur (Docker : `docker exec -it gately gately rollback`). La commande liste la modification en attente et les enregistrements récents et vous laisse en choisir un par son numéro pour l’annuler, ou utiliser des options :

| Commande | Effet |
| --- | --- |
| `gately rollback -list` | Liste seulement, sans rien modifier |
| `gately rollback -last` | Annule le dernier enregistrement : ramène cette configuration à son contenu d’avant |
| `gately rollback -pending` | Annule tout de suite la modification de configuration en attente |
| `gately rollback -config portforward -version <version>` | Restaure une configuration à une version d’historique (voir `-list`) |

Vous confirmez en tapant `yes` ; ajoutez `-y` dans les scripts. Si Gately tourne, il s’en charge et redémarre ; sinon les fichiers de configuration sont réécrits directement et pris en compte au prochain démarrage. Le contenu précédent est aussi conservé dans l’[historique de configuration](/fr/docs/guide/audit), si bien que le retour en arrière peut lui-même être annulé. Utilisez `-c` si le répertoire de configuration n’est pas à l’emplacement par défaut.

## Sauvegarde et restauration

« Paramètres » propose la sauvegarde et la restauration de la configuration, et sert aussi de point d'entrée pour importer des configurations Lucky.

Lors d'une restauration, vous pouvez cocher « Conserver le compte administrateur actuel » (paramètre d'API `keepAccount=1`) : les fichiers `account.json` et `tokens.json` ainsi que la connexion tierce des réglages système de la sauvegarde sont ignorés ; le compte, le mot de passe, la validation en deux étapes, les utilisateurs en lecture seule, les jetons d'API et la connexion tierce à l'interface d'administration actuels restent inchangés, les autres réglages provenant de la sauvegarde, et une sauvegarde sans `account.json` peut aussi être restaurée, ce qui convient pour reprendre la configuration d'une autre instance. La restauration est refusée tant que le mot de passe par défaut est utilisé ; changez d'abord le mot de passe.
