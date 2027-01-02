# API d'administration de Gately

L'API d'administration de Gately permet la gestion en masse par scripts et automatisation.

Authentification : créez un jeton dans la page « Jetons API » de l'interface d'administration et ajoutez l'en-tête de requête `Authorization: Bearer gtl_xxxx`.

Permissions : chaque jeton ne possède que les permissions cochées à sa création, au format `<module>:read` ou `<module>:write` ; l'écriture inclut la lecture. Les interfaces de compte, d'authentification à deux facteurs, de gestion des jetons, de sauvegarde, de restauration, de redémarrage et de paramètres système exigent une session connectée.

Le corps de la requête utilise `Content-Type: application/json` ; les erreurs sont renvoyées au format `{"error": "description"}`.

Les modules désactivés dans « Paramètres → Modules » n’exposent aucune API : leurs points de terminaison renvoient 403 et n’apparaissent plus dans la documentation de l’API de l’instance en cours d’exécution. Les modules non compilés dans une version personnalisée (build.gately.cn) renvoient 404 sur leurs points de terminaison, en indiquant que le module n’est pas inclus dans cette version, et n’apparaissent pas non plus dans la documentation de l’API de l’instance en cours d’exécution.

Site officiel : https://gately.cn

Une description lisible par machine se trouve dans `openapi.json` (OpenAPI 3.0) du même répertoire.

## Démarrage rapide

```bash
# Consulter l'état du système (nécessite status:read)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/status

# Lister toutes les tâches DDNS (nécessite ddns:read)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks

# Synchroniser immédiatement une tâche DDNS (nécessite ddns:write, la clé provient de la liste renvoyée à l'étape précédente)
curl -X POST -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks/<key>/sync
```

## Permissions

| Domaine de permission | Nom | Permissions disponibles |
| --- | --- | --- |
| `portforward` | Redirection de ports | `portforward:read`、`portforward:write` |
| `protoroute` | Routage par protocole | `protoroute:read`、`protoroute:write` |
| `ddns` | DNS dynamique | `ddns:read`、`ddns:write` |
| `stun` | Traversée STUN | `stun:read`、`stun:write` |
| `tailscale` | Réseau Tailscale | `tailscale:read`、`tailscale:write` |
| `netbird` | Réseau NetBird | `netbird:read`、`netbird:write` |
| `easytier` | Réseau EasyTier | `easytier:read`、`easytier:write` |
| `wireguard` | Réseau WireGuard | `wireguard:read`、`wireguard:write` |
| `frp` | Traversée de réseau frp | `frp:read`、`frp:write` |
| `cloudflared` | Tunnel Cloudflare | `cloudflared:read`、`cloudflared:write` |
| `ssl` | Certificat SSL | `ssl:read`、`ssl:write` |
| `waf` | Pare-feu WAF | `waf:read`、`waf:write` |
| `webservice` | Service Web | `webservice:read`、`webservice:write` |
| `guard` | Prévention d'intrusion | `guard:read`、`guard:write` |
| `knock` | Port knocking | `knock:read`、`knock:write` |
| `wol` | Wake-on-LAN | `wol:read`、`wol:write` |
| `webterminal` | Terminal Web | `webterminal:read`、`webterminal:write` |
| `cron` | Tâche planifiée | `cron:read`、`cron:write` |
| `docker` | Gestion Docker | `docker:read`、`docker:write` |
| `webdav` | Service WebDAV | `webdav:read`、`webdav:write` |
| `ftp` | Service FTP | `ftp:read`、`ftp:write` |
| `smb` | Service SMB | `smb:read`、`smb:write` |
| `filebrowser` | File Browser | `filebrowser:read`、`filebrowser:write` |
| `storage` | Montages de stockage | `storage:read`、`storage:write` |
| `rclone` | Montage rclone | `rclone:read`、`rclone:write` |
| `notify` | Centre de notifications | `notify:read`、`notify:write` |
| `ntfy` | ntfy | `ntfy:read`、`ntfy:write` |
| `perf` | Performances | `perf:read`、`perf:write` |
| `uptime` | Surveillance de disponibilité | `uptime:read`、`uptime:write` |
| `nettools` | Diagnostic réseau | `nettools:read`、`nettools:write` |
| `backup` | Sauvegarde de configuration | `backup:read`、`backup:write` |
| `status` | État du système | `status:read` |
| `logs` | Journaux système | `logs:read` |
| `metrics` | Métriques (Prometheus) | `metrics:read` |
| `import` | Import de configuration Lucky | `import:write` |
| `fileusers` | Utilisateurs partagés des services de fichiers | `fileusers:read`、`fileusers:write` |
| `dnscreds` | Identifiants des fournisseurs DNS | `dnscreds:read`、`dnscreds:write` |

Syntaxe générique : `*:read` désigne la lecture seule sur tous les modules, `*:write` ou `*` la lecture et l'écriture sur tous les modules.

## Redirection de ports

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/portforward/logs` | `portforward:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/portforward/logs/sources` | `portforward:read` | Lister toutes les sources des journaux du module |
| GET | `/api/portforward/logs/export` | `portforward:read` | Exporter les journaux du module |
| GET | `/api/portforward/logs/context` | `portforward:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/portforward/logs/stats` | `portforward:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/portforward/logs/debug` | `portforward:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/portforward/logs/debug` | `portforward:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/portforward/logs/debug` | `portforward:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/portforward/logs` | `portforward:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/portforward/rules` | `portforward:read` | Lister Règle de redirection de ports |
| POST | `/api/portforward/rules` | `portforward:write` | Ajouter Règle de redirection de ports |
| POST | `/api/portforward/rules/{key}/copy` | `portforward:write` | Dupliquer Règle de redirection de ports |
| PUT | `/api/portforward/rules/{key}` | `portforward:write` | Modifier Règle de redirection de ports |
| DELETE | `/api/portforward/rules/{key}` | `portforward:write` | Supprimer Règle de redirection de ports |
| PUT | `/api/portforward/rules/{key}/enable` | `portforward:write` | Activer ou désactiver Règle de redirection de ports |
| PUT | `/api/portforward/rules-order` | `portforward:write` | Réordonner Règle de redirection de ports |
| PUT | `/api/portforward/rules-enable` | `portforward:write` | Activer ou désactiver en lot : Règle de redirection de ports |
| POST | `/api/portforward/rules-delete` | `portforward:write` | Supprimer en lot : Règle de redirection de ports |
| PUT | `/api/portforward/rules-group` | `portforward:write` | Définir le groupe de plusieurs éléments : Règle de redirection de ports |
| GET | `/api/portforward/settings` | `portforward:read` | Lire les paramètres globaux de redirection de ports |
| PUT | `/api/portforward/settings` | `portforward:write` | Enregistrer les paramètres globaux de redirection de ports |

## Routage par protocole

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/protoroute/logs` | `protoroute:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/protoroute/logs/sources` | `protoroute:read` | Lister toutes les sources des journaux du module |
| GET | `/api/protoroute/logs/export` | `protoroute:read` | Exporter les journaux du module |
| GET | `/api/protoroute/logs/context` | `protoroute:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/protoroute/logs/stats` | `protoroute:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/protoroute/logs/debug` | `protoroute:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/protoroute/logs/debug` | `protoroute:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/protoroute/logs/debug` | `protoroute:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/protoroute/logs` | `protoroute:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/protoroute/rules` | `protoroute:read` | Lister règle de routage par protocole |
| POST | `/api/protoroute/rules` | `protoroute:write` | Ajouter règle de routage par protocole |
| POST | `/api/protoroute/rules/{key}/copy` | `protoroute:write` | Dupliquer règle de routage par protocole |
| PUT | `/api/protoroute/rules/{key}` | `protoroute:write` | Modifier règle de routage par protocole |
| DELETE | `/api/protoroute/rules/{key}` | `protoroute:write` | Supprimer règle de routage par protocole |
| PUT | `/api/protoroute/rules/{key}/enable` | `protoroute:write` | Activer ou désactiver règle de routage par protocole |
| PUT | `/api/protoroute/rules-order` | `protoroute:write` | Réordonner règle de routage par protocole |
| PUT | `/api/protoroute/rules-enable` | `protoroute:write` | Activer ou désactiver en lot : règle de routage par protocole |
| POST | `/api/protoroute/rules-delete` | `protoroute:write` | Supprimer en lot : règle de routage par protocole |
| PUT | `/api/protoroute/rules-group` | `protoroute:write` | Définir le groupe de plusieurs éléments : règle de routage par protocole |
| GET | `/api/protoroute/settings` | `protoroute:read` | Lire les paramètres du routage par protocole |
| PUT | `/api/protoroute/settings` | `protoroute:write` | Enregistrer les paramètres du routage par protocole |

## DNS dynamique

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/ddns/logs` | `ddns:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/ddns/logs/sources` | `ddns:read` | Lister toutes les sources des journaux du module |
| GET | `/api/ddns/logs/export` | `ddns:read` | Exporter les journaux du module |
| GET | `/api/ddns/logs/context` | `ddns:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/ddns/logs/stats` | `ddns:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/ddns/logs/debug` | `ddns:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/ddns/logs/debug` | `ddns:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/ddns/logs/debug` | `ddns:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/ddns/logs` | `ddns:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/ddns/tasks` | `ddns:read` | Lister Tâche DDNS |
| POST | `/api/ddns/tasks` | `ddns:write` | Ajouter Tâche DDNS |
| POST | `/api/ddns/tasks/{key}/copy` | `ddns:write` | Dupliquer Tâche DDNS |
| PUT | `/api/ddns/tasks/{key}` | `ddns:write` | Modifier Tâche DDNS |
| DELETE | `/api/ddns/tasks/{key}` | `ddns:write` | Supprimer Tâche DDNS |
| PUT | `/api/ddns/tasks/{key}/enable` | `ddns:write` | Activer ou désactiver Tâche DDNS |
| PUT | `/api/ddns/tasks-order` | `ddns:write` | Réordonner Tâche DDNS |
| PUT | `/api/ddns/tasks-enable` | `ddns:write` | Activer ou désactiver en lot : Tâche DDNS |
| POST | `/api/ddns/tasks-delete` | `ddns:write` | Supprimer en lot : Tâche DDNS |
| PUT | `/api/ddns/tasks-group` | `ddns:write` | Définir le groupe de plusieurs éléments : Tâche DDNS |
| GET | `/api/ddns/tasks/{key}/secrets` | `ddns:write` | Afficher les secrets en clair |
| POST | `/api/ddns/tasks/{key}/sync` | `ddns:write` | Synchroniser immédiatement une tâche DDNS |
| DELETE | `/api/ddns/tasks/{key}/records/{rec}` | `ddns:write` | Supprimer un enregistrement d'une tâche DDNS |
| POST | `/api/ddns/tasks/{key}/remote-delete` | `ddns:write` | Supprimer chez le fournisseur DNS les enregistrements d’une tâche DDNS |
| PUT | `/api/ddns/tasks/{key}/records-layout` | `ddns:write` | Réordonner et grouper les enregistrements DNS d'une tâche |
| GET | `/api/ddns/providers` | `ddns:read` | Lister les fournisseurs DNS pris en charge et leurs paramètres requis |
| GET | `/api/ddns/netinterfaces` | `ddns:read` | Lister les cartes réseau de cette machine et leurs adresses |
| GET | `/api/ddns/dhcpv6-leases` | `ddns:read` | Lister les appareils ayant un bail DHCPv6 odhcpd en cours sur OpenWrt (regroupés par DUID) |
| POST | `/api/ddns/iptest` | `ddns:write` | Tester l'obtention de l'IP publique |
| POST | `/api/ddns/test-webhook` | Session connectée uniquement | Appelle une fois le webhook avec la configuration (éventuellement non enregistrée) de la tâche ; renvoie les valeurs des variables, la requête générée et la réponse |
| GET | `/api/ddns/defaults` | `ddns:read` | Lire les valeurs par défaut DDNS |
| GET | `/api/ddns/settings` | `ddns:read` | Lire les paramètres globaux DDNS |
| PUT | `/api/ddns/settings` | `ddns:write` | Enregistrer les paramètres globaux DDNS |

## Traversée STUN

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/stun/logs` | `stun:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/stun/logs/sources` | `stun:read` | Lister toutes les sources des journaux du module |
| GET | `/api/stun/logs/export` | `stun:read` | Exporter les journaux du module |
| GET | `/api/stun/logs/context` | `stun:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/stun/logs/stats` | `stun:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/stun/logs/debug` | `stun:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/stun/logs/debug` | `stun:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/stun/logs/debug` | `stun:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/stun/logs` | `stun:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/stun/rules` | `stun:read` | Lister Règle STUN |
| POST | `/api/stun/rules` | `stun:write` | Ajouter Règle STUN |
| POST | `/api/stun/rules/{key}/copy` | `stun:write` | Dupliquer Règle STUN |
| PUT | `/api/stun/rules/{key}` | `stun:write` | Modifier Règle STUN |
| DELETE | `/api/stun/rules/{key}` | `stun:write` | Supprimer Règle STUN |
| PUT | `/api/stun/rules/{key}/enable` | `stun:write` | Activer ou désactiver Règle STUN |
| PUT | `/api/stun/rules-order` | `stun:write` | Réordonner Règle STUN |
| PUT | `/api/stun/rules-enable` | `stun:write` | Activer ou désactiver en lot : Règle STUN |
| POST | `/api/stun/rules-delete` | `stun:write` | Supprimer en lot : Règle STUN |
| PUT | `/api/stun/rules-group` | `stun:write` | Définir le groupe de plusieurs éléments : Règle STUN |
| POST | `/api/stun/rules/{key}/restart` | `stun:write` | Redémarrer une règle STUN |
| GET | `/api/stun/netinterfaces` | `stun:read` | Lister les cartes réseau de cette machine et leurs adresses |
| GET | `/api/stun/settings` | `stun:read` | Lire les paramètres globaux STUN |
| PUT | `/api/stun/settings` | `stun:write` | Enregistrer les paramètres globaux STUN |
| POST | `/api/stun/test-hook` | Session connectée uniquement | Appelle une fois le webhook ou exécute une fois le script avec une configuration (éventuellement non enregistrée) ; renvoie les valeurs des variables et la requête et la réponse ou la sortie du script |

## Réseau Tailscale

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/tailscale/logs` | `tailscale:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/tailscale/logs/sources` | `tailscale:read` | Lister toutes les sources des journaux du module |
| GET | `/api/tailscale/logs/export` | `tailscale:read` | Exporter les journaux du module |
| GET | `/api/tailscale/logs/context` | `tailscale:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/tailscale/logs/stats` | `tailscale:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/tailscale/logs/debug` | `tailscale:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/tailscale/logs/debug` | `tailscale:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/tailscale/logs/debug` | `tailscale:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/tailscale/logs` | `tailscale:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/tailscale/instances` | `tailscale:read` | Lister instance Tailscale |
| POST | `/api/tailscale/instances` | `tailscale:write` | Ajouter une instance Tailscale |
| POST | `/api/tailscale/instances/{key}/copy` | `tailscale:write` | Dupliquer instance Tailscale |
| PUT | `/api/tailscale/instances/{key}` | `tailscale:write` | Modifier instance Tailscale |
| DELETE | `/api/tailscale/instances/{key}` | `tailscale:write` | Supprimer instance Tailscale |
| PUT | `/api/tailscale/instances/{key}/enable` | `tailscale:write` | Activer ou désactiver instance Tailscale |
| PUT | `/api/tailscale/instances-order` | `tailscale:write` | Réordonner instance Tailscale |
| PUT | `/api/tailscale/instances-enable` | `tailscale:write` | Activer ou désactiver en lot : instance Tailscale |
| POST | `/api/tailscale/instances-delete` | `tailscale:write` | Supprimer en lot : instance Tailscale |
| PUT | `/api/tailscale/instances-group` | `tailscale:write` | Définir le groupe de plusieurs éléments : instance Tailscale |
| GET | `/api/tailscale/instances/{key}/secrets` | `tailscale:write` | Afficher les secrets en clair |
| GET | `/api/tailscale/status` | `tailscale:read` | Voir l'état de connexion de toutes les instances Tailscale |
| GET | `/api/tailscale/instances/{key}/status` | `tailscale:read` | Voir l'état de connexion d'une instance Tailscale |
| POST | `/api/tailscale/instances/{key}/restart` | `tailscale:write` | Redémarrer une instance Tailscale |
| POST | `/api/tailscale/instances/{key}/logout` | `tailscale:write` | Déconnecter une instance Tailscale |
| GET | `/api/tailscale/instances/{key}/serve` | `tailscale:read` | Afficher les règles Serve / Funnel d'une instance et leur état |
| PUT | `/api/tailscale/instances/{key}/serve` | `tailscale:write` | Enregistrer et appliquer les règles Serve / Funnel d'une instance |
| GET | `/api/tailscale/instances/{key}/services` | `tailscale:read` | Afficher les Tailscale Services hébergés par une instance et leur état |
| PUT | `/api/tailscale/instances/{key}/services` | `tailscale:write` | Enregistrer et appliquer les Tailscale Services hébergés par une instance |
| POST | `/api/tailscale/instances/{key}/services/sync` | `tailscale:write` | Resynchroniser maintenant les définitions de Services, y compris les suppressions en échec |
| POST | `/api/tailscale/instances/{key}/services/{name}/claim` | `tailscale:write` | Reprendre une définition de Service existante du même nom ; l'instance la met ensuite à jour et la supprime avec le Service |
| POST | `/api/tailscale/instances/{key}/services/{name}/keep-definition` | `tailscale:write` | Renoncer à supprimer une définition de Service et la conserver dans le tailnet |
| GET | `/api/tailscale/settings` | `tailscale:read` | Lire les paramètres du programme Tailscale |
| PUT | `/api/tailscale/settings` | Session connectée uniquement | Enregistrer les paramètres du programme Tailscale |
| GET | `/api/tailscale/install` | `tailscale:read` | Voir les informations d'installation et la progression d'un programme géré |
| POST | `/api/tailscale/install` | `tailscale:write` | Installer ou mettre à jour en ligne un programme géré |
| POST | `/api/tailscale/install/check` | `tailscale:write` | Vérifier les mises à jour d'un programme géré |
| POST | `/api/tailscale/install/rollback` | `tailscale:write` | Revenir à une version précédente conservée |
| DELETE | `/api/tailscale/install` | `tailscale:write` | Désinstaller un programme géré |
| DELETE | `/api/tailscale/install/backups/{id}` | `tailscale:write` | Supprimer une version précédente conservée |
| POST | `/api/tailscale/reset` | `tailscale:write` | Rétablir les paramètres par défaut du module |

## Réseau NetBird

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/netbird/logs` | `netbird:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/netbird/logs/sources` | `netbird:read` | Lister toutes les sources des journaux du module |
| GET | `/api/netbird/logs/export` | `netbird:read` | Exporter les journaux du module |
| GET | `/api/netbird/logs/context` | `netbird:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/netbird/logs/stats` | `netbird:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/netbird/logs/debug` | `netbird:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/netbird/logs/debug` | `netbird:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/netbird/logs/debug` | `netbird:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/netbird/logs` | `netbird:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/netbird/instances` | `netbird:read` | Lister Instance NetBird |
| POST | `/api/netbird/instances` | `netbird:write` | Ajouter une instance NetBird |
| POST | `/api/netbird/instances/{key}/copy` | `netbird:write` | Dupliquer Instance NetBird |
| PUT | `/api/netbird/instances/{key}` | `netbird:write` | Modifier Instance NetBird |
| DELETE | `/api/netbird/instances/{key}` | `netbird:write` | Supprimer Instance NetBird |
| PUT | `/api/netbird/instances/{key}/enable` | `netbird:write` | Activer ou désactiver Instance NetBird |
| PUT | `/api/netbird/instances-order` | `netbird:write` | Réordonner Instance NetBird |
| PUT | `/api/netbird/instances-enable` | `netbird:write` | Activer ou désactiver en lot : Instance NetBird |
| POST | `/api/netbird/instances-delete` | `netbird:write` | Supprimer en lot : Instance NetBird |
| PUT | `/api/netbird/instances-group` | `netbird:write` | Définir le groupe de plusieurs éléments : Instance NetBird |
| GET | `/api/netbird/instances/{key}/secrets` | `netbird:write` | Afficher les secrets en clair |
| GET | `/api/netbird/status` | `netbird:read` | Afficher l'état de connexion de toutes les instances NetBird |
| GET | `/api/netbird/instances/{key}/status` | `netbird:read` | Afficher l'état de connexion d'une instance NetBird |
| POST | `/api/netbird/instances/{key}/restart` | `netbird:write` | Redémarrer une instance NetBird |
| POST | `/api/netbird/instances/{key}/logout` | `netbird:write` | Se déconnecter d'une instance NetBird |
| GET | `/api/netbird/settings` | `netbird:read` | Lire les paramètres du programme NetBird |
| PUT | `/api/netbird/settings` | Session connectée uniquement | Enregistrer les paramètres du programme NetBird |
| GET | `/api/netbird/install` | `netbird:read` | Voir les informations d'installation et la progression d'un programme géré |
| POST | `/api/netbird/install` | `netbird:write` | Installer ou mettre à jour en ligne un programme géré |
| POST | `/api/netbird/install/check` | `netbird:write` | Vérifier les mises à jour d'un programme géré |
| POST | `/api/netbird/install/rollback` | `netbird:write` | Revenir à une version précédente conservée |
| DELETE | `/api/netbird/install` | `netbird:write` | Désinstaller un programme géré |
| DELETE | `/api/netbird/install/backups/{id}` | `netbird:write` | Supprimer une version précédente conservée |
| POST | `/api/netbird/reset` | `netbird:write` | Rétablir les paramètres par défaut du module |

## Réseau EasyTier

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/easytier/logs` | `easytier:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/easytier/logs/sources` | `easytier:read` | Lister toutes les sources des journaux du module |
| GET | `/api/easytier/logs/export` | `easytier:read` | Exporter les journaux du module |
| GET | `/api/easytier/logs/context` | `easytier:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/easytier/logs/stats` | `easytier:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/easytier/logs/debug` | `easytier:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/easytier/logs/debug` | `easytier:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/easytier/logs/debug` | `easytier:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/easytier/logs` | `easytier:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/easytier/instances` | `easytier:read` | Lister Instance EasyTier |
| POST | `/api/easytier/instances` | `easytier:write` | Ajouter une instance EasyTier |
| POST | `/api/easytier/instances/{key}/copy` | `easytier:write` | Dupliquer Instance EasyTier |
| PUT | `/api/easytier/instances/{key}` | `easytier:write` | Modifier Instance EasyTier |
| DELETE | `/api/easytier/instances/{key}` | `easytier:write` | Supprimer Instance EasyTier |
| PUT | `/api/easytier/instances/{key}/enable` | `easytier:write` | Activer ou désactiver Instance EasyTier |
| PUT | `/api/easytier/instances-order` | `easytier:write` | Réordonner Instance EasyTier |
| PUT | `/api/easytier/instances-enable` | `easytier:write` | Activer ou désactiver en lot : Instance EasyTier |
| POST | `/api/easytier/instances-delete` | `easytier:write` | Supprimer en lot : Instance EasyTier |
| PUT | `/api/easytier/instances-group` | `easytier:write` | Définir le groupe de plusieurs éléments : Instance EasyTier |
| GET | `/api/easytier/instances/{key}/secrets` | `easytier:write` | Afficher les secrets en clair |
| GET | `/api/easytier/status` | `easytier:read` | Afficher l'état d'exécution de toutes les instances EasyTier |
| GET | `/api/easytier/instances/{key}/status` | `easytier:read` | Afficher l'état d'exécution d'une instance EasyTier |
| POST | `/api/easytier/instances/{key}/restart` | `easytier:write` | Redémarrer une instance EasyTier |
| GET | `/api/easytier/settings` | `easytier:read` | Lire les paramètres du programme EasyTier |
| PUT | `/api/easytier/settings` | Session connectée uniquement | Enregistrer les paramètres du programme EasyTier |
| GET | `/api/easytier/install` | `easytier:read` | Voir les informations d'installation et la progression d'un programme géré |
| POST | `/api/easytier/install` | `easytier:write` | Installer ou mettre à jour en ligne un programme géré |
| POST | `/api/easytier/install/check` | `easytier:write` | Vérifier les mises à jour d'un programme géré |
| POST | `/api/easytier/install/rollback` | `easytier:write` | Revenir à une version précédente conservée |
| DELETE | `/api/easytier/install` | `easytier:write` | Désinstaller un programme géré |
| DELETE | `/api/easytier/install/backups/{id}` | `easytier:write` | Supprimer une version précédente conservée |
| POST | `/api/easytier/reset` | `easytier:write` | Rétablir les paramètres par défaut du module |

## Réseau WireGuard

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/wireguard/logs` | `wireguard:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/wireguard/logs/sources` | `wireguard:read` | Lister toutes les sources des journaux du module |
| GET | `/api/wireguard/logs/export` | `wireguard:read` | Exporter les journaux du module |
| GET | `/api/wireguard/logs/context` | `wireguard:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/wireguard/logs/stats` | `wireguard:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/wireguard/logs/debug` | `wireguard:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/wireguard/logs/debug` | `wireguard:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/wireguard/logs/debug` | `wireguard:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/wireguard/logs` | `wireguard:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/wireguard/instances` | `wireguard:read` | Lister Interface WireGuard |
| POST | `/api/wireguard/instances` | `wireguard:write` | Ajouter une interface WireGuard |
| POST | `/api/wireguard/instances/{key}/copy` | `wireguard:write` | Dupliquer Interface WireGuard |
| PUT | `/api/wireguard/instances/{key}` | `wireguard:write` | Modifier Interface WireGuard |
| DELETE | `/api/wireguard/instances/{key}` | `wireguard:write` | Supprimer Interface WireGuard |
| PUT | `/api/wireguard/instances/{key}/enable` | `wireguard:write` | Activer ou désactiver Interface WireGuard |
| PUT | `/api/wireguard/instances-order` | `wireguard:write` | Réordonner Interface WireGuard |
| PUT | `/api/wireguard/instances-enable` | `wireguard:write` | Activer ou désactiver en lot : Interface WireGuard |
| POST | `/api/wireguard/instances-delete` | `wireguard:write` | Supprimer en lot : Interface WireGuard |
| PUT | `/api/wireguard/instances-group` | `wireguard:write` | Définir le groupe de plusieurs éléments : Interface WireGuard |
| GET | `/api/wireguard/instances/{key}/secrets` | `wireguard:write` | Afficher les secrets en clair |
| GET | `/api/wireguard/status` | `wireguard:read` | Voir l'état d'exécution de toutes les interfaces WireGuard |
| GET | `/api/wireguard/instances/{key}/status` | `wireguard:read` | Voir l'état d'exécution d'une interface WireGuard |
| POST | `/api/wireguard/instances/{key}/restart` | `wireguard:write` | Recréer l'interface WireGuard |
| GET | `/api/wireguard/instances/{key}/peers/{peer}/config` | `wireguard:write` | Exporter le fichier de configuration d'un pair |
| POST | `/api/wireguard/keypair` | `wireguard:write` | Générer une paire de clés WireGuard |
| POST | `/api/wireguard/psk` | `wireguard:write` | Générer une clé pré-partagée |
| POST | `/api/wireguard/reset` | `wireguard:write` | Rétablir les paramètres par défaut du module |

## Traversée de réseau frp

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/frp/logs` | `frp:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/frp/logs/sources` | `frp:read` | Lister toutes les sources des journaux du module |
| GET | `/api/frp/logs/export` | `frp:read` | Exporter les journaux du module |
| GET | `/api/frp/logs/context` | `frp:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/frp/logs/stats` | `frp:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/frp/logs/debug` | `frp:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/frp/logs/debug` | `frp:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/frp/logs/debug` | `frp:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/frp/logs` | `frp:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/frp/clients` | `frp:read` | Lister Client frp |
| POST | `/api/frp/clients` | `frp:write` | Ajouter Client frp |
| POST | `/api/frp/clients/{key}/copy` | `frp:write` | Dupliquer Client frp |
| PUT | `/api/frp/clients/{key}` | `frp:write` | Modifier Client frp |
| DELETE | `/api/frp/clients/{key}` | `frp:write` | Supprimer Client frp |
| PUT | `/api/frp/clients/{key}/enable` | `frp:write` | Activer ou désactiver Client frp |
| PUT | `/api/frp/clients-order` | `frp:write` | Réordonner Client frp |
| PUT | `/api/frp/clients-enable` | `frp:write` | Activer ou désactiver en lot : Client frp |
| POST | `/api/frp/clients-delete` | `frp:write` | Supprimer en lot : Client frp |
| PUT | `/api/frp/clients-group` | `frp:write` | Définir le groupe de plusieurs éléments : Client frp |
| GET | `/api/frp/clients/{key}/secrets` | `frp:write` | Afficher les secrets en clair |
| GET | `/api/frp/servers` | `frp:read` | Lister Serveur frp |
| POST | `/api/frp/servers` | `frp:write` | Ajouter Serveur frp |
| POST | `/api/frp/servers/{key}/copy` | `frp:write` | Dupliquer Serveur frp |
| PUT | `/api/frp/servers/{key}` | `frp:write` | Modifier Serveur frp |
| DELETE | `/api/frp/servers/{key}` | `frp:write` | Supprimer Serveur frp |
| PUT | `/api/frp/servers/{key}/enable` | `frp:write` | Activer ou désactiver Serveur frp |
| PUT | `/api/frp/servers-order` | `frp:write` | Réordonner Serveur frp |
| PUT | `/api/frp/servers-enable` | `frp:write` | Activer ou désactiver en lot : Serveur frp |
| POST | `/api/frp/servers-delete` | `frp:write` | Supprimer en lot : Serveur frp |
| PUT | `/api/frp/servers-group` | `frp:write` | Définir le groupe de plusieurs éléments : Serveur frp |
| GET | `/api/frp/servers/{key}/secrets` | `frp:write` | Afficher les secrets en clair |
| GET | `/api/frp/proxies` | `frp:read` | Lister proxys frp |
| POST | `/api/frp/proxies` | `frp:write` | Ajouter proxys frp |
| POST | `/api/frp/proxies/{key}/copy` | `frp:write` | Dupliquer proxys frp |
| PUT | `/api/frp/proxies/{key}` | `frp:write` | Modifier proxys frp |
| DELETE | `/api/frp/proxies/{key}` | `frp:write` | Supprimer proxys frp |
| PUT | `/api/frp/proxies/{key}/enable` | `frp:write` | Activer ou désactiver proxys frp |
| PUT | `/api/frp/proxies-order` | `frp:write` | Réordonner proxys frp |
| PUT | `/api/frp/proxies-enable` | `frp:write` | Activer ou désactiver en lot : proxys frp |
| POST | `/api/frp/proxies-delete` | `frp:write` | Supprimer en lot : proxys frp |
| PUT | `/api/frp/proxies-group` | `frp:write` | Définir le groupe de plusieurs éléments : proxys frp |
| GET | `/api/frp/proxies/{key}/secrets` | `frp:write` | Afficher les secrets en clair |
| POST | `/api/frp/import` | `frp:write` | Importer une configuration frpc / frps existante (anciens ini et nouveaux toml pris en charge) ; aperçu uniquement si apply vaut false |
| GET | `/api/frp/status` | `frp:read` | Lire l’état de toutes les instances activées (état des proxys frpc et résumé frps) |
| GET | `/api/frp/servers/{key}/status` | `frp:read` | Lire les proxys, clients et sources de connexion d’une instance frps |
| GET | `/api/frp/install` | `frp:read` | Voir les informations d'installation et la progression d'un programme géré |
| POST | `/api/frp/install` | `frp:write` | Installer ou mettre à jour en ligne un programme géré |
| POST | `/api/frp/install/check` | `frp:write` | Vérifier les mises à jour d'un programme géré |
| POST | `/api/frp/install/rollback` | `frp:write` | Revenir à une version précédente conservée |
| DELETE | `/api/frp/install` | `frp:write` | Désinstaller un programme géré |
| DELETE | `/api/frp/install/backups/{id}` | `frp:write` | Supprimer une version précédente conservée |
| POST | `/api/frp/clients/{key}/restart` | `frp:write` | Redémarrer l'instance frpc |
| POST | `/api/frp/servers/{key}/restart` | `frp:write` | Redémarrer l'instance frps |
| GET | `/api/frp/settings` | `frp:read` | Lire les chemins et versions des programmes |
| PUT | `/api/frp/settings` | `frp:write` | Enregistrer les chemins des programmes |
| POST | `/api/frp/reset` | `frp:write` | Rétablir les paramètres par défaut du module |

## Tunnel Cloudflare

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/cloudflared/logs` | `cloudflared:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/cloudflared/logs/sources` | `cloudflared:read` | Lister toutes les sources des journaux du module |
| GET | `/api/cloudflared/logs/export` | `cloudflared:read` | Exporter les journaux du module |
| GET | `/api/cloudflared/logs/context` | `cloudflared:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/cloudflared/logs/stats` | `cloudflared:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/cloudflared/logs/debug` | `cloudflared:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/cloudflared/logs/debug` | `cloudflared:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/cloudflared/logs/debug` | `cloudflared:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/cloudflared/logs` | `cloudflared:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/cloudflared/tunnels` | `cloudflared:read` | Lister Tunnel Cloudflare |
| POST | `/api/cloudflared/tunnels` | `cloudflared:write` | Ajouter Tunnel Cloudflare |
| POST | `/api/cloudflared/tunnels/{key}/copy` | `cloudflared:write` | Dupliquer Tunnel Cloudflare |
| PUT | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Modifier Tunnel Cloudflare |
| DELETE | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Supprimer Tunnel Cloudflare |
| PUT | `/api/cloudflared/tunnels/{key}/enable` | `cloudflared:write` | Activer ou désactiver Tunnel Cloudflare |
| PUT | `/api/cloudflared/tunnels-order` | `cloudflared:write` | Réordonner Tunnel Cloudflare |
| PUT | `/api/cloudflared/tunnels-enable` | `cloudflared:write` | Activer ou désactiver en lot : Tunnel Cloudflare |
| POST | `/api/cloudflared/tunnels-delete` | `cloudflared:write` | Supprimer en lot : Tunnel Cloudflare |
| PUT | `/api/cloudflared/tunnels-group` | `cloudflared:write` | Définir le groupe de plusieurs éléments : Tunnel Cloudflare |
| GET | `/api/cloudflared/tunnels/{key}/secrets` | `cloudflared:write` | Afficher les secrets en clair |
| POST | `/api/cloudflared/tunnels/{key}/restart` | `cloudflared:write` | Redémarrer un tunnel Cloudflare |
| GET | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:read` | Lire les routes d'un tunnel à jeton |
| PUT | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:write` | Enregistrer les routes d'un tunnel à jeton |
| GET | `/api/cloudflared/settings` | `cloudflared:read` | Lire les paramètres du tunnel Cloudflare |
| PUT | `/api/cloudflared/settings` | `cloudflared:write` | Enregistrer les paramètres du tunnel Cloudflare |
| GET | `/api/cloudflared/install` | `cloudflared:read` | Voir les informations d'installation et la progression d'un programme géré |
| POST | `/api/cloudflared/install` | `cloudflared:write` | Installer ou mettre à jour en ligne un programme géré |
| POST | `/api/cloudflared/install/check` | `cloudflared:write` | Vérifier les mises à jour d'un programme géré |
| POST | `/api/cloudflared/install/rollback` | `cloudflared:write` | Revenir à une version précédente conservée |
| DELETE | `/api/cloudflared/install` | `cloudflared:write` | Désinstaller un programme géré |
| DELETE | `/api/cloudflared/install/backups/{id}` | `cloudflared:write` | Supprimer une version précédente conservée |
| POST | `/api/cloudflared/reset` | `cloudflared:write` | Rétablir les paramètres par défaut du module |

## Certificat SSL

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/ssl/logs` | `ssl:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/ssl/logs/sources` | `ssl:read` | Lister toutes les sources des journaux du module |
| GET | `/api/ssl/logs/export` | `ssl:read` | Exporter les journaux du module |
| GET | `/api/ssl/logs/context` | `ssl:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/ssl/logs/stats` | `ssl:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/ssl/logs/debug` | `ssl:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/ssl/logs/debug` | `ssl:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/ssl/logs/debug` | `ssl:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/ssl/logs` | `ssl:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/ssl/certs` | `ssl:read` | Lister Certificat |
| POST | `/api/ssl/certs` | `ssl:write` | Ajouter Certificat |
| POST | `/api/ssl/certs/{key}/copy` | `ssl:write` | Dupliquer Certificat |
| PUT | `/api/ssl/certs/{key}` | `ssl:write` | Modifier Certificat |
| DELETE | `/api/ssl/certs/{key}` | `ssl:write` | Supprimer Certificat |
| PUT | `/api/ssl/certs/{key}/enable` | `ssl:write` | Activer ou désactiver Certificat |
| PUT | `/api/ssl/certs-order` | `ssl:write` | Réordonner Certificat |
| PUT | `/api/ssl/certs-enable` | `ssl:write` | Activer ou désactiver en lot : Certificat |
| POST | `/api/ssl/certs-delete` | `ssl:write` | Supprimer en lot : Certificat |
| PUT | `/api/ssl/certs-group` | `ssl:write` | Définir le groupe de plusieurs éléments : Certificat |
| GET | `/api/ssl/certs/{key}/secrets` | `ssl:write` | Afficher les secrets en clair |
| POST | `/api/ssl/certs/{key}/renew` | `ssl:write` | Émettre ou renouveler un certificat immédiatement |
| GET | `/api/ssl/certs/{key}/download` | `ssl:write` | Télécharger le certificat et la clé privée |
| POST | `/api/ssl/certs/{key}/deploy` | `ssl:write` | Déployer un certificat maintenant |
| POST | `/api/ssl/test-script` | `ssl:write` | Exécute une fois le script de changement de certificat avec les paramètres de copie (éventuellement non enregistrés) ; renvoie les valeurs des variables, le code de sortie et la sortie |
| GET | `/api/ssl/deploy-targets` | `ssl:read` | Lister les cibles de déploiement disponibles |
| GET | `/api/ssl/fnos-certs` | `ssl:read` | Lister les certificats système de fnOS |
| GET | `/api/ssl/providers` | `ssl:read` | Lister les fournisseurs de validation DNS pris en charge |
| GET | `/api/ssl/settings` | `ssl:read` | Lire les paramètres globaux des certificats |
| PUT | `/api/ssl/settings` | `ssl:write` | Enregistrer les paramètres globaux des certificats |

## Pare-feu WAF

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/waf/logs` | `waf:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/waf/logs/sources` | `waf:read` | Lister toutes les sources des journaux du module |
| GET | `/api/waf/logs/export` | `waf:read` | Exporter les journaux du module |
| GET | `/api/waf/logs/context` | `waf:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/waf/logs/stats` | `waf:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/waf/logs/debug` | `waf:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/waf/logs/debug` | `waf:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/waf/logs/debug` | `waf:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/waf/logs` | `waf:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/waf/instances` | `waf:read` | Lister Instance WAF |
| POST | `/api/waf/instances` | `waf:write` | Ajouter Instance WAF |
| POST | `/api/waf/instances/{key}/copy` | `waf:write` | Dupliquer Instance WAF |
| PUT | `/api/waf/instances/{key}` | `waf:write` | Modifier Instance WAF |
| DELETE | `/api/waf/instances/{key}` | `waf:write` | Supprimer Instance WAF |
| PUT | `/api/waf/instances/{key}/enable` | `waf:write` | Activer ou désactiver Instance WAF |
| PUT | `/api/waf/instances-order` | `waf:write` | Réordonner Instance WAF |
| PUT | `/api/waf/instances-enable` | `waf:write` | Activer ou désactiver en lot : Instance WAF |
| POST | `/api/waf/instances-delete` | `waf:write` | Supprimer en lot : Instance WAF |
| PUT | `/api/waf/instances-group` | `waf:write` | Définir le groupe de plusieurs éléments : Instance WAF |
| POST | `/api/waf/safeline/test` | `waf:write` | Tester le moteur de détection SafeLine |
| GET | `/api/waf/crs` | `waf:read` | Lister les fichiers de règles OWASP CRS |
| GET | `/api/waf/crs/{file}` | `waf:read` | Lire un fichier de règles CRS |

## Service Web

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/webservice/logs` | `webservice:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/webservice/logs/sources` | `webservice:read` | Lister toutes les sources des journaux du module |
| GET | `/api/webservice/logs/export` | `webservice:read` | Exporter les journaux du module |
| GET | `/api/webservice/logs/context` | `webservice:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/webservice/logs/stats` | `webservice:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/webservice/logs/debug` | `webservice:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/webservice/logs/debug` | `webservice:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/webservice/logs/debug` | `webservice:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/webservice/logs` | `webservice:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/webservice/listeners` | `webservice:read` | Lister Écoute du service Web |
| POST | `/api/webservice/listeners` | `webservice:write` | Ajouter Écoute du service Web |
| POST | `/api/webservice/listeners/{key}/copy` | `webservice:write` | Dupliquer Écoute du service Web |
| PUT | `/api/webservice/listeners/{key}` | `webservice:write` | Modifier Écoute du service Web |
| DELETE | `/api/webservice/listeners/{key}` | `webservice:write` | Supprimer Écoute du service Web |
| PUT | `/api/webservice/listeners/{key}/enable` | `webservice:write` | Activer ou désactiver Écoute du service Web |
| PUT | `/api/webservice/listeners-order` | `webservice:write` | Réordonner Écoute du service Web |
| PUT | `/api/webservice/listeners-enable` | `webservice:write` | Activer ou désactiver en lot : Écoute du service Web |
| POST | `/api/webservice/listeners-delete` | `webservice:write` | Supprimer en lot : Écoute du service Web |
| GET | `/api/webservice/iplists` | `webservice:read` | Lister les listes d’IP abonnées |
| POST | `/api/webservice/iplists` | `webservice:write` | Ajouter Liste d'IP abonnée |
| POST | `/api/webservice/iplists/{key}/copy` | `webservice:write` | Dupliquer Liste d'IP abonnée |
| PUT | `/api/webservice/iplists/{key}` | `webservice:write` | Modifier Liste d'IP abonnée |
| DELETE | `/api/webservice/iplists/{key}` | `webservice:write` | Supprimer Liste d'IP abonnée |
| PUT | `/api/webservice/iplists/{key}/enable` | `webservice:write` | Activer ou désactiver Liste d'IP abonnée |
| PUT | `/api/webservice/iplists-order` | `webservice:write` | Réordonner Liste d'IP abonnée |
| PUT | `/api/webservice/iplists-enable` | `webservice:write` | Activer ou désactiver en lot : Liste d'IP abonnée |
| POST | `/api/webservice/iplists-delete` | `webservice:write` | Supprimer en lot : Liste d'IP abonnée |
| POST | `/api/webservice/iplists/{key}/refresh` | `webservice:write` | Actualiser maintenant une liste d'IP abonnée |
| GET | `/api/webservice/errorpages` | `webservice:read` | Liste des pages d'erreur personnalisées (sans le contenu des pages) |
| POST | `/api/webservice/errorpages` | `webservice:write` | Ajouter une page d'erreur personnalisée : la page téléversée est nettoyée avant l'enregistrement ; pour une page fichier, la disponibilité du fichier est vérifiée |
| GET | `/api/webservice/errorpages/{key}` | `webservice:read` | Lire une page d'erreur personnalisée (contenu de la page inclus) |
| PUT | `/api/webservice/errorpages/{key}` | `webservice:write` | Modifier une page d'erreur personnalisée |
| DELETE | `/api/webservice/errorpages/{key}` | `webservice:write` | Supprimer une page d'erreur personnalisée (refusé tant que des sites l'utilisent) |
| POST | `/api/webservice/errorpages/check` | `webservice:write` | Vérifie la sécurité et l'utilisabilité d'une page et génère un aperçu sans enregistrer |
| GET | `/api/webservice/errorpages/styles` | `webservice:read` | Aperçu du style par défaut et de tous les styles intégrés ; ?code= définit le code d'état (502 par défaut) |
| GET | `/api/webservice/errorpages/{key}/preview` | `webservice:read` | Aperçu d'une page d'erreur personnalisée ; ?code= définit le code d'état (502 par défaut) |
| GET | `/api/webservice/panels` | `webservice:read` | Lister Panneaux de navigation |
| POST | `/api/webservice/panels` | `webservice:write` | Ajouter Panneaux de navigation |
| POST | `/api/webservice/panels/{key}/copy` | `webservice:write` | Dupliquer Panneaux de navigation |
| PUT | `/api/webservice/panels/{key}` | `webservice:write` | Modifier Panneaux de navigation |
| DELETE | `/api/webservice/panels/{key}` | `webservice:write` | Supprimer Panneaux de navigation |
| PUT | `/api/webservice/panels/{key}/enable` | `webservice:write` | Activer ou désactiver Panneaux de navigation |
| PUT | `/api/webservice/panels-order` | `webservice:write` | Réordonner Panneaux de navigation |
| PUT | `/api/webservice/panels-enable` | `webservice:write` | Activer ou désactiver en lot : Panneaux de navigation |
| POST | `/api/webservice/panels-delete` | `webservice:write` | Supprimer en lot : Panneaux de navigation |
| PUT | `/api/webservice/panels-group` | `webservice:write` | Définir le groupe de plusieurs éléments : Panneaux de navigation |
| POST | `/api/webservice/panels/preview` | `webservice:write` | Aperçu du panneau de navigation |
| GET | `/api/webservice/panels/icons` | `webservice:read` | Icônes intégrées des panneaux de navigation |
| POST | `/api/webservice/panels/sunpanel` | `webservice:write` | Convertir la configuration Sun-Panel |
| POST | `/api/webservice/panels/favicon` | `webservice:write` | Récupère l'icône d'un site à partir des adresses du lien : essaie chaque adresse dans l'ordre, lit les icônes déclarées dans la page et son Web App Manifest, se rabat sur /favicon.ico et renvoie une image data:image sans l'enregistrer. Les adresses doivent être en http/https et sans variables |
| GET | `/api/webservice/maintenance` | `webservice:read` | Lister Plans de maintenance |
| POST | `/api/webservice/maintenance` | `webservice:write` | Ajouter Plans de maintenance |
| POST | `/api/webservice/maintenance/{key}/copy` | `webservice:write` | Dupliquer Plans de maintenance |
| PUT | `/api/webservice/maintenance/{key}` | `webservice:write` | Modifier Plans de maintenance |
| DELETE | `/api/webservice/maintenance/{key}` | `webservice:write` | Supprimer Plans de maintenance |
| PUT | `/api/webservice/maintenance/{key}/enable` | `webservice:write` | Activer ou désactiver Plans de maintenance |
| PUT | `/api/webservice/maintenance-order` | `webservice:write` | Réordonner Plans de maintenance |
| PUT | `/api/webservice/maintenance-enable` | `webservice:write` | Activer ou désactiver en lot : Plans de maintenance |
| POST | `/api/webservice/maintenance-delete` | `webservice:write` | Supprimer en lot : Plans de maintenance |
| GET | `/api/webservice/users` | `webservice:read` | Lire les utilisateurs partagés et le fournisseur d'identité OIDC |
| PUT | `/api/webservice/users` | `webservice:write` | Enregistrer utilisateurs partagés et fournisseur d'identité OIDC, configurer les sites en masse |
| DELETE | `/api/webservice/users/{id}/passkeys/{cred}` | `webservice:write` | Supprime une Passkey d'un utilisateur partagé (id est l'ID de l'utilisateur partagé, cred l'identifiant de la Passkey) ; les Passkeys ne peuvent être enregistrées que par les utilisateurs eux-mêmes, les administrateurs peuvent seulement les supprimer, par exemple en cas de perte d'un appareil |
| POST | `/api/webservice/sites/batch` | `webservice:write` | Opérations groupées sur les sites : activer, désactiver, supprimer, ajouter, retirer ou remplacer des domaines, modifier certaines options ou déplacer vers un autre écouteur ; l'enregistrement n'a lieu que si tous les sites passent la validation, rien n'est modifié si l'un d'eux échoue |
| GET | `/api/webservice/cache` | `webservice:read` | Nombre d'entrées et taille du cache de réponses du site (?listener=&site=) |
| POST | `/api/webservice/cache/purge` | `webservice:write` | Vide le cache de réponses du site : laissez path vide pour tout vider, sinon seules les entrées dont le chemin correspond sont supprimées (même syntaxe que les chemins des règles de cache, * pris en charge) |
| POST | `/api/webservice/listeners/{key}/ech/rotate` | `webservice:write` | Renouvelle la clé ECH du listener : la nouvelle clé est effective immédiatement et la précédente continue de déchiffrer ; renvoie la vue du listener, où ech.configList est la nouvelle configuration à publier dans l'enregistrement HTTPS |
| POST | `/api/webservice/import/nginx` | `webservice:write` | Importer une configuration nginx |
| GET | `/api/webservice/settings` | `webservice:read` | Lire les paramètres globaux du service Web |
| GET | `/api/webservice/settings/secrets/totp` | `webservice:write` | Afficher en clair les secrets TOTP des utilisateurs partagés (indexés par nom d'utilisateur) |
| GET | `/api/webservice/settings/secrets/oauth` | `webservice:write` | Afficher en clair les Client Secret des connexions tierces (indexés par identifiant de méthode) |
| GET | `/api/webservice/settings/secrets/marker` | `webservice:write` | Afficher en clair la clé du marqueur d'authentification (authMarkerKey) |
| POST | `/api/webservice/totp-secret` | `webservice:write` | Générer une nouvelle clé TOTP pour un utilisateur partagé (non enregistrée ; effective après enregistrement) |
| PUT | `/api/webservice/settings` | `webservice:write` | Enregistrer les paramètres globaux du service Web |
| GET | `/api/webservice/stats` | `webservice:read` | Statistiques par minute du site (?listener=&site=&minutes=) |
| GET | `/api/webservice/metrics` | `webservice:read` | Métriques au format texte Prometheus |
| GET | `/api/webservice/topology` | `webservice:read` | Instantané de la topologie des services Web |
| GET | `/api/webservice/route-match` | `webservice:read` | Test de correspondance de route d'une requête : à partir d'une adresse d'accès (?url=&method=&listener=&ip=), renvoie l'écouteur, le site, la règle de chemin et la raison de l'acheminement ; le résultat provient des écouteurs en cours d'exécution et correspond au traitement réel, et les étapes qui dépendent de l'adresse du visiteur, de l'état de connexion, etc. sont marquées comme décidées à l'exécution |
| GET | `/api/webservice/cert-impact` | `webservice:read,ssl:read` | Impact d'un changement de certificat (?cert=key du certificat) : énumère les domaines de sites servis en HTTPS par ce certificat et les certificats que le handshake utiliserait après sa suppression ou désactivation (vide s'il n'y a pas de remplaçant) |
| GET | `/api/webservice/site-templates` | `webservice:read` | Utilise un site existant comme modèle : énumère les réglages qu'un site de proxy inverse peut reprendre (site, même structure que la configuration du site), sans la key, le nom, les domaines, les backends, les remarques, les comptes et mots de passe, les liens de partage, les backends par chemin, la répartition par utilisateur, le proxy sortant, l'icône du site ni l'entrée « Autoriser après connexion » ; omitted liste les champs définis par le site mais absents du modèle |
| GET | `/api/webservice/visitors` | `webservice:read` | Liste de l'audit des visiteurs |
| GET | `/api/webservice/visitors/detail` | `webservice:read` | Enregistrement d'audit d'un visiteur |
| POST | `/api/webservice/visitors/delete` | `webservice:write` | Supprimer des enregistrements de l'audit des visiteurs |
| GET | `/api/webservice/visitors/settings` | `webservice:read` | Lire les paramètres et l'état du stockage de l'audit des visiteurs |
| PUT | `/api/webservice/visitors/settings` | `webservice:write` | Enregistrer les paramètres de l'audit des visiteurs |
| GET | `/api/webservice/topology/replay` | `webservice:read` | Aperçu de la relecture de la topologie |
| GET | `/api/webservice/topology/replay/frame` | `webservice:read` | Instantané de relecture de la topologie à un instant |
| PUT | `/api/webservice/topology/replay/settings` | `webservice:write` | Modifier les paramètres de relecture de la topologie |
| GET | `/api/webservice/loginpage` | `webservice:read` | Lire l’apparence des pages d’authentification web (connexion, changement de mot de passe, gestion des Passkeys) et la liste des styles intégrés |
| PUT | `/api/webservice/loginpage` | `webservice:write` | Enregistrer l’apparence des pages d’authentification web : style, couleur principale, image de fond, logo, titre, description, mention en pied de page et CSS personnalisé |
| POST | `/api/webservice/loginpage/preview` | `webservice:write` | Générer des aperçus de la page de connexion pour une apparence (même non enregistrée) ; si styles est vide, le style par défaut et tous les styles intégrés sont générés |
| POST | `/api/webservice/diagnose` | `webservice:write` | Diagnostic du site |
| GET | `/api/webservice/connections` | `webservice:read` | Requêtes en cours et longues requêtes récemment terminées d’un site (?listener=&site=&q=) |
| POST | `/api/webservice/connections/close` | `webservice:write` | Fermer une requête en cours sur un site, en bloquant éventuellement son adresse source (banSeconds -1 signifie permanent) |
| GET | `/api/webservice/bans` | `webservice:read` | IP actuellement bannies |
| POST | `/api/webservice/bans` | `webservice:write` | Bloquer manuellement une IP (seconds : 0 signifie 24 heures, -1 signifie permanent) |
| DELETE | `/api/webservice/bans` | `webservice:write` | Lever un bannissement (le body est {"key": adresse}) |
| GET | `/api/webservice/geoip` | `webservice:read` | État de la base GeoIP |
| POST | `/api/webservice/geoip/upload` | `webservice:write` | Téléverser la base GeoIP (champ multipart file, .mmdb) |
| POST | `/api/webservice/geoip/download` | `webservice:write` | Télécharger la base GeoIP (.mmdb) depuis une adresse |
| DELETE | `/api/webservice/geoip` | `webservice:write` | Supprimer la base GeoIP |
| GET | `/api/webservice/geoip/asn` | `webservice:read` | État de la base de données ASN |
| GET | `/api/webservice/geoip/asn/search` | `webservice:read` | Rechercher tous les numéros ASN et organisations dans la base ASN chargée (?q=mot&ids=liste&limit=50) |
| POST | `/api/webservice/geoip/asn/upload` | `webservice:write` | Téléverser la base ASN (champ multipart file, .mmdb) |
| POST | `/api/webservice/geoip/asn/download` | `webservice:write` | Télécharger la base ASN (.mmdb) depuis une URL |
| DELETE | `/api/webservice/geoip/asn` | `webservice:write` | Supprimer la base ASN |

## Prévention d'intrusion

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/guard/logs` | `guard:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/guard/logs/sources` | `guard:read` | Lister toutes les sources des journaux du module |
| GET | `/api/guard/logs/export` | `guard:read` | Exporter les journaux du module |
| GET | `/api/guard/logs/context` | `guard:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/guard/logs/stats` | `guard:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/guard/logs/debug` | `guard:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/guard/logs/debug` | `guard:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/guard/logs/debug` | `guard:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/guard/logs` | `guard:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/guard/jails` | `guard:read` | Lister règle de prévention des intrusions |
| POST | `/api/guard/jails` | `guard:write` | Ajouter règle de prévention des intrusions |
| POST | `/api/guard/jails/{key}/copy` | `guard:write` | Dupliquer règle de prévention des intrusions |
| PUT | `/api/guard/jails/{key}` | `guard:write` | Modifier règle de prévention des intrusions |
| DELETE | `/api/guard/jails/{key}` | `guard:write` | Supprimer règle de prévention des intrusions |
| PUT | `/api/guard/jails/{key}/enable` | `guard:write` | Activer ou désactiver règle de prévention des intrusions |
| PUT | `/api/guard/jails-order` | `guard:write` | Réordonner règle de prévention des intrusions |
| PUT | `/api/guard/jails-enable` | `guard:write` | Activer ou désactiver en lot : règle de prévention des intrusions |
| POST | `/api/guard/jails-delete` | `guard:write` | Supprimer en lot : règle de prévention des intrusions |
| PUT | `/api/guard/jails-group` | `guard:write` | Définir le groupe de plusieurs éléments : règle de prévention des intrusions |
| GET | `/api/guard/presets` | `guard:read` | Modèles de règles pour les services courants |
| POST | `/api/guard/jails/test` | `guard:write` | Tester une règle de journal avec des exemples |
| GET | `/api/guard/status` | `guard:read` | État de la synchronisation du pare-feu et environnement |
| GET | `/api/guard/settings` | `guard:read` | Paramètres globaux |
| PUT | `/api/guard/settings` | `guard:write` | Modifier les paramètres globaux |
| GET | `/api/guard/bans` | `guard:read` | IP actuellement bannies |
| POST | `/api/guard/bans` | `guard:write` | Bloquer manuellement une IP ou un réseau (seconds : 0 utilise la durée par défaut, -1 signifie permanent) |
| DELETE | `/api/guard/bans` | `guard:write` | Lever un bannissement (le body est {"key": adresse}) |
| GET | `/api/guard/firewall/rules` | `guard:read` | Règles écrites par Gately dans le pare-feu du système (texte) |

## Port knocking

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/knock/logs` | `knock:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/knock/logs/sources` | `knock:read` | Lister toutes les sources des journaux du module |
| GET | `/api/knock/logs/export` | `knock:read` | Exporter les journaux du module |
| GET | `/api/knock/logs/context` | `knock:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/knock/logs/stats` | `knock:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/knock/logs/debug` | `knock:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/knock/logs/debug` | `knock:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/knock/logs/debug` | `knock:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/knock/logs` | `knock:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/knock/rules` | `knock:read` | Lister Règles de port knocking |
| POST | `/api/knock/rules` | `knock:write` | Ajouter Règles de port knocking |
| POST | `/api/knock/rules/{key}/copy` | `knock:write` | Dupliquer Règles de port knocking |
| PUT | `/api/knock/rules/{key}` | `knock:write` | Modifier Règles de port knocking |
| DELETE | `/api/knock/rules/{key}` | `knock:write` | Supprimer Règles de port knocking |
| PUT | `/api/knock/rules/{key}/enable` | `knock:write` | Activer ou désactiver Règles de port knocking |
| PUT | `/api/knock/rules-order` | `knock:write` | Réordonner Règles de port knocking |
| PUT | `/api/knock/rules-enable` | `knock:write` | Activer ou désactiver en lot : Règles de port knocking |
| POST | `/api/knock/rules-delete` | `knock:write` | Supprimer en lot : Règles de port knocking |
| PUT | `/api/knock/rules-group` | `knock:write` | Définir le groupe de plusieurs éléments : Règles de port knocking |
| GET | `/api/knock/rules/{key}/secrets` | `knock:write` | Afficher les secrets en clair |
| GET | `/api/knock/settings` | `knock:read` | Paramètres globaux |
| PUT | `/api/knock/settings` | `knock:write` | Modifier les paramètres globaux |
| GET | `/api/knock/status` | `knock:read` | Écoute, état du blocage par pare-feu et autorisations actuellement valides |
| DELETE | `/api/knock/grants` | `knock:write` | Révoquer une autorisation (body est {"addr": adresse, "rule": clé de la règle} ; laissez rule vide pour révoquer toutes les autorisations de cette adresse ; écrivez l'adresse d'une autorisation de réseau sous la forme adresse/longueur du préfixe) |
| GET | `/api/knock/firewall/rules` | `knock:read` | Règles de blocage écrites par Gately dans le pare-feu du système (texte) |

## Wake-on-LAN

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/wol/logs` | `wol:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/wol/logs/sources` | `wol:read` | Lister toutes les sources des journaux du module |
| GET | `/api/wol/logs/export` | `wol:read` | Exporter les journaux du module |
| GET | `/api/wol/logs/context` | `wol:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/wol/logs/stats` | `wol:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/wol/logs/debug` | `wol:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/wol/logs/debug` | `wol:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/wol/logs/debug` | `wol:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/wol/logs` | `wol:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/wol/devices` | `wol:read` | Lister Réveiller l'appareil |
| POST | `/api/wol/devices` | `wol:write,webterminal:write` | Ajouter Réveiller l'appareil |
| POST | `/api/wol/devices/{key}/copy` | `wol:write,webterminal:write` | Dupliquer Réveiller l'appareil |
| PUT | `/api/wol/devices/{key}` | `wol:write,webterminal:write` | Modifier Réveiller l'appareil |
| DELETE | `/api/wol/devices/{key}` | `wol:write` | Supprimer Réveiller l'appareil |
| PUT | `/api/wol/devices/{key}/enable` | `wol:write` | Activer ou désactiver Réveiller l'appareil |
| PUT | `/api/wol/devices-order` | `wol:write` | Réordonner Réveiller l'appareil |
| PUT | `/api/wol/devices-enable` | `wol:write` | Activer ou désactiver en lot : Réveiller l'appareil |
| POST | `/api/wol/devices-delete` | `wol:write` | Supprimer en lot : Réveiller l'appareil |
| PUT | `/api/wol/devices-group` | `wol:write` | Définir le groupe de plusieurs éléments : Réveiller l'appareil |
| GET | `/api/wol/devices/{key}/secrets` | `wol:write` | Afficher les secrets en clair |
| POST | `/api/wol/devices/{key}/wake` | `wol:write` | Envoyer un paquet magique de réveil à l'appareil |
| POST | `/api/wol/devices/{key}/shutdown` | `wol:write,webterminal:write` | Arrêt à distance (la méthode par agent permet aussi le redémarrage et la mise en veille) |
| GET | `/api/wol/agents` | `wol:read` | Informations de connexion des agents, indexées par la key de l'appareil |
| POST | `/api/wol/devices/{key}/agent-token` | `wol:write` | Régénérer le jeton de l'agent ; les agents connectés seront déconnectés immédiatement |
| GET | `/api/wol/agent-script/{name}` | `wol:read` | Télécharger le script de l'agent (gately-agent.sh ou gately-agent.ps1) |
| GET | `/api/wol/agent-scripts` | `wol:read` | SHA-256 des scripts de l'agent, par nom de fichier ; les commandes d'installation l'utilisent pour vérifier le script téléchargé |
| GET | `/api/wol/status` | `wol:read` | Consulter l'état en ligne des appareils |
| GET | `/api/wol/ssh-targets` | `wol:read,webterminal:read` | Lister les connexions SSH utilisables pour l’arrêt à distance |
| GET | `/api/wol/bemfa` | `wol:read` | Réglages et état de connexion Bemfa |
| GET | `/api/wol/bemfa/secrets` | `wol:write` | Afficher la clé privée Bemfa |
| PUT | `/api/wol/bemfa` | `wol:write` | Modifier les réglages Bemfa |
| POST | `/api/wol/public/agent/poll` | Sans connexion | Interrogation longue des commandes par l'agent Wake-on-LAN |
| POST | `/api/wol/public/agent/ack` | Sans connexion | L'agent Wake-on-LAN confirme une commande ou en signale le résultat |
| GET | `/api/wol/public/agent/{name}` | Sans connexion | Télécharger un script de l'agent Wake-on-LAN |
| POST | `/api/wol/public/agent/{name}` | Sans connexion | Télécharger un script de l'agent Wake-on-LAN |

## Terminal Web

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/webterminal/logs` | `webterminal:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/webterminal/logs/sources` | `webterminal:read` | Lister toutes les sources des journaux du module |
| GET | `/api/webterminal/logs/export` | `webterminal:read` | Exporter les journaux du module |
| GET | `/api/webterminal/logs/context` | `webterminal:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/webterminal/logs/stats` | `webterminal:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/webterminal/logs/debug` | `webterminal:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/webterminal/logs/debug` | `webterminal:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/webterminal/logs/debug` | `webterminal:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/webterminal/logs` | `webterminal:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/webterminal/connections` | `webterminal:read` | Lister Connexion de terminal |
| POST | `/api/webterminal/connections` | `webterminal:write` | Ajouter Connexion de terminal |
| POST | `/api/webterminal/connections/{key}/copy` | `webterminal:write` | Dupliquer Connexion de terminal |
| PUT | `/api/webterminal/connections/{key}` | `webterminal:write` | Modifier Connexion de terminal |
| DELETE | `/api/webterminal/connections/{key}` | `webterminal:write` | Supprimer Connexion de terminal |
| PUT | `/api/webterminal/connections/{key}/enable` | `webterminal:write` | Activer ou désactiver Connexion de terminal |
| PUT | `/api/webterminal/connections-order` | `webterminal:write` | Réordonner Connexion de terminal |
| PUT | `/api/webterminal/connections-enable` | `webterminal:write` | Activer ou désactiver en lot : Connexion de terminal |
| POST | `/api/webterminal/connections-delete` | `webterminal:write` | Supprimer en lot : Connexion de terminal |
| PUT | `/api/webterminal/connections-group` | `webterminal:write` | Définir le groupe de plusieurs éléments : Connexion de terminal |
| GET | `/api/webterminal/connections/{key}/secrets` | `webterminal:write` | Afficher les secrets en clair |
| DELETE | `/api/webterminal/connections/{key}/hostkey` | `webterminal:write` | Effacer la clé d'hôte enregistrée |
| POST | `/api/webterminal/connections/{key}/test` | `webterminal:write` | Tester une connexion enregistrée |
| POST | `/api/webterminal/connections/test` | `webterminal:write` | Tester des paramètres de connexion temporaires |
| PUT | `/api/webterminal/connections/{key}/quickaccess` | `webterminal:write` | Accès rapide pour définir la connexion |
| GET | `/api/webterminal/credentials` | `webterminal:read` | Lister Préréglage d'identifiants du terminal |
| POST | `/api/webterminal/credentials` | `webterminal:write` | Ajouter Préréglage d'identifiants du terminal |
| POST | `/api/webterminal/credentials/{key}/copy` | `webterminal:write` | Dupliquer Préréglage d'identifiants du terminal |
| PUT | `/api/webterminal/credentials/{key}` | `webterminal:write` | Modifier Préréglage d'identifiants du terminal |
| DELETE | `/api/webterminal/credentials/{key}` | `webterminal:write` | Supprimer Préréglage d'identifiants du terminal |
| PUT | `/api/webterminal/credentials/{key}/enable` | `webterminal:write` | Activer ou désactiver Préréglage d'identifiants du terminal |
| PUT | `/api/webterminal/credentials-order` | `webterminal:write` | Réordonner Préréglage d'identifiants du terminal |
| PUT | `/api/webterminal/credentials-enable` | `webterminal:write` | Activer ou désactiver en lot : Préréglage d'identifiants du terminal |
| POST | `/api/webterminal/credentials-delete` | `webterminal:write` | Supprimer en lot : Préréglage d'identifiants du terminal |
| GET | `/api/webterminal/credentials/{key}/secrets` | `webterminal:write` | Afficher les secrets en clair |
| GET | `/api/webterminal/connections/{key}/ws` | `webterminal:write` | Ouvrir une session de terminal (WebSocket) |
| GET | `/api/webterminal/sessions/{id}/ws` | `webterminal:write` | Se rattacher à une session de terminal existante (WebSocket) |
| GET | `/api/webterminal/sessions` | `webterminal:read` | Lister les sessions de terminal |
| GET | `/api/webterminal/sessions/{id}` | `webterminal:read` | Consulter les détails d'une session de terminal |
| PUT | `/api/webterminal/sessions/{id}/remark` | `webterminal:write` | Modifier la note d'une session de terminal |
| GET | `/api/webterminal/sessions/{id}/stats` | `webterminal:read` | Consulter les statistiques des sessions de terminal |
| DELETE | `/api/webterminal/sessions/{id}` | `webterminal:write` | Fermer la session de terminal |
| GET | `/api/webterminal/security` | Session connectée uniquement | Consulter l'état des paramètres de sécurité du terminal |
| POST | `/api/webterminal/security/agreement` | Session connectée uniquement | Accepter le contrat d'utilisation du terminal |
| POST | `/api/webterminal/security/2fa/setup` | Session connectée uniquement | Générer une clé d'authentification à deux facteurs du terminal |
| POST | `/api/webterminal/security/2fa/enable` | Session connectée uniquement | Activer l'authentification à deux facteurs du terminal |
| POST | `/api/webterminal/security/2fa/disable` | Session connectée uniquement | Désactiver l'authentification à deux facteurs du terminal |
| POST | `/api/webterminal/security/verify2fa` | Session connectée uniquement | Vérifier le code d'authentification à deux facteurs du terminal |
| GET | `/api/webterminal/security/check2fa` | Session connectée uniquement | Vérifier si l'authentification à deux facteurs du terminal est validée |
| GET | `/api/webterminal/sftp/{key}/list` | `webterminal:write` | Lister le répertoire distant |
| GET | `/api/webterminal/sftp/{key}/read` | `webterminal:write` | Lire un fichier distant |
| POST | `/api/webterminal/sftp/{key}/write` | `webterminal:write` | Écrire un fichier distant |
| POST | `/api/webterminal/sftp/{key}/upload` | `webterminal:write` | Téléverser un fichier vers l'hôte distant |
| POST | `/api/webterminal/sftp/{key}/mkdir` | `webterminal:write` | Créer un répertoire distant |
| POST | `/api/webterminal/sftp/{key}/touch` | `webterminal:write` | Créer un fichier vide distant |
| POST | `/api/webterminal/sftp/{key}/rename` | `webterminal:write` | Renommer ou déplacer un fichier distant |
| POST | `/api/webterminal/sftp/{key}/copy` | `webterminal:write` | Copier un fichier distant |
| POST | `/api/webterminal/sftp/{key}/chmod` | `webterminal:write` | Modifier les permissions d'un fichier distant |
| DELETE | `/api/webterminal/sftp/{key}/remove` | `webterminal:write` | Supprimer un fichier distant |
| POST | `/api/webterminal/sftp/{key}/compress` | `webterminal:write` | Compresser des fichiers sur l'hôte distant |
| POST | `/api/webterminal/sftp/{key}/decompress` | `webterminal:write` | Décompresser des fichiers sur l'hôte distant |
| GET | `/api/webterminal/sftp/{key}/preview-archive` | `webterminal:write` | Prévisualiser le contenu d'une archive distante |
| GET | `/api/webterminal/settings` | `webterminal:read` | Lire les paramètres du terminal Web |
| PUT | `/api/webterminal/settings` | `webterminal:write` | Enregistrer les paramètres du terminal Web |
| GET | `/api/webterminal/shells` | `webterminal:read` | Lister les shells disponibles sur cette machine |
| GET | `/api/webterminal/globalshortcuts` | `webterminal:read` | Lire les commandes rapides globales |
| PUT | `/api/webterminal/globalshortcuts` | `webterminal:write` | Enregistrer les commandes rapides globales |
| GET | `/api/webterminal/splitlayout` | `webterminal:read` | Lire la disposition en écran partagé |
| PUT | `/api/webterminal/splitlayout` | `webterminal:write` | Enregistrer la disposition en écran partagé |
| DELETE | `/api/webterminal/splitlayout` | `webterminal:write` | Effacer la disposition en écran partagé |

## Tâche planifiée

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/cron/logs` | `cron:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/cron/logs/sources` | `cron:read` | Lister toutes les sources des journaux du module |
| GET | `/api/cron/logs/export` | `cron:read` | Exporter les journaux du module |
| GET | `/api/cron/logs/context` | `cron:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/cron/logs/stats` | `cron:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/cron/logs/debug` | `cron:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/cron/logs/debug` | `cron:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/cron/logs/debug` | `cron:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/cron/logs` | `cron:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/cron/tasks` | `cron:read` | Lister Tâche planifiée |
| POST | `/api/cron/tasks` | `cron:write` | Ajouter Tâche planifiée |
| POST | `/api/cron/tasks/{key}/copy` | `cron:write` | Dupliquer Tâche planifiée |
| PUT | `/api/cron/tasks/{key}` | `cron:write` | Modifier Tâche planifiée |
| DELETE | `/api/cron/tasks/{key}` | `cron:write` | Supprimer Tâche planifiée |
| PUT | `/api/cron/tasks/{key}/enable` | `cron:write` | Activer ou désactiver Tâche planifiée |
| PUT | `/api/cron/tasks-order` | `cron:write` | Réordonner Tâche planifiée |
| PUT | `/api/cron/tasks-enable` | `cron:write` | Activer ou désactiver en lot : Tâche planifiée |
| POST | `/api/cron/tasks-delete` | `cron:write` | Supprimer en lot : Tâche planifiée |
| PUT | `/api/cron/tasks-group` | `cron:write` | Définir le groupe de plusieurs éléments : Tâche planifiée |
| POST | `/api/cron/tasks/{key}/run` | `cron:write` | Exécuter immédiatement une tâche planifiée |
| POST | `/api/cron/test` | Session connectée uniquement | Exécute une fois à titre de test une tâche (éventuellement non enregistrée), sans historique ni nouvelle tentative ; renvoie les valeurs des variables et la requête et la réponse ou la sortie de la commande |
| POST | `/api/cron/parse` | `cron:write` | Analyser et prévisualiser une expression Cron |

## Gestion Docker

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/docker/logs` | `docker:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/docker/logs/sources` | `docker:read` | Lister toutes les sources des journaux du module |
| GET | `/api/docker/logs/export` | `docker:read` | Exporter les journaux du module |
| GET | `/api/docker/logs/context` | `docker:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/docker/logs/stats` | `docker:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/docker/logs/debug` | `docker:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/docker/logs/debug` | `docker:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/docker/logs/debug` | `docker:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/docker/logs` | `docker:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/docker/tasks` | `docker:read` | Lister les tâches d'arrière-plan |
| GET | `/api/docker/tasks/{id}` | `docker:read` | Consulter la progression et la sortie d'une tâche d'arrière-plan |
| POST | `/api/docker/tasks/{id}/cancel` | `docker:write` | Annuler une tâche d'arrière-plan en cours |
| DELETE | `/api/docker/tasks` | `docker:write` | Nettoyer les tâches d'arrière-plan terminées |
| GET | `/api/docker/images` | `docker:read` | Lister les images |
| POST | `/api/docker/images/pull` | `docker:write` | Télécharger une image |
| POST | `/api/docker/images/push` | `docker:write` | Pousser une image |
| POST | `/api/docker/images/search` | `docker:write` | Rechercher des images |
| POST | `/api/docker/images/load` | `docker:write` | Importer un fichier d'image |
| POST | `/api/docker/images/build` | `docker:write` | Construire une image |
| GET | `/api/docker/images/{id}` | `docker:read` | Consulter les détails d'une image |
| POST | `/api/docker/images/{id}/tag` | `docker:write` | Étiqueter l'image |
| DELETE | `/api/docker/images/{id}` | `docker:write` | Supprimer une image |
| GET | `/api/docker/images/{id}/export` | `docker:write` | Exporter une image |
| GET | `/api/docker/networks` | `docker:read` | Lister les réseaux |
| POST | `/api/docker/networks` | `docker:write` | Créer un réseau |
| DELETE | `/api/docker/networks/{id}` | `docker:write` | Supprimer un réseau |
| POST | `/api/docker/networks/{id}/connect` | `docker:write` | Connecter le conteneur à un réseau |
| POST | `/api/docker/networks/{id}/disconnect` | `docker:write` | Déconnecter le conteneur d'un réseau |
| GET | `/api/docker/volumes` | `docker:read` | Lister les volumes |
| POST | `/api/docker/volumes` | `docker:write` | Créer un volume |
| DELETE | `/api/docker/volumes/{name}` | `docker:write` | Supprimer un volume |
| GET | `/api/docker/volumes/{name}/export` | `docker:write` | Exporter un volume |
| POST | `/api/docker/volumes/{name}/import` | `docker:write` | Importer des données dans un volume |
| GET | `/api/docker/compose/projects` | `docker:read` | Lister les projets Compose |
| POST | `/api/docker/compose/projects` | `docker:write` | Créer un projet Compose |
| POST | `/api/docker/compose/{project}/up` | `docker:write` | Démarrer un projet Compose |
| POST | `/api/docker/compose/{project}/pull` | `docker:write` | Télécharger les images d'un projet Compose |
| POST | `/api/docker/compose/{project}/{action}` | `docker:write` | Exécuter une action sur un projet Compose |
| GET | `/api/docker/compose/{project}/config` | `docker:write` | Lire le fichier de configuration Compose |
| PUT | `/api/docker/compose/{project}/config` | `docker:write` | Enregistrer le fichier de configuration Compose |
| GET | `/api/docker/compose/{project}/logs` | `docker:read` | Consulter les journaux d'un projet Compose |
| DELETE | `/api/docker/compose/{project}` | `docker:write` | Supprimer un projet Compose |
| GET | `/api/docker/info` | `docker:read` | Consulter les informations du moteur Docker |
| GET | `/api/docker/disk-usage` | `docker:read` | Consulter l'espace disque utilisé par Docker |
| POST | `/api/docker/prune` | `docker:write` | Nettoyer les ressources Docker inutiles |
| GET | `/api/docker/settings` | `docker:read` | Lire les paramètres du module Docker |
| PUT | `/api/docker/settings` | `docker:write` | Enregistrer les paramètres du module Docker |
| GET | `/api/docker/settings/secrets` | `docker:write` | Afficher en clair les mots de passe des registres (clés `registry:<adresse du registre>`) |
| GET | `/api/docker/containers` | `docker:read` | Lister les conteneurs |
| POST | `/api/docker/containers` | `docker:write` | Créer un conteneur |
| POST | `/api/docker/containers/check-all` | `docker:write` | Vérifier les mises à jour de toutes les images de conteneurs |
| POST | `/api/docker/containers/upgrade-batch` | `docker:write` | Mettre à niveau des conteneurs en masse |
| POST | `/api/docker/images/upgrade-check` | `docker:write` | Vérifier si une image a une nouvelle version |
| GET | `/api/docker/containers/{id}` | `docker:read` | Consulter les détails d'un conteneur |
| GET | `/api/docker/containers/{id}/secrets` | `docker:write` | Afficher en clair les variables d'environnement et la commande de démarrage d'un conteneur |
| DELETE | `/api/docker/containers/{id}` | `docker:write` | Supprimer un conteneur |
| POST | `/api/docker/containers/{id}/edit` | `docker:write` | Modifier la configuration du conteneur et le recréer |
| POST | `/api/docker/containers/{id}/rename` | `docker:write` | Renommer un conteneur |
| POST | `/api/docker/containers/{id}/commit` | `docker:write` | Valider le conteneur comme image |
| POST | `/api/docker/containers/{id}/check` | `docker:write` | Vérifier si l'image d'un conteneur a une mise à jour |
| POST | `/api/docker/containers/{id}/upgrade` | `docker:write` | Mettre à niveau l'image du conteneur et le recréer |
| POST | `/api/docker/containers/{id}/{action}` | `docker:write` | Exécuter une action sur un conteneur |
| GET | `/api/docker/containers/{id}/logs` | `docker:read` | Consulter les journaux d'un conteneur |
| GET | `/api/docker/containers/{id}/stats` | `docker:read` | Consulter l'utilisation des ressources d'un conteneur |
| GET | `/api/docker/containers/{id}/processes` | `docker:read` | Consulter les processus d'un conteneur |
| GET | `/api/docker/containers/{id}/files/list` | `docker:write` | Lister le répertoire dans le conteneur |
| GET | `/api/docker/containers/{id}/files/read` | `docker:write` | Lire un fichier dans le conteneur |
| GET | `/api/docker/containers/{id}/files/download` | `docker:write` | Télécharger un fichier du conteneur |
| POST | `/api/docker/containers/{id}/files/write` | `docker:write` | Écrire un fichier dans le conteneur |
| POST | `/api/docker/containers/{id}/files/mkdir` | `docker:write` | Créer un répertoire dans le conteneur |
| POST | `/api/docker/containers/{id}/files/rename` | `docker:write` | Renommer un fichier dans le conteneur |
| POST | `/api/docker/containers/{id}/files/upload` | `docker:write` | Téléverser un fichier vers le conteneur |
| DELETE | `/api/docker/containers/{id}/files` | `docker:write` | Supprimer un fichier dans le conteneur |
| GET | `/api/docker/containers/{id}/exec` | `docker:write` | Ouvrir un terminal dans le conteneur (WebSocket) |

## Service WebDAV

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/webdav/logs` | `webdav:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/webdav/logs/sources` | `webdav:read` | Lister toutes les sources des journaux du module |
| GET | `/api/webdav/logs/export` | `webdav:read` | Exporter les journaux du module |
| GET | `/api/webdav/logs/context` | `webdav:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/webdav/logs/stats` | `webdav:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/webdav/logs/debug` | `webdav:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/webdav/logs/debug` | `webdav:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/webdav/logs/debug` | `webdav:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/webdav/logs` | `webdav:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/webdav/settings` | `webdav:read` | Lire les paramètres WebDAV |
| GET | `/api/webdav/settings/secrets` | `webdav:write` | Afficher en clair les mots de passe des utilisateurs locaux |
| GET | `/api/webdav/shared-users` | `webdav:read` | Lire les utilisateurs partagés des services de fichiers (ancien point d’accès) |
| PUT | `/api/webdav/shared-users` | `webdav:write,ftp:write,smb:write` | Enregistrer les utilisateurs partagés des services de fichiers (ancien point d’accès) |
| PUT | `/api/webdav/settings` | `webdav:write` | Enregistrer les paramètres WebDAV |

## Service FTP

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/ftp/logs` | `ftp:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/ftp/logs/sources` | `ftp:read` | Lister toutes les sources des journaux du module |
| GET | `/api/ftp/logs/export` | `ftp:read` | Exporter les journaux du module |
| GET | `/api/ftp/logs/context` | `ftp:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/ftp/logs/stats` | `ftp:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/ftp/logs/debug` | `ftp:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/ftp/logs/debug` | `ftp:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/ftp/logs/debug` | `ftp:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/ftp/logs` | `ftp:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/ftp/settings` | `ftp:read` | Lire les paramètres FTP |
| GET | `/api/ftp/settings/secrets` | `ftp:write` | Afficher en clair les mots de passe des utilisateurs locaux |
| GET | `/api/ftp/shared-users` | `ftp:read` | Lire les utilisateurs partagés des services de fichiers (ancien point d’accès) |
| PUT | `/api/ftp/shared-users` | `webdav:write,ftp:write,smb:write` | Enregistrer les utilisateurs partagés des services de fichiers (ancien point d’accès) |
| PUT | `/api/ftp/settings` | `ftp:write` | Enregistrer les paramètres FTP |

## Service SMB

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/smb/logs` | `smb:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/smb/logs/sources` | `smb:read` | Lister toutes les sources des journaux du module |
| GET | `/api/smb/logs/export` | `smb:read` | Exporter les journaux du module |
| GET | `/api/smb/logs/context` | `smb:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/smb/logs/stats` | `smb:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/smb/logs/debug` | `smb:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/smb/logs/debug` | `smb:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/smb/logs/debug` | `smb:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/smb/logs` | `smb:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/smb/settings` | `smb:read` | Lire les paramètres SMB |
| GET | `/api/smb/settings/secrets` | `smb:write` | Afficher en clair les mots de passe des utilisateurs locaux |
| GET | `/api/smb/shared-users` | `smb:read` | Lire les utilisateurs partagés des services de fichiers (ancien point d’accès) |
| PUT | `/api/smb/shared-users` | `webdav:write,ftp:write,smb:write` | Enregistrer les utilisateurs partagés des services de fichiers (ancien point d’accès) |
| PUT | `/api/smb/settings` | `smb:write` | Enregistrer les paramètres SMB |

## File Browser

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/filebrowser/logs` | `filebrowser:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/filebrowser/logs/sources` | `filebrowser:read` | Lister toutes les sources des journaux du module |
| GET | `/api/filebrowser/logs/export` | `filebrowser:read` | Exporter les journaux du module |
| GET | `/api/filebrowser/logs/context` | `filebrowser:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/filebrowser/logs/stats` | `filebrowser:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/filebrowser/logs/debug` | `filebrowser:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/filebrowser/logs/debug` | `filebrowser:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/filebrowser/logs/debug` | `filebrowser:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/filebrowser/logs` | `filebrowser:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/filebrowser/instances` | `filebrowser:read` | Lister Instance File Browser |
| POST | `/api/filebrowser/instances` | `filebrowser:write` | Ajouter Instance File Browser |
| POST | `/api/filebrowser/instances/{key}/copy` | `filebrowser:write` | Dupliquer Instance File Browser |
| PUT | `/api/filebrowser/instances/{key}` | `filebrowser:write` | Modifier Instance File Browser |
| DELETE | `/api/filebrowser/instances/{key}` | `filebrowser:write` | Supprimer Instance File Browser |
| PUT | `/api/filebrowser/instances/{key}/enable` | `filebrowser:write` | Activer ou désactiver Instance File Browser |
| PUT | `/api/filebrowser/instances-order` | `filebrowser:write` | Réordonner Instance File Browser |
| PUT | `/api/filebrowser/instances-enable` | `filebrowser:write` | Activer ou désactiver en lot : Instance File Browser |
| POST | `/api/filebrowser/instances-delete` | `filebrowser:write` | Supprimer en lot : Instance File Browser |
| PUT | `/api/filebrowser/instances-group` | `filebrowser:write` | Définir le groupe de plusieurs éléments : Instance File Browser |
| GET | `/api/filebrowser/instances/{key}/secrets` | `filebrowser:write` | Afficher les secrets en clair |
| POST | `/api/filebrowser/instances/{key}/restart` | `filebrowser:write` | Redémarrer une instance File Browser |
| GET | `/api/filebrowser/settings` | `filebrowser:read` | Lire les paramètres du programme File Browser |
| PUT | `/api/filebrowser/settings` | `filebrowser:write` | Enregistrer les paramètres du programme File Browser |
| GET | `/api/filebrowser/install` | `filebrowser:read` | Voir les informations d'installation et la progression d'un programme géré |
| POST | `/api/filebrowser/install` | `filebrowser:write` | Installer ou mettre à jour en ligne un programme géré |
| POST | `/api/filebrowser/install/check` | `filebrowser:write` | Vérifier les mises à jour d'un programme géré |
| POST | `/api/filebrowser/install/rollback` | `filebrowser:write` | Revenir à une version précédente conservée |
| DELETE | `/api/filebrowser/install` | `filebrowser:write` | Désinstaller un programme géré |
| DELETE | `/api/filebrowser/install/backups/{id}` | `filebrowser:write` | Supprimer une version précédente conservée |
| POST | `/api/filebrowser/reset` | `filebrowser:write` | Rétablir les paramètres par défaut du module |

## Montages de stockage

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/storage/logs` | `storage:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/storage/logs/sources` | `storage:read` | Lister toutes les sources des journaux du module |
| GET | `/api/storage/logs/export` | `storage:read` | Exporter les journaux du module |
| GET | `/api/storage/logs/context` | `storage:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/storage/logs/stats` | `storage:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/storage/logs/debug` | `storage:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/storage/logs/debug` | `storage:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/storage/logs/debug` | `storage:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/storage/logs` | `storage:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/storage/mounts` | `storage:read` | Lister Montages de stockage |
| POST | `/api/storage/mounts` | `storage:write` | Ajouter Montages de stockage |
| POST | `/api/storage/mounts/{key}/copy` | `storage:write` | Dupliquer Montages de stockage |
| PUT | `/api/storage/mounts/{key}` | `storage:write` | Modifier Montages de stockage |
| DELETE | `/api/storage/mounts/{key}` | `storage:write` | Supprimer Montages de stockage |
| PUT | `/api/storage/mounts/{key}/enable` | `storage:write` | Activer ou désactiver Montages de stockage |
| PUT | `/api/storage/mounts-order` | `storage:write` | Réordonner Montages de stockage |
| PUT | `/api/storage/mounts-enable` | `storage:write` | Activer ou désactiver en lot : Montages de stockage |
| POST | `/api/storage/mounts-delete` | `storage:write` | Supprimer en lot : Montages de stockage |
| PUT | `/api/storage/mounts-group` | `storage:write` | Définir le groupe de plusieurs éléments : Montages de stockage |
| GET | `/api/storage/mounts/{key}/secrets` | `storage:write` | Afficher les secrets en clair |
| GET | `/api/storage/files/{key}/list` | `storage:write` | Lister le répertoire de stockage |
| GET | `/api/storage/files/{key}/download` | `storage:write` | Télécharger un fichier du stockage |
| POST | `/api/storage/files/{key}/upload` | `storage:write` | Téléverser un fichier vers le stockage |
| POST | `/api/storage/files/{key}/mkdir` | `storage:write` | Créer un répertoire de stockage |
| POST | `/api/storage/files/{key}/rename` | `storage:write` | Renommer ou déplacer un fichier de stockage |
| DELETE | `/api/storage/files/{key}` | `storage:write` | Supprimer un fichier du stockage |

## Montage rclone

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/rclone/logs` | `rclone:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/rclone/logs/sources` | `rclone:read` | Lister toutes les sources des journaux du module |
| GET | `/api/rclone/logs/export` | `rclone:read` | Exporter les journaux du module |
| GET | `/api/rclone/logs/context` | `rclone:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/rclone/logs/stats` | `rclone:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/rclone/logs/debug` | `rclone:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/rclone/logs/debug` | `rclone:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/rclone/logs/debug` | `rclone:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/rclone/logs` | `rclone:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/rclone/mounts` | `rclone:read` | Lister Entrée |
| POST | `/api/rclone/mounts` | `rclone:write` | Ajouter Entrée |
| POST | `/api/rclone/mounts/{key}/copy` | `rclone:write` | Dupliquer Entrée |
| PUT | `/api/rclone/mounts/{key}` | `rclone:write` | Modifier Entrée |
| DELETE | `/api/rclone/mounts/{key}` | `rclone:write` | Supprimer Entrée |
| PUT | `/api/rclone/mounts/{key}/enable` | `rclone:write` | Activer ou désactiver Entrée |
| PUT | `/api/rclone/mounts-order` | `rclone:write` | Réordonner Entrée |
| PUT | `/api/rclone/mounts-enable` | `rclone:write` | Activer ou désactiver en lot : Entrée |
| POST | `/api/rclone/mounts-delete` | `rclone:write` | Supprimer en lot : Entrée |
| PUT | `/api/rclone/mounts-group` | `rclone:write` | Définir le groupe de plusieurs éléments : Entrée |
| GET | `/api/rclone/mounts/{key}/secrets` | `rclone:write` | Afficher les secrets en clair |
| POST | `/api/rclone/mounts/{key}/restart` | `rclone:write` | Redémarrer un point de montage rclone |
| GET | `/api/rclone/settings` | `rclone:read` | Lire les paramètres du programme rclone |
| PUT | `/api/rclone/settings` | `rclone:write` | Enregistrer les paramètres du programme rclone |
| GET | `/api/rclone/install` | `rclone:read` | Voir les informations d'installation et la progression d'un programme géré |
| POST | `/api/rclone/install` | `rclone:write` | Installer ou mettre à jour en ligne un programme géré |
| POST | `/api/rclone/install/check` | `rclone:write` | Vérifier les mises à jour d'un programme géré |
| POST | `/api/rclone/install/rollback` | `rclone:write` | Revenir à une version précédente conservée |
| DELETE | `/api/rclone/install` | `rclone:write` | Désinstaller un programme géré |
| DELETE | `/api/rclone/install/backups/{id}` | `rclone:write` | Supprimer une version précédente conservée |
| POST | `/api/rclone/reset` | `rclone:write` | Rétablir les paramètres par défaut du module |

## Centre de notifications

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/notify/logs` | `notify:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/notify/logs/sources` | `notify:read` | Lister toutes les sources des journaux du module |
| GET | `/api/notify/logs/export` | `notify:read` | Exporter les journaux du module |
| GET | `/api/notify/logs/context` | `notify:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/notify/logs/stats` | `notify:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/notify/logs/debug` | `notify:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/notify/logs/debug` | `notify:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/notify/logs/debug` | `notify:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/notify/logs` | `notify:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/notify/channels` | `notify:read` | Lister Canaux de notification |
| POST | `/api/notify/channels` | `notify:write` | Ajouter Canaux de notification |
| POST | `/api/notify/channels/{key}/copy` | `notify:write` | Dupliquer Canaux de notification |
| PUT | `/api/notify/channels/{key}` | `notify:write` | Modifier Canaux de notification |
| DELETE | `/api/notify/channels/{key}` | `notify:write` | Supprimer Canaux de notification |
| PUT | `/api/notify/channels/{key}/enable` | `notify:write` | Activer ou désactiver Canaux de notification |
| PUT | `/api/notify/channels-order` | `notify:write` | Réordonner Canaux de notification |
| PUT | `/api/notify/channels-enable` | `notify:write` | Activer ou désactiver en lot : Canaux de notification |
| POST | `/api/notify/channels-delete` | `notify:write` | Supprimer en lot : Canaux de notification |
| PUT | `/api/notify/channels-group` | `notify:write` | Définir le groupe de plusieurs éléments : Canaux de notification |
| GET | `/api/notify/channels/{key}/secrets` | `notify:write` | Afficher les secrets en clair |
| GET | `/api/notify/rules` | `notify:read` | Lister Règles de notification |
| POST | `/api/notify/rules` | `notify:write` | Ajouter Règles de notification |
| POST | `/api/notify/rules/{key}/copy` | `notify:write` | Dupliquer Règles de notification |
| PUT | `/api/notify/rules/{key}` | `notify:write` | Modifier Règles de notification |
| DELETE | `/api/notify/rules/{key}` | `notify:write` | Supprimer Règles de notification |
| PUT | `/api/notify/rules/{key}/enable` | `notify:write` | Activer ou désactiver Règles de notification |
| PUT | `/api/notify/rules-order` | `notify:write` | Réordonner Règles de notification |
| PUT | `/api/notify/rules-enable` | `notify:write` | Activer ou désactiver en lot : Règles de notification |
| POST | `/api/notify/rules-delete` | `notify:write` | Supprimer en lot : Règles de notification |
| PUT | `/api/notify/rules-group` | `notify:write` | Définir le groupe de plusieurs éléments : Règles de notification |
| GET | `/api/notify/settings` | `notify:read` | Lire les paramètres de notification |
| PUT | `/api/notify/settings` | `notify:write` | Enregistrer les paramètres de notification |
| GET | `/api/notify/event-types` | `notify:read` | Types d'événements auxquels s'abonner |
| GET | `/api/notify/history` | `notify:read` | Dernières livraisons |
| POST | `/api/notify/channels/{key}/test` | Session connectée uniquement | Envoyer une notification de test au canal |
| POST | `/api/notify/channels/test-webhook` | Session connectée uniquement | Envoie une notification de test avec la configuration (éventuellement non enregistrée) d'un canal webhook ; renvoie les valeurs des variables, la requête générée et la réponse |
| GET | `/api/notify/pending` | `notify:read` | Notifications en attente |
| DELETE | `/api/notify/pending` | `notify:write` | Vider les notifications en attente |

## ntfy

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/ntfy/logs` | `ntfy:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/ntfy/logs/sources` | `ntfy:read` | Lister toutes les sources des journaux du module |
| GET | `/api/ntfy/logs/export` | `ntfy:read` | Exporter les journaux du module |
| GET | `/api/ntfy/logs/context` | `ntfy:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/ntfy/logs/stats` | `ntfy:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/ntfy/logs/debug` | `ntfy:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/ntfy/logs/debug` | `ntfy:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/ntfy/logs/debug` | `ntfy:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/ntfy/logs` | `ntfy:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/ntfy/server` | `ntfy:read` | Lire la configuration et l'état du serveur ntfy |
| PUT | `/api/ntfy/server` | `ntfy:write` | Enregistrer la configuration du serveur ntfy et le démarrer ou l'arrêter selon le cas |
| GET | `/api/ntfy/server/secrets` | `ntfy:write` | Afficher en clair le mot de passe administrateur et le jeton d'accès |
| POST | `/api/ntfy/restart` | `ntfy:write` | Redémarrer le serveur ntfy |
| GET | `/api/ntfy/settings` | `ntfy:read` | Lire les réglages du programme ntfy |
| PUT | `/api/ntfy/settings` | `ntfy:write` | Enregistrer les réglages du programme ntfy |
| GET | `/api/ntfy/install` | `ntfy:read` | Voir les informations d'installation et la progression d'un programme géré |
| POST | `/api/ntfy/install` | `ntfy:write` | Installer ou mettre à jour en ligne un programme géré |
| POST | `/api/ntfy/install/check` | `ntfy:write` | Vérifier les mises à jour d'un programme géré |
| POST | `/api/ntfy/install/rollback` | `ntfy:write` | Revenir à une version précédente conservée |
| DELETE | `/api/ntfy/install` | `ntfy:write` | Désinstaller un programme géré |
| DELETE | `/api/ntfy/install/backups/{id}` | `ntfy:write` | Supprimer une version précédente conservée |
| POST | `/api/ntfy/reset` | `ntfy:write` | Rétablir les paramètres par défaut du module |

## Performances

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/perf/logs` | `perf:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/perf/logs/sources` | `perf:read` | Lister toutes les sources des journaux du module |
| GET | `/api/perf/logs/export` | `perf:read` | Exporter les journaux du module |
| GET | `/api/perf/logs/context` | `perf:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/perf/logs/stats` | `perf:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/perf/logs/debug` | `perf:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/perf/logs/debug` | `perf:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/perf/logs/debug` | `perf:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/perf/logs` | `perf:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/perf/rules` | `perf:read` | Lister Règles d'alerte de performances |
| POST | `/api/perf/rules` | `perf:write` | Ajouter Règles d'alerte de performances |
| POST | `/api/perf/rules/{key}/copy` | `perf:write` | Dupliquer Règles d'alerte de performances |
| PUT | `/api/perf/rules/{key}` | `perf:write` | Modifier Règles d'alerte de performances |
| DELETE | `/api/perf/rules/{key}` | `perf:write` | Supprimer Règles d'alerte de performances |
| PUT | `/api/perf/rules/{key}/enable` | `perf:write` | Activer ou désactiver Règles d'alerte de performances |
| PUT | `/api/perf/rules-order` | `perf:write` | Réordonner Règles d'alerte de performances |
| PUT | `/api/perf/rules-enable` | `perf:write` | Activer ou désactiver en lot : Règles d'alerte de performances |
| POST | `/api/perf/rules-delete` | `perf:write` | Supprimer en lot : Règles d'alerte de performances |
| PUT | `/api/perf/rules-group` | `perf:write` | Définir le groupe de plusieurs éléments : Règles d'alerte de performances |
| GET | `/api/perf/metrics` | `perf:read` | Métriques disponibles pour les alertes |
| GET | `/api/perf/overview` | `perf:read` | Historique de l'hôte et du processus (?range=60s|1h|24h) |
| GET | `/api/perf/sites` | `perf:read` | Métriques de chaque site sur environ les 60 dernières secondes |
| GET | `/api/perf/alerts` | `perf:read` | Alertes en cours (en attente et déclenchées) |
| GET | `/api/perf/processes` | `perf:read` | Processus gérés (frpc, tailscaled, etc.) avec leur consommation de ressources actuelle et des 60 dernières secondes environ |

## Surveillance de disponibilité

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/uptime/logs` | `uptime:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/uptime/logs/sources` | `uptime:read` | Lister toutes les sources des journaux du module |
| GET | `/api/uptime/logs/export` | `uptime:read` | Exporter les journaux du module |
| GET | `/api/uptime/logs/context` | `uptime:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/uptime/logs/stats` | `uptime:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/uptime/logs/debug` | `uptime:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/uptime/logs/debug` | `uptime:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/uptime/logs/debug` | `uptime:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/uptime/logs` | `uptime:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/uptime/monitors` | `uptime:read` | Lister Cibles de la surveillance de disponibilité |
| POST | `/api/uptime/monitors` | Session connectée uniquement | Ajouter Cibles de la surveillance de disponibilité |
| POST | `/api/uptime/monitors/{key}/copy` | Session connectée uniquement | Dupliquer Cibles de la surveillance de disponibilité |
| PUT | `/api/uptime/monitors/{key}` | `uptime:write` | Modifier Cibles de la surveillance de disponibilité |
| DELETE | `/api/uptime/monitors/{key}` | `uptime:write` | Supprimer Cibles de la surveillance de disponibilité |
| PUT | `/api/uptime/monitors/{key}/enable` | `uptime:write` | Activer ou désactiver Cibles de la surveillance de disponibilité |
| PUT | `/api/uptime/monitors-order` | `uptime:write` | Réordonner Cibles de la surveillance de disponibilité |
| PUT | `/api/uptime/monitors-enable` | `uptime:write` | Activer ou désactiver en lot : Cibles de la surveillance de disponibilité |
| POST | `/api/uptime/monitors-delete` | `uptime:write` | Supprimer en lot : Cibles de la surveillance de disponibilité |
| PUT | `/api/uptime/monitors-group` | `uptime:write` | Définir le groupe de plusieurs éléments : Cibles de la surveillance de disponibilité |
| GET | `/api/uptime/windows` | `uptime:read` | Lister Fenêtre de maintenance |
| POST | `/api/uptime/windows` | `uptime:write` | Ajouter Fenêtre de maintenance |
| POST | `/api/uptime/windows/{key}/copy` | `uptime:write` | Dupliquer Fenêtre de maintenance |
| PUT | `/api/uptime/windows/{key}` | `uptime:write` | Modifier Fenêtre de maintenance |
| DELETE | `/api/uptime/windows/{key}` | `uptime:write` | Supprimer Fenêtre de maintenance |
| PUT | `/api/uptime/windows/{key}/enable` | `uptime:write` | Activer ou désactiver Fenêtre de maintenance |
| PUT | `/api/uptime/windows-order` | `uptime:write` | Réordonner Fenêtre de maintenance |
| PUT | `/api/uptime/windows-enable` | `uptime:write` | Activer ou désactiver en lot : Fenêtre de maintenance |
| POST | `/api/uptime/windows-delete` | `uptime:write` | Supprimer en lot : Fenêtre de maintenance |
| GET | `/api/uptime/settings` | `uptime:read` | Lire les paramètres de la surveillance de disponibilité |
| PUT | `/api/uptime/settings` | `uptime:write` | Enregistrer les paramètres de la surveillance de disponibilité |
| GET | `/api/uptime/status` | `uptime:read` | État global de la surveillance de disponibilité |
| GET | `/api/uptime/monitors/{key}/samples` | `uptime:read` | Enregistrements d'échantillons de la surveillance |
| POST | `/api/uptime/monitors/{key}/check` | `uptime:write` | Vérifier maintenant |
| GET | `/api/uptime/incidents` | `uptime:read` | Enregistrements récents des pannes et rétablissements |
| POST | `/api/uptime/test` | `uptime:write` | Tester une fois avec la configuration non enregistrée |

## Diagnostic réseau

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/nettools/logs` | `nettools:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/nettools/logs/sources` | `nettools:read` | Lister toutes les sources des journaux du module |
| GET | `/api/nettools/logs/export` | `nettools:read` | Exporter les journaux du module |
| GET | `/api/nettools/logs/context` | `nettools:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/nettools/logs/stats` | `nettools:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/nettools/logs/debug` | `nettools:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/nettools/logs/debug` | `nettools:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/nettools/logs/debug` | `nettools:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/nettools/logs` | `nettools:write` | Vider les journaux d'exécution d'un module |
| POST | `/api/nettools/run` | `nettools:write` | Exécuter un outil de diagnostic et renvoyer la tâche (tool : ping / traceroute / tcp / dns / speed / scan) |
| GET | `/api/nettools/tasks` | `nettools:read` | Dernières tâches de diagnostic |
| GET | `/api/nettools/tasks/{id}` | `nettools:read` | Détails et sortie de la tâche |
| DELETE | `/api/nettools/tasks/{id}` | `nettools:write` | Annuler une tâche en cours ou supprimer une tâche terminée |
| GET | `/api/nettools/settings` | `nettools:read` | Paramètres de diagnostic |
| PUT | `/api/nettools/settings` | `nettools:write` | Modifier la liste des sondages interdits |
| GET | `/api/nettools/networks` | `nettools:read` | Segments de réseau locaux utilisables pour l'analyse du réseau local |

## Sauvegarde de configuration

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/backup/logs` | `backup:read` | Consulter les journaux d'exécution d'un module |
| GET | `/api/backup/logs/sources` | `backup:read` | Lister toutes les sources des journaux du module |
| GET | `/api/backup/logs/export` | `backup:read` | Exporter les journaux du module |
| GET | `/api/backup/logs/context` | `backup:read` | Consulter le contexte d'une entrée de journal de module |
| GET | `/api/backup/logs/stats` | `backup:read` | Aperçu des anomalies des journaux du module |
| GET | `/api/backup/logs/debug` | `backup:read` | Consulter l'état du débogage temporaire des journaux du module |
| POST | `/api/backup/logs/debug` | `backup:write` | Activer temporairement le niveau de débogage des journaux du module |
| DELETE | `/api/backup/logs/debug` | `backup:write` | Terminer le débogage temporaire des journaux du module |
| DELETE | `/api/backup/logs` | `backup:write` | Vider les journaux d'exécution d'un module |
| GET | `/api/backup/targets` | `backup:read` | Lister Destination de sauvegarde |
| POST | `/api/backup/targets` | `backup:write` | Ajouter Destination de sauvegarde |
| POST | `/api/backup/targets/{key}/copy` | `backup:write` | Dupliquer Destination de sauvegarde |
| PUT | `/api/backup/targets/{key}` | `backup:write` | Modifier Destination de sauvegarde |
| DELETE | `/api/backup/targets/{key}` | `backup:write` | Supprimer Destination de sauvegarde |
| PUT | `/api/backup/targets/{key}/enable` | `backup:write` | Activer ou désactiver Destination de sauvegarde |
| PUT | `/api/backup/targets-order` | `backup:write` | Réordonner Destination de sauvegarde |
| PUT | `/api/backup/targets-enable` | `backup:write` | Activer ou désactiver en lot : Destination de sauvegarde |
| POST | `/api/backup/targets-delete` | `backup:write` | Supprimer en lot : Destination de sauvegarde |
| GET | `/api/backup/settings` | `backup:read` | Paramètres de sauvegarde |
| PUT | `/api/backup/settings` | `backup:write` | Modifier les paramètres de sauvegarde (un espace réservé pour la phrase secrète la laisse inchangée) |
| GET | `/api/backup/secrets` | Session connectée uniquement | Afficher les secrets en clair |
| POST | `/api/backup/run` | `backup:write` | Lancer une sauvegarde immédiatement |
| GET | `/api/backup/status` | `backup:read` | Résultat de la dernière sauvegarde et heure de la prochaine exécution |
| GET | `/api/backup/mounts` | `backup:read` | Points de montage de stockage utilisables comme destinations de sauvegarde |
| GET | `/api/backup/mail-channels` | `backup:read` | Canaux e-mail utilisables comme destination de sauvegarde (centre de notifications) |
| GET | `/api/backup/local` | Session connectée uniquement | Liste des fichiers de sauvegarde locaux |
| GET | `/api/backup/local/{name}` | Session connectée uniquement | Télécharger un fichier de sauvegarde local |

## Identifiants des fournisseurs DNS

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/dnscreds/credentials` | `dnscreds:read` | Lister les identifiants des fournisseurs DNS |
| POST | `/api/dnscreds/credentials` | `dnscreds:write` | Ajouter Identifiants des fournisseurs DNS |
| POST | `/api/dnscreds/credentials/{key}/copy` | `dnscreds:write` | Dupliquer Identifiants des fournisseurs DNS |
| PUT | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | Modifier un identifiant de fournisseur DNS |
| DELETE | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | Supprimer un identifiant de fournisseur DNS |
| PUT | `/api/dnscreds/credentials/{key}/enable` | `dnscreds:write` | Activer ou désactiver Identifiants des fournisseurs DNS |
| PUT | `/api/dnscreds/credentials-order` | `dnscreds:write` | Réordonner Identifiants des fournisseurs DNS |
| PUT | `/api/dnscreds/credentials-enable` | `dnscreds:write` | Activer ou désactiver en lot : Identifiants des fournisseurs DNS |
| POST | `/api/dnscreds/credentials-delete` | `dnscreds:write` | Supprimer en lot : Identifiants des fournisseurs DNS |
| GET | `/api/dnscreds/credentials/{key}/secrets` | `dnscreds:write` | Afficher les secrets en clair |
| GET | `/api/dnscreds/providers` | `dnscreds:read` | Lister les fournisseurs DNS |

## Utilisateurs partagés des services de fichiers

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/fileusers` | `fileusers:read` | Lire les utilisateurs partagés des services de fichiers |
| PUT | `/api/fileusers` | `fileusers:write` | Enregistrer les utilisateurs partagés des services de fichiers |
| GET | `/api/fileusers/secrets` | `fileusers:write` | Afficher en clair les mots de passe des utilisateurs partagés |

## Système

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/health` | Sans connexion | Contrôle de santé |
| GET | `/api/session` | Tout jeton valide | Consulter l'identité authentifiée actuelle |
| GET | `/api/status` | `status:read` | Consulter l'état du système et des modules |
| PUT | `/api/system/server-name` | Session connectée uniquement | Définir le nom du serveur |
| GET | `/api/system/security` | `system:read` | Consulter le score de sécurité de l'interface d'administration |
| PUT | `/api/system/security/ack` | Session connectée uniquement | Ignorer ou rétablir les rappels de renforcement |
| GET | `/api/logs` | `logs:read` | Consulter les journaux système |
| GET | `/api/logs/sources` | `logs:read` | Lister toutes les sources des journaux système |
| GET | `/api/logs/export` | `logs:read` | Exporter les journaux système |
| GET | `/api/logs/context` | `logs:read` | Consulter le contexte d'une entrée de journal système |
| GET | `/api/logs/multi` | `logs:read` | Interroger les journaux d'exécution entre modules |
| GET | `/api/logs/multi/export` | `logs:read` | Exporter les journaux d'exécution de plusieurs modules |
| GET | `/api/logs/stats` | `logs:read` | Aperçu des anomalies des journaux système |
| GET | `/api/logs/storage` | `logs:read` | Consulter l'état de stockage des journaux d'exécution |
| GET | `/api/logs/debug` | `logs:read` | Consulter l'état du débogage temporaire des journaux système |
| POST | `/api/logs/debug` | `logs:write` | Activer temporairement le niveau de débogage des journaux système |
| DELETE | `/api/logs/debug` | `logs:write` | Terminer le débogage temporaire des journaux système |
| POST | `/api/logs/redact` | `logs:read` | Masquer les données sensibles d'extraits de journal |
| GET | `/api/logs/timeline` | `logs:read` | Consulter la chronologie des incidents |
| GET | `/api/logs/timeline/objects` | `logs:read` | Lister les objets sélectionnables pour la chronologie des incidents |
| GET | `/api/instances` | `instances:read` | Lire les favoris d'instances |
| PUT | `/api/instances` | `instances:write` | Enregistrer les favoris d'instances |
| GET | `/api/instances/status` | `instances:read` | Résumer l'état des instances associées |
| PUT | `/api/instances/{key}/binding` | Session connectée uniquement | Associer une instance avec un jeton en lecture seule |
| DELETE | `/api/instances/{key}/binding` | Session connectée uniquement | Dissocier une instance |
| GET | `/api/system/settings` | Session connectée uniquement | Lire les paramètres globaux |
| PUT | `/api/system/settings` | Session connectée uniquement | Enregistrer les paramètres globaux |
| GET | `/api/system/settings/secrets` | Session connectée uniquement | Afficher en clair les Client Secret de la connexion tierce |
| POST | `/api/system/settings/syslog-test` | Session connectée uniquement | Envoyer un journal de test syslog |
| GET | `/api/system/info` | `status:read` | Consulter les informations système |
| GET | `/api/system/storage` | `system:read` | Afficher l'utilisation du stockage |
| GET | `/api/system/nettraffic` | `status:read` | Consulter les statistiques de trafic des interfaces |
| DELETE | `/api/system/nettraffic` | Session connectée uniquement | Vider les statistiques de trafic des interfaces |
| GET | `/api/system/update` | `status:read` | Rechercher les nouvelles versions et les avis de sécurité |
| GET | `/api/system/update/state` | `status:read` | Afficher le résultat de la dernière vérification des mises à jour |
| POST | `/api/system/upgrade` | Session connectée uniquement | Mettre à niveau en ligne vers la dernière version |
| GET | `/api/system/upgrade/status` | Session connectée uniquement | Voir la progression de la mise à niveau en ligne |
| POST | `/api/system/upgrade/cancel` | Session connectée uniquement | Annuler la mise à niveau en ligne |
| POST | `/api/system/upgrade/upload` | Session connectée uniquement | Mettre à niveau avec un paquet téléversé |
| GET | `/api/system/backup` | Session connectée uniquement | Télécharger la sauvegarde de configuration |
| GET | `/api/system/diagnostics` | Session connectée uniquement | Exporter le paquet de diagnostic anonymisé |
| GET | `/api/audit` | Session connectée uniquement | Consulter le journal d'audit |
| GET | `/api/metrics` | `metrics:read` | Métriques Prometheus globales |
| GET | `/api/history` | Session connectée uniquement | Lister les versions de l'historique de configuration |
| GET | `/api/history/{name}/{id}/diff` | Session connectée uniquement | Comparer une version de l'historique avec la configuration actuelle |
| GET | `/api/history/{name}/{id}/changes` | Session connectée uniquement | Changements au niveau des objets d'un retour à une version antérieure |
| POST | `/api/history/{name}/{id}/restore` | Session connectée uniquement | Restaurer une configuration à une version de l'historique |
| POST | `/api/system/restore` | Session connectée uniquement | Restaurer la configuration depuis une sauvegarde |
| POST | `/api/system/restore/check` | Session connectée uniquement | Pré-vérification de la restauration |
| POST | `/api/system/restart` | Session connectée uniquement | Redémarrer Gately |
| GET | `/api/system/confirm` | Session connectée uniquement | Voir la modification de configuration en attente |
| GET | `/api/system/confirm/connect` | Session connectée uniquement | Confirmer la modification de configuration |
| POST | `/api/system/confirm/rollback` | Session connectée uniquement | Annuler maintenant la modification de configuration en attente |
| POST | `/api/system/changeset/begin` | Session connectée uniquement | Démarrer une série de modifications |
| POST | `/api/system/changeset/check` | Session connectée uniquement | Vérifier que la série de modifications peut s’appliquer |
| POST | `/api/system/changeset/apply` | Session connectée uniquement | Appliquer la série de modifications |
| POST | `/api/system/changeset/discard` | Session connectée uniquement | Abandonner la série de modifications |
| GET | `/api/system/access-path` | Session connectée uniquement | Voir le chemin d’accès actuel |
| GET | `/api/system/refs/{kind}/{key}` | Session connectée uniquement | Voir les références et l'impact des modifications d'un objet |
| POST | `/api/system/access-path/check` | Session connectée uniquement | Vérifier si une modification touche le chemin d’accès actuel |
| POST | `/api/system/selfcheck` | Session connectée uniquement | Autodiagnostic du réseau et de la configuration |
| PUT | `/api/system/selfcheck/ignore` | Session connectée uniquement | Ignorer ou rétablir un élément de l’auto-diagnostic |
| GET | `/api/system/public-ip` | `status:read` | Voir les adresses IP publiques |
| POST | `/api/system/public-ip` | Session connectée uniquement | Interroger les adresses IP publiques |
| GET | `/api/system/onboarding` | Session connectée uniquement | État de la prise en main du premier démarrage |
| POST | `/api/system/onboarding/dismiss` | Session connectée uniquement | Terminer ou fermer la prise en main du premier démarrage |
| POST | `/api/system/onboarding/scenes` | Session connectée uniquement | Enregistrer les usages choisis |
| POST | `/api/system/onboarding/done` | Session connectée uniquement | Marquer un élément de Bien démarrer comme fait |
| POST | `/api/system/probe` | Session connectée uniquement | Tester si une adresse de backend est joignable |
| GET | `/api/geoip/lookup` | Tout jeton valide | Rechercher la localisation d'adresses IP |
| GET | `/api/openapi.json` | Tout jeton valide | Obtenir la description OpenAPI de cette API |

## Import de configuration

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| POST | `/api/import/lucky` | `import:write` | Importer la configuration Lucky |

## Jeton API

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| GET | `/api/tokens` | Session connectée uniquement | Lister les jetons API |
| GET | `/api/tokens/scopes` | Session connectée uniquement | Lister les domaines de permission attribuables |
| POST | `/api/tokens` | Session connectée uniquement | Créer un jeton API |
| PUT | `/api/tokens/order` | Session connectée uniquement | Réordonner les jetons d'API |
| PUT | `/api/tokens/group` | Session connectée uniquement | Définir le groupe de plusieurs jetons d'API |
| PUT | `/api/tokens/{id}` | Session connectée uniquement | Modifier le nom, le groupe, les permissions, l'expiration et l'état d'un jeton d'API |
| POST | `/api/tokens/{id}/regenerate` | Session connectée uniquement | Régénérer le jeton en clair |
| DELETE | `/api/tokens/{id}` | Session connectée uniquement | Supprimer un jeton API |

## Compte

| Méthode | Chemin | Permission requise | Description |
| --- | --- | --- | --- |
| PUT | `/api/account` | Session connectée uniquement | Modifier le nom d'utilisateur et le mot de passe de l'administrateur |
| POST | `/api/account/sessions/revoke` | Session connectée uniquement | Se déconnecter de tous les appareils |
| PUT | `/api/account/ui-language` | Session connectée uniquement | Enregistrer la langue de la console d'administration |
| GET | `/api/account/ui-theme` | Session connectée uniquement | Lire les préférences de thème de l’interface d’administration |
| PUT | `/api/account/ui-theme` | Session connectée uniquement | Enregistrer les préférences de thème de l’interface d’administration |
| POST | `/api/account/password-check` | Session connectée uniquement | Vérifier à l'avance la robustesse du mot de passe |
| GET | `/api/account/password-login` | Session connectée uniquement | Consulter si la connexion par mot de passe est désactivée |
| PUT | `/api/account/password-login` | Session connectée uniquement | Désactiver ou réactiver la connexion par mot de passe de l'administrateur |
| GET | `/api/account/passkeys` | Session connectée uniquement | Lister les Passkeys enregistrées |
| POST | `/api/account/passkeys/begin` | Session connectée uniquement | Commencer l'enregistrement d'une Passkey |
| POST | `/api/account/passkeys` | Session connectée uniquement | Terminer l'enregistrement de la Passkey |
| DELETE | `/api/account/passkeys/{id}` | Session connectée uniquement | Supprimer une Passkey |
| GET | `/api/account/users` | Session connectée uniquement | Lister les comptes en lecture seule |
| POST | `/api/account/users` | Session connectée uniquement | Créer un compte en lecture seule |
| PUT | `/api/account/users/{name}` | Session connectée uniquement | Réinitialiser le mot de passe d'un compte en lecture seule |
| DELETE | `/api/account/users/{name}` | Session connectée uniquement | Supprimer un compte en lecture seule |
| GET | `/api/account/totp` | Session connectée uniquement | Consulter l'état de l'authentification à deux facteurs |
| POST | `/api/account/totp/setup` | Session connectée uniquement | Générer une clé d'authentification à deux facteurs |
| POST | `/api/account/totp/enable` | Session connectée uniquement | Activer l'authentification à deux facteurs |
| POST | `/api/account/totp/disable` | Session connectée uniquement | Désactiver l'authentification à deux facteurs |

## Structures de données

### app.healthResp

| Champ | Type |
| --- | --- |
| `status` | string |

### backup.LocalFile

| Champ | Type |
| --- | --- |
| `modTime` | Heure (RFC 3339) |
| `name` | string |
| `size` | integer |

### backup.Result

| Champ | Type |
| --- | --- |
| `error` | string |
| `file` | string |
| `ok` | boolean |
| `pruned` | integer |
| `target` | string |

### backup.Settings

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### backup.Status

| Champ | Type |
| --- | --- |
| `lastRun` | Heure (RFC 3339) |
| `manual` | boolean |
| `nextRun` | Heure (RFC 3339) |
| `results` | Tableau de `backup.Result` |
| `running` | boolean |

### backup.Target

| Champ | Type |
| --- | --- |
| `channel` | string |
| `dir` | string |
| `enable` | boolean |
| `key` | string |
| `kind` | string |
| `mount` | string |
| `name` | string |

### backup.settingsView

| Champ | Type |
| --- | --- |
| `effectiveName` | string |
| `enable` | boolean |
| `hasPassword` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### banlist.Entry

| Champ | Type |
| --- | --- |
| `count` | integer |
| `created` | Heure (RFC 3339) |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | Heure (RFC 3339) |

### cloudflared.Tunnel

| Champ | Type |
| --- | --- |
| `apiToken` | string |
| `edgeIpVersion` | string |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mode` | string |
| `name` | string |
| `protocol` | string |
| `remark` | string |
| `service` | string |
| `token` | string |

### cron.Task

| Champ | Type |
| --- | --- |
| `command` | string |
| `enable` | boolean |
| `group` | string |
| `http` | `webhook.Config` |
| `key` | string |
| `logOutput` | string |
| `muteFail` | boolean |
| `name` | string |
| `remark` | string |
| `retries` | integer |
| `retryInterval` | integer |
| `spec` | string |
| `type` | string |

### crud.batchDeleteRequest

| Champ | Type |
| --- | --- |
| `keys` | Tableau de string |

### crud.batchEnableRequest

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `keys` | Tableau de string |

### crud.enableRequest

| Champ | Type |
| --- | --- |
| `enable` | boolean |

### crud.groupRequest

| Champ | Type |
| --- | --- |
| `group` | string |
| `keys` | Tableau de string |

### crud.orderRequest

| Champ | Type |
| --- | --- |
| `keys` | Tableau de string |

### ddns.Record

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `line` | string |
| `proxied` | boolean |
| `remark` | string |
| `sub` | string |
| `ttl` | integer |
| `type` | string |
| `value` | string |
| `zone` | string |

### ddns.RemoteDeleteResult

| Champ | Type |
| --- | --- |
| `deleted` | integer |
| `domain` | string |
| `error` | string |
| `key` | string |
| `type` | string |

### ddns.Task

| Champ | Type |
| --- | --- |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `forceInterval` | integer |
| `group` | string |
| `httpTimeout` | integer |
| `interval` | integer |
| `ipv4` | `ipsource.Source` |
| `ipv6` | `ipsource.Source` |
| `key` | string |
| `name` | string |
| `provider` | string |
| `records` | Tableau de `ddns.Record` |
| `remark` | string |
| `webhook` | `webhook.Config` |

### ddns.recordLayout

| Champ | Type |
| --- | --- |
| `group` | string |
| `key` | string |

### ddns.recordsLayoutRequest

| Champ | Type |
| --- | --- |
| `records` | Tableau de `ddns.recordLayout` |

### ddns.remoteDeleteRequest

| Champ | Type |
| --- | --- |
| `records` | Tableau de string |
| `task` | `ddns.Task` |

### dnscreds.Credential

| Champ | Type |
| --- | --- |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `provider` | string |
| `remark` | string |

### dnsprovider.Credentials

| Champ | Type |
| --- | --- |
| `extra` | Table de correspondance de string |
| `id` | string |
| `secret` | string |

### dnsprovider.Field

| Champ | Type |
| --- | --- |
| `key` | string |
| `label` | string |
| `multiline` | boolean |
| `options` | Tableau de `dnsprovider.Option` |
| `placeholder` | string |
| `required` | boolean |

### dnsprovider.Meta

| Champ | Type |
| --- | --- |
| `docUrl` | string |
| `extra` | Tableau de `dnsprovider.Field` |
| `idLabel` | string |
| `name` | string |
| `secretLabel` | string |
| `supportsAcme` | boolean |
| `supportsDelete` | boolean |
| `supportsLine` | boolean |
| `supportsProxied` | boolean |
| `supportsRemark` | boolean |
| `title` | string |

### dnsprovider.Option

| Champ | Type |
| --- | --- |
| `label` | string |
| `value` | string |

### easytier.Instance

| Champ | Type |
| --- | --- |
| `autoFirewall` | boolean |
| `devName` | string |
| `dhcp` | boolean |
| `enable` | boolean |
| `enableExitNode` | boolean |
| `env` | string |
| `exitNodes` | string |
| `extraArgs` | string |
| `group` | string |
| `hostname` | string |
| `ipv4` | string |
| `kcpProxy` | boolean |
| `key` | string |
| `latencyFirst` | boolean |
| `listeners` | string |
| `name` | string |
| `networkName` | string |
| `networkSecret` | string |
| `noTun` | boolean |
| `peers` | string |
| `portForwards` | string |
| `proxyNetworks` | string |
| `quicProxy` | boolean |
| `remark` | string |

### easytier.PeerView

| Champ | Type |
| --- | --- |
| `cost` | string |
| `direct` | boolean |
| `ip` | string |
| `latencyMs` | number |
| `loss` | string |
| `name` | string |
| `nat` | string |
| `rx` | string |
| `tunnel` | string |
| `tx` | string |
| `version` | string |

### easytier.SelfView

| Champ | Type |
| --- | --- |
| `ip` | string |
| `listeners` | Tableau de string |
| `name` | string |
| `nat` | string |
| `publicIps` | Tableau de string |

### easytier.Settings

| Champ | Type |
| --- | --- |
| `corePath` | string |
| `installProxy` | string |

### easytier.SettingsView

| Champ | Type |
| --- | --- |
| `core` | string |
| `settings` | `easytier.Settings` |

### easytier.StatusView

| Champ | Type |
| --- | --- |
| `cli` | string |
| `core` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `name` | string |
| `peers` | Tableau de `easytier.PeerView` |
| `peersDirect` | integer |
| `self` | `easytier.SelfView` |
| `status` | string |
| `version` | string |

### events.TypeInfo

| Champ | Type |
| --- | --- |
| `level` | string |
| `name` | string |
| `type` | string |

### filebrowser.Instance

| Champ | Type |
| --- | --- |
| `accessUrls` | Tableau de string |
| `adminPassword` | string |
| `adminUser` | string |
| `authMethod` | string |
| `baseUrl` | string |
| `disableWebDav` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `listenIp` | string |
| `locale` | string |
| `name` | string |
| `port` | integer |
| `proxyHeader` | string |
| `remark` | string |
| `sources` | Tableau de `filebrowser.Source` |
| `tokenHours` | integer |
| `trustProxyHeaders` | boolean |

### filebrowser.Source

| Champ | Type |
| --- | --- |
| `name` | string |
| `path` | string |
| `readOnly` | boolean |

### frp.BinaryView

| Champ | Type |
| --- | --- |
| `binary` | string |
| `error` | string |
| `version` | string |

### frp.Client

| Champ | Type |
| --- | --- |
| `access` | `frp.ClientAccess` |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `name` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientAccess

| Champ | Type |
| --- | --- |
| `httpPort` | integer |
| `httpScheme` | string |
| `httpsPort` | integer |
| `subdomainHost` | string |

### frp.ClientProxyStatus

| Champ | Type |
| --- | --- |
| `err` | string |
| `localAddr` | string |
| `name` | string |
| `plugin` | string |
| `remoteAddr` | string |
| `status` | string |
| `type` | string |

### frp.ClientSettings

| Champ | Type |
| --- | --- |
| `extraConfig` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientStatus

| Champ | Type |
| --- | --- |
| `error` | string |
| `proxies` | Tableau de `frp.ClientProxyStatus` |
| `running` | boolean |

### frp.ConnSource

| Champ | Type |
| --- | --- |
| `count` | integer |
| `first` | Heure (RFC 3339) |
| `ip` | string |
| `last` | Heure (RFC 3339) |

### frp.ImportRequest

| Champ | Type |
| --- | --- |
| `apply` | boolean |
| `content` | string |
| `name` | string |
| `proxyMode` | string |
| `role` | string |
| `target` | string |

### frp.ImportResponse

| Champ | Type |
| --- | --- |
| `added` | integer |
| `applied` | boolean |
| `client` | `frp.ClientSettings` |
| `key` | string |
| `proxies` | Tableau de `frp.Proxy` |
| `role` | string |
| `server` | `frp.ServerSettings` |
| `warnings` | Tableau de string |

### frp.Proxy

| Champ | Type |
| --- | --- |
| `client` | string |
| `customDomains` | Tableau de string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `localIp` | string |
| `localPort` | integer |
| `name` | string |
| `remark` | string |
| `remotePort` | integer |
| `secretKey` | string |
| `subdomain` | string |
| `type` | string |
| `useCompression` | boolean |
| `useEncryption` | boolean |

### frp.ProxyConnStats

| Champ | Type |
| --- | --- |
| `last` | Heure (RFC 3339) |
| `lastMinute` | integer |
| `minutes` | Tableau de integer |
| `recent` | integer |
| `sources` | Tableau de `frp.ConnSource` |
| `total` | integer |

### frp.Server

| Champ | Type |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `ipDenyList` | Tableau de string |
| `ipDenySets` | Tableau de string |
| `ipList` | Tableau de string |
| `ipMode` | string |
| `ipSets` | Tableau de string |
| `kcpBindPort` | integer |
| `key` | string |
| `name` | string |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerClientStatus

| Champ | Type |
| --- | --- |
| `clientId` | string |
| `clientIp` | string |
| `disconnectedAt` | integer |
| `firstConnectedAt` | integer |
| `hostname` | string |
| `lastConnectedAt` | integer |
| `online` | boolean |
| `runId` | string |
| `user` | string |
| `version` | string |

### frp.ServerProxyStatus

| Champ | Type |
| --- | --- |
| `clientVersion` | string |
| `conns` | `frp.ProxyConnStats` |
| `curConns` | integer |
| `domains` | Tableau de string |
| `lastCloseTime` | string |
| `lastStartTime` | string |
| `name` | string |
| `remotePort` | integer |
| `status` | string |
| `todayTrafficIn` | integer |
| `todayTrafficOut` | integer |
| `type` | string |
| `user` | string |

### frp.ServerSettings

| Champ | Type |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `extraConfig` | string |
| `ipDenyList` | Tableau de string |
| `ipDenySets` | Tableau de string |
| `ipList` | Tableau de string |
| `ipMode` | string |
| `ipSets` | Tableau de string |
| `kcpBindPort` | integer |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerStatus

| Champ | Type |
| --- | --- |
| `clientList` | Tableau de `frp.ServerClientStatus` |
| `clients` | integer |
| `clientsSupported` | boolean |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `proxyList` | Tableau de `frp.ServerProxyStatus` |
| `running` | boolean |
| `timelineStart` | integer |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.ServerSummary

| Champ | Type |
| --- | --- |
| `clients` | integer |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `running` | boolean |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.Settings

| Champ | Type |
| --- | --- |
| `frpcPath` | string |
| `frpsPath` | string |

### frp.SettingsView

| Champ | Type |
| --- | --- |
| `frpc` | `frp.BinaryView` |
| `frps` | `frp.BinaryView` |
| `settings` | `frp.Settings` |

### frp.StatusView

| Champ | Type |
| --- | --- |
| `clients` | Table de correspondance de `frp.ClientStatus` |
| `servers` | Table de correspondance de `frp.ServerSummary` |

### geoip.ASNResult

| Champ | Type |
| --- | --- |
| `number` | integer |
| `org` | string |

### geoip.Info

| Champ | Type |
| --- | --- |
| `buildTime` | Heure (RFC 3339) |
| `city` | boolean |
| `loaded` | boolean |
| `size` | integer |
| `type` | string |

### guard.AllowHostStatus

| Champ | Type |
| --- | --- |
| `addresses` | Tableau de string |
| `error` | string |
| `host` | string |
| `updatedAt` | Heure (RFC 3339) |

### guard.BanView

| Champ | Type |
| --- | --- |
| `count` | integer |
| `created` | Heure (RFC 3339) |
| `jail` | string |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | Heure (RFC 3339) |

### guard.FirewallStatus

| Champ | Type |
| --- | --- |
| `active` | boolean |
| `backend` | string |
| `checkedAt` | Heure (RFC 3339) |
| `dropped` | Table de correspondance de integer |
| `enabled` | boolean |
| `error` | string |
| `hits` | Table de correspondance de integer |
| `openPorts` | integer |
| `reason` | string |
| `redirect` | boolean |
| `trapPorts` | string |
| `trapSkipped` | Tableau de integer |
| `version` | string |

### guard.Jail

| Champ | Type |
| --- | --- |
| `anyStatus` | boolean |
| `banTime` | integer |
| `enable` | boolean |
| `filter` | string |
| `findTime` | integer |
| `group` | string |
| `ignore` | string |
| `key` | string |
| `maxRetry` | integer |
| `name` | string |
| `observe` | boolean |
| `preset` | string |
| `remark` | string |
| `source` | string |
| `target` | string |
| `unknownHost` | boolean |

### guard.Platform

| Champ | Type |
| --- | --- |
| `docker` | boolean |
| `inDocker` | boolean |
| `journal` | boolean |
| `os` | string |

### guard.ScanSettings

| Champ | Type |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `excludePorts` | string |
| `ipv6Strict` | boolean |
| `threshold` | integer |

### guard.Settings

| Champ | Type |
| --- | --- |
| `banSeconds` | integer |
| `firewall` | boolean |
| `ignoreList` | Tableau de string |
| `ignorePrivate` | boolean |
| `increment` | boolean |
| `maxBanSeconds` | integer |
| `scan` | `guard.ScanSettings` |
| `trap` | `guard.TrapSettings` |

### guard.Status

| Champ | Type |
| --- | --- |
| `allowHosts` | Tableau de `guard.AllowHostStatus` |
| `bans` | integer |
| `firewall` | `guard.FirewallStatus` |
| `platform` | `guard.Platform` |
| `userTrapPorts` | Tableau de integer |

### guard.TestResult

| Champ | Type |
| --- | --- |
| `host` | string |
| `ignored` | boolean |
| `kind` | string |
| `line` | string |
| `matched` | boolean |

### guard.TrapSettings

| Champ | Type |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `ports` | string |

### guard.banRequest

| Champ | Type |
| --- | --- |
| `key` | string |
| `reason` | string |
| `seconds` | integer |

### guard.testRequest

| Champ | Type |
| --- | --- |
| `filter` | string |
| `ignore` | string |
| `lines` | string |
| `source` | string |
| `target` | string |

### hooktest.Result

| Champ | Type |
| --- | --- |
| `missingStunRules` | Tableau de string |
| `script` | `script.Trial` |
| `vars` | Tableau de `hooktest.Var` |
| `webhook` | `webhook.Trial` |

### hooktest.Var

| Champ | Type |
| --- | --- |
| `name` | string |
| `sample` | boolean |
| `value` | string |

### ipsource.DHCPv6Device

| Champ | Type |
| --- | --- |
| `address` | string |
| `addrs` | Tableau de string |
| `duid` | string |
| `hostname` | string |
| `interface` | string |

### ipsource.Source

| Champ | Type |
| --- | --- |
| `command` | string |
| `duid` | string |
| `enable` | boolean |
| `interface` | string |
| `regex` | string |
| `type` | string |
| `urls` | Tableau de string |

### knock.Counters

| Champ | Type |
| --- | --- |
| `accepted` | integer |
| `ignored` | integer |
| `rejected` | integer |

### knock.FirewallStatus

| Champ | Type |
| --- | --- |
| `active` | boolean |
| `allowed` | integer |
| `backend` | string |
| `checkedAt` | Heure (RFC 3339) |
| `dropped` | integer |
| `error` | string |
| `needed` | boolean |
| `noIPv6` | boolean |
| `ports` | Tableau de string |
| `reason` | string |
| `version` | string |

### knock.GrantView

| Champ | Type |
| --- | --- |
| `addr` | string |
| `identity` | string |
| `ports` | Tableau de string |
| `rule` | string |
| `ruleName` | string |
| `site` | string |
| `siteName` | string |
| `source` | string |
| `until` | Heure (RFC 3339) |
| `user` | string |

### knock.Identity

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `hmacKey` | string |
| `id` | string |
| `name` | string |
| `remark` | string |

### knock.Rule

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `firewall` | boolean |
| `group` | string |
| `hmacKey` | string |
| `hmacType` | string |
| `identities` | Tableau de `knock.Identity` |
| `key` | string |
| `maxTimeout` | integer |
| `name` | string |
| `ports` | Tableau de string |
| `remark` | string |
| `requireAddr` | boolean |
| `sharedKeyOff` | boolean |
| `singleAddr` | boolean |
| `timeout` | integer |
| `user` | string |

### knock.Settings

| Champ | Type |
| --- | --- |
| `allowLan` | boolean |
| `allowList` | Tableau de string |
| `autoFirewall` | boolean |
| `maxAge` | integer |
| `port` | integer |

### knock.Status

| Champ | Type |
| --- | --- |
| `counters` | `knock.Counters` |
| `firewall` | `knock.FirewallStatus` |
| `grants` | Tableau de `knock.GrantView` |
| `listenError` | string |
| `listening` | boolean |
| `now` | Heure (RFC 3339) |
| `openStatus` | string |
| `os` | string |
| `port` | integer |

### knock.revokeRequest

| Champ | Type |
| --- | --- |
| `addr` | string |
| `rule` | string |

### mailer.Channel

| Champ | Type |
| --- | --- |
| `key` | string |
| `name` | string |
| `to` | string |

### netbird.ConnView

| Champ | Type |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `url` | string |

### netbird.Instance

| Champ | Type |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `blockInbound` | boolean |
| `daemonAddr` | string |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `localForwarding` | boolean |
| `manageDaemon` | boolean |
| `managementUrl` | string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `serverRoutes` | boolean |
| `setupKey` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### netbird.PeerView

| Champ | Type |
| --- | --- |
| `connType` | string |
| `fqdn` | string |
| `ips` | Tableau de string |
| `lastSeen` | Heure (RFC 3339) |
| `latencyMs` | number |
| `name` | string |
| `online` | boolean |
| `relay` | string |
| `routes` | Tableau de string |
| `rxBytes` | integer |
| `status` | string |
| `txBytes` | integer |

### netbird.SelfView

| Champ | Type |
| --- | --- |
| `fqdn` | string |
| `ips` | Tableau de string |
| `kernel` | boolean |
| `name` | string |
| `wgPort` | integer |

### netbird.Settings

| Champ | Type |
| --- | --- |
| `installProxy` | string |
| `netbirdPath` | string |

### netbird.SettingsView

| Champ | Type |
| --- | --- |
| `cli` | string |
| `defaultManagementUrl` | string |
| `settings` | `netbird.Settings` |

### netbird.StatusView

| Champ | Type |
| --- | --- |
| `authCode` | string |
| `authUrl` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `daemonStatus` | string |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `management` | `netbird.ConnView` |
| `name` | string |
| `peers` | Tableau de `netbird.PeerView` |
| `peersConnected` | integer |
| `relaysTotal` | integer |
| `relaysUp` | integer |
| `self` | `netbird.SelfView` |
| `signal` | `netbird.ConnView` |
| `version` | string |

### nettools.Request

| Champ | Type |
| --- | --- |
| `cidr` | string |
| `count` | integer |
| `ports` | string |
| `seconds` | integer |
| `server` | string |
| `target` | string |
| `tool` | string |
| `type` | string |
| `url` | string |

### nettools.Settings

| Champ | Type |
| --- | --- |
| `deny` | Tableau de string |

### nettools.Task

| Champ | Type |
| --- | --- |
| `error` | string |
| `finished` | Heure (RFC 3339) |
| `id` | string |
| `lines` | Tableau de string |
| `result` | Tous |
| `started` | Heure (RFC 3339) |
| `status` | string |
| `title` | string |
| `tool` | string |

### notify.Channel

| Champ | Type |
| --- | --- |
| `cipherKey` | string |
| `cipherMode` | string |
| `enable` | boolean |
| `from` | string |
| `fromName` | string |
| `group` | string |
| `host` | string |
| `insecureSkipVerify` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `port` | integer |
| `proxy` | string |
| `remark` | string |
| `secret` | string |
| `security` | string |
| `target` | string |
| `url` | string |
| `user` | string |
| `webhook` | `webhook.Config` |

### notify.Record

| Champ | Type |
| --- | --- |
| `attempts` | integer |
| `backfill` | boolean |
| `channel` | string |
| `error` | string |
| `ok` | boolean |
| `queued` | boolean |
| `rid` | string |
| `rule` | string |
| `time` | Heure (RFC 3339) |
| `title` | string |
| `type` | string |

### notify.Rule

| Champ | Type |
| --- | --- |
| `channels` | Tableau de string |
| `enable` | boolean |
| `events` | Tableau de string |
| `group` | string |
| `key` | string |
| `minLevel` | string |
| `name` | string |
| `silence` | integer |

### notify.Settings

| Champ | Type |
| --- | --- |
| `backfillHours` | integer |
| `proxy` | string |
| `retries` | integer |

### notify.pendingView

| Champ | Type |
| --- | --- |
| `attempts` | integer |
| `channel` | string |
| `error` | string |
| `id` | string |
| `nextTry` | Heure (RFC 3339) |
| `queued` | Heure (RFC 3339) |
| `rule` | string |
| `title` | string |
| `type` | string |

### notify.testWebhookReq

| Champ | Type |
| --- | --- |
| `proxy` | string |
| `webhook` | `webhook.Config` |

### ntfy.Server

| Champ | Type |
| --- | --- |
| `adminPassword` | string |
| `adminUser` | string |
| `baseUrl` | string |
| `behindProxy` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `listenIp` | string |
| `port` | integer |
| `remark` | string |
| `token` | string |

### perf.AlertState

| Champ | Type |
| --- | --- |
| `firedAt` | integer |
| `level` | string |
| `name` | string |
| `rule` | string |
| `since` | integer |
| `state` | string |
| `subject` | string |
| `target` | string |
| `value` | number |

### perf.MetricDef

| Champ | Type |
| --- | --- |
| `id` | string |
| `label` | string |
| `max` | number |
| `scope` | string |
| `unit` | string |
| `window` | boolean |

### perf.Overview

| Champ | Type |
| --- | --- |
| `latest` | `perf.Point` |
| `range` | string |
| `series` | Tableau de `perf.Point` |
| `step` | integer |

### perf.Point

| Champ | Type |
| --- | --- |
| `childCpu` | number |
| `childCpuMax` | number |
| `childRss` | number |
| `cpu` | number |
| `cpuMax` | number |
| `disk` | number |
| `goroutines` | number |
| `load1` | number |
| `mem` | number |
| `procCpu` | number |
| `procCpuMax` | number |
| `procFds` | number |
| `procRss` | number |
| `t` | integer |

### perf.ProcSample

| Champ | Type |
| --- | --- |
| `cpu` | number |
| `rss` | number |
| `t` | integer |

### perf.ProcessView

| Champ | Type |
| --- | --- |
| `cpu` | number |
| `module` | string |
| `name` | string |
| `pid` | integer |
| `program` | string |
| `restarts` | integer |
| `rss` | integer |
| `samples` | Tableau de `perf.ProcSample` |
| `since` | Heure (RFC 3339) |
| `threads` | integer |

### perf.Rule

| Champ | Type |
| --- | --- |
| `duration` | integer |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `level` | string |
| `metric` | string |
| `minRequests` | integer |
| `name` | string |
| `op` | string |
| `remark` | string |
| `sites` | Tableau de string |
| `threshold` | number |

### perf.SiteView

| Champ | Type |
| --- | --- |
| `active` | integer |
| `err5xx` | number |
| `key` | string |
| `latencies` | integer |
| `name` | string |
| `p95` | number |
| `qps` | number |
| `requests` | integer |
| `upstreams` | Tableau de `perf.UpstreamView` |

### perf.UpstreamView

| Champ | Type |
| --- | --- |
| `conns` | integer |
| `healthy` | boolean |
| `key` | string |
| `route` | string |
| `url` | string |

### portforward.Rule

| Champ | Type |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Tableau de string |
| `ipDenySets` | Tableau de string |
| `ipList` | Tableau de string |
| `ipMode` | string |
| `ipSets` | Tableau de string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `mode` | string |
| `name` | string |
| `protocols` | Tableau de string |
| `proxyProtocol` | string |
| `remark` | string |
| `targetAddresses` | Tableau de string |
| `targetPorts` | string |
| `udpSessionTimeout` | integer |
| `upstreamProxy` | string |

### proc.State

| Champ | Type |
| --- | --- |
| `error` | string |
| `lastExit` | string |
| `pid` | integer |
| `restarts` | integer |
| `running` | boolean |
| `since` | Heure (RFC 3339) |

### protoroute.HeaderMatch

| Champ | Type |
| --- | --- |
| `name` | string |
| `value` | string |

### protoroute.Route

| Champ | Type |
| --- | --- |
| `alpn` | Tableau de string |
| `disabled` | boolean |
| `domains` | Tableau de string |
| `headers` | Tableau de `protoroute.HeaderMatch` |
| `knock` | string |
| `name` | string |
| `protocol` | string |
| `proxyProtocol` | string |
| `targetAddresses` | Tableau de string |
| `targetPort` | integer |
| `targetWeb` | string |

### protoroute.Rule

| Champ | Type |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Tableau de string |
| `ipDenySets` | Tableau de string |
| `ipList` | Tableau de string |
| `ipMode` | string |
| `ipSets` | Tableau de string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `name` | string |
| `protocols` | Tableau de string |
| `proxyProtocol` | string |
| `remark` | string |
| `routes` | Tableau de `protoroute.Route` |
| `sniffTimeout` | number |
| `targetAddresses` | Tableau de string |
| `targetPorts` | string |
| `targetWeb` | string |
| `upstreamProxy` | string |

### rclone.Mount

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mountMode` | string |
| `mountPoint` | string |
| `name` | string |
| `options` | `rclone.Options` |
| `password` | string |
| `preset` | string |
| `readOnly` | boolean |
| `remark` | string |
| `rootPath` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |
| `vendor` | string |

### rclone.Options

| Champ | Type |
| --- | --- |
| `allowNonEmpty` | boolean |
| `allowOther` | boolean |
| `attrTimeout` | string |
| `bufferSize` | string |
| `dirCacheTime` | string |
| `gid` | string |
| `networkMode` | boolean |
| `noModTime` | boolean |
| `readAhead` | string |
| `readChunkSize` | string |
| `uid` | string |
| `umask` | string |
| `vfsCacheMaxAge` | string |
| `vfsCacheMaxSize` | string |
| `vfsCacheMode` | string |
| `volName` | string |

### script.Trial

| Champ | Type |
| --- | --- |
| `durationMs` | integer |
| `error` | string |
| `exitCode` | integer |
| `ok` | boolean |
| `output` | string |
| `timedOut` | boolean |
| `truncated` | boolean |

### sitediag.Check

| Champ | Type |
| --- | --- |
| `at` | Heure (RFC 3339) |
| `durationMs` | integer |
| `evidence` | Tableau de `sitediag.Evidence` |
| `id` | string |
| `links` | Tableau de `sitediag.Link` |
| `status` | string |

### sitediag.Evidence

| Champ | Type |
| --- | --- |
| `code` | string |
| `params` | Table de correspondance de string |
| `status` | string |

### sitediag.External

| Champ | Type |
| --- | --- |
| `configured` | boolean |
| `evidence` | Tableau de `sitediag.Evidence` |

### sitediag.Link

| Champ | Type |
| --- | --- |
| `kind` | string |
| `query` | string |

### sitediag.Report

| Champ | Type |
| --- | --- |
| `checks` | Tableau de `sitediag.Check` |
| `domain` | string |
| `domains` | Tableau de string |
| `external` | `sitediag.External` |
| `finishedAt` | Heure (RFC 3339) |
| `listener` | string |
| `site` | string |
| `startedAt` | Heure (RFC 3339) |
| `status` | string |
| `trust` | Tableau de string |
| `vantage` | string |

### ssl.ACMEConfig

| Champ | Type |
| --- | --- |
| `ca` | string |
| `challenge` | string |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `directoryUrl` | string |
| `disableAuthoritativeCheck` | boolean |
| `disableCname` | boolean |
| `domains` | Tableau de string |
| `eabHmac` | string |
| `eabKid` | string |
| `email` | string |
| `httpPort` | integer |
| `keyType` | string |
| `network` | string |
| `profile` | string |
| `propagationTimeout` | integer |
| `provider` | string |
| `resolvers` | Tableau de string |
| `skipPropagationCheck` | boolean |
| `zone` | string |

### ssl.Cert

| Champ | Type |
| --- | --- |
| `acme` | `ssl.ACMEConfig` |
| `certFile` | string |
| `certPem` | string |
| `certUrl` | string |
| `deploys` | Tableau de `ssl.Deploy` |
| `enable` | boolean |
| `fnosDomain` | string |
| `group` | string |
| `issuedProfile` | string |
| `issuerPem` | string |
| `key` | string |
| `keyFile` | string |
| `keyPem` | string |
| `keyUrl` | string |
| `mapping` | `ssl.Mapping` |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | Heure (RFC 3339) |
| `urlHeaders` | string |
| `urlProxy` | string |

### ssl.CertMatch

| Champ | Type |
| --- | --- |
| `key` | string |
| `name` | string |

### ssl.Deploy

| Champ | Type |
| --- | --- |
| `certName` | string |
| `command` | string |
| `connection` | string |
| `containers` | Tableau de string |
| `deployedAt` | Heure (RFC 3339) |
| `deployedHash` | string |
| `dir` | string |
| `enable` | boolean |
| `keyName` | string |
| `remark` | string |
| `type` | string |

### ssl.Mapping

| Champ | Type |
| --- | --- |
| `dir` | string |
| `enable` | boolean |
| `script` | string |

### ssl.testScriptReq

| Champ | Type |
| --- | --- |
| `mapping` | `ssl.Mapping` |
| `remark` | string |

### storage.Mount

| Champ | Type |
| --- | --- |
| `domain` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `name` | string |
| `password` | string |
| `path` | string |
| `readOnly` | boolean |
| `remark` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |

### storage.MountInfo

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `readOnly` | boolean |
| `type` | string |

### stun.Bind

| Champ | Type |
| --- | --- |
| `interface` | string |
| `ip` | string |
| `mode` | string |
| `regex` | string |

### stun.Rule

| Champ | Type |
| --- | --- |
| `autoFirewall` | boolean |
| `autoRetry` | boolean |
| `bind` | `stun.Bind` |
| `disableCheck` | boolean |
| `disableForward` | boolean |
| `enable` | boolean |
| `group` | string |
| `heartbeatInterval` | integer |
| `ipDenyList` | Tableau de string |
| `ipDenySets` | Tableau de string |
| `ipList` | Tableau de string |
| `ipMode` | string |
| `ipSets` | Tableau de string |
| `keepAliveServers` | Tableau de string |
| `key` | string |
| `knock` | string |
| `localPort` | integer |
| `maxConnections` | integer |
| `name` | string |
| `natpmp` | boolean |
| `natpmpGateway` | string |
| `protocol` | string |
| `remark` | string |
| `retryInterval` | integer |
| `script` | string |
| `scriptEnable` | boolean |
| `stunServers` | Tableau de string |
| `stunTimeout` | integer |
| `targetAddresses` | Tableau de string |
| `targetPort` | integer |
| `udpSessionTimeout` | integer |
| `upnp` | boolean |
| `upnpControlUrl` | string |
| `upnpGateway` | string |
| `upnpInternalPort` | integer |
| `upnpLocalHost` | string |
| `useGlobalServers` | boolean |
| `useGlobalWebhook` | boolean |
| `webhook` | `webhook.Config` |
| `webhookOnlyOnChange` | boolean |

### stun.testHookReq

| Champ | Type |
| --- | --- |
| `key` | string |
| `name` | string |
| `script` | string |
| `target` | string |
| `webhook` | `webhook.Config` |

### tailscale.Instance

| Champ | Type |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `advertiseExitNode` | boolean |
| `advertiseRoutes` | Tableau de string |
| `advertiseTags` | Tableau de string |
| `apiClientId` | string |
| `apiClientSecret` | string |
| `authKey` | string |
| `autoFirewall` | boolean |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `deletedServices` | Tableau de string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `loginServer` | string |
| `manageDaemon` | boolean |
| `managedDefinitions` | Table de correspondance de `tailscale.managedDefinition` |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `retiredServices` | Tableau de string |
| `serves` | Tableau de `tailscale.ServeRule` |
| `services` | Tableau de `tailscale.Service` |
| `socket` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### tailscale.PeerView

| Champ | Type |
| --- | --- |
| `active` | boolean |
| `curAddr` | string |
| `dnsName` | string |
| `exitNode` | boolean |
| `exitNodeOption` | boolean |
| `ips` | Tableau de string |
| `lastSeen` | Heure (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `os` | string |
| `relay` | string |
| `routes` | Tableau de string |
| `rxBytes` | integer |
| `tags` | Tableau de string |
| `txBytes` | integer |

### tailscale.PendingDefinition

| Champ | Type |
| --- | --- |
| `error` | string |
| `name` | string |

### tailscale.ServeApplied

| Champ | Type |
| --- | --- |
| `funnel` | boolean |
| `host` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `target` | string |

### tailscale.ServeRule

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |

### tailscale.ServeRuleView

| Champ | Type |
| --- | --- |
| `active` | boolean |
| `enable` | boolean |
| `error` | string |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |
| `url` | string |

### tailscale.ServeView

| Champ | Type |
| --- | --- |
| `applied` | Tableau de `tailscale.ServeApplied` |
| `busy` | boolean |
| `dnsName` | string |
| `error` | string |
| `rules` | Tableau de `tailscale.ServeRuleView` |
| `running` | boolean |

### tailscale.Service

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `endpoints` | Tableau de `tailscale.ServiceEndpoint` |
| `id` | string |
| `name` | string |
| `remark` | string |
| `tags` | Tableau de string |

### tailscale.ServiceEndpoint

| Champ | Type |
| --- | --- |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |

### tailscale.ServiceEndpointView

| Champ | Type |
| --- | --- |
| `active` | boolean |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |
| `url` | string |

### tailscale.ServiceView

| Champ | Type |
| --- | --- |
| `definition` | string |
| `definitionError` | string |
| `definitionMismatch` | boolean |
| `enable` | boolean |
| `endpoints` | Tableau de `tailscale.ServiceEndpointView` |
| `error` | string |
| `externalTags` | Tableau de string |
| `id` | string |
| `ips` | Tableau de string |
| `name` | string |
| `remark` | string |
| `state` | string |
| `tags` | Tableau de string |

### tailscale.ServicesView

| Champ | Type |
| --- | --- |
| `autoDefine` | boolean |
| `busy` | boolean |
| `definitionError` | string |
| `error` | string |
| `foreign` | Tableau de string |
| `httpsReady` | boolean |
| `pendingDefinitions` | Tableau de `tailscale.PendingDefinition` |
| `running` | boolean |
| `services` | Tableau de `tailscale.ServiceView` |
| `tagSuggestions` | Tableau de string |
| `tagged` | boolean |

### tailscale.Settings

| Champ | Type |
| --- | --- |
| `installProxy` | string |
| `tailscalePath` | string |
| `tailscaledPath` | string |

### tailscale.SettingsView

| Champ | Type |
| --- | --- |
| `cli` | string |
| `settings` | `tailscale.Settings` |

### tailscale.StatusView

| Champ | Type |
| --- | --- |
| `authUrl` | string |
| `backendState` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `health` | Tableau de string |
| `key` | string |
| `magicDnsSuffix` | string |
| `name` | string |
| `peers` | Tableau de `tailscale.PeerView` |
| `self` | `tailscale.PeerView` |
| `tailnet` | string |
| `version` | string |

### tailscale.managedDefinition

| Champ | Type |
| --- | --- |
| `id` | string |
| `tags` | Tableau de string |

### thirdauth.Provider

| Champ | Type |
| --- | --- |
| `clientId` | string |
| `clientSecret` | string |
| `identityClaim` | string |
| `issuer` | string |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `type` | string |

### uptime.Incident

| Champ | Type |
| --- | --- |
| `afterMaintenance` | boolean |
| `monitor` | string |
| `name` | string |
| `notified` | boolean |
| `reason` | string |
| `state` | string |
| `suppressed` | boolean |
| `time` | Heure (RFC 3339) |

### uptime.Monitor

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `expectStatus` | string |
| `group` | string |
| `ignoreTLS` | boolean |
| `interval` | integer |
| `key` | string |
| `keyword` | string |
| `method` | string |
| `name` | string |
| `notify` | boolean |
| `remark` | string |
| `retries` | integer |
| `target` | string |
| `timeout` | integer |
| `type` | string |

### uptime.Result

| Champ | Type |
| --- | --- |
| `code` | integer |
| `err` | string |
| `ms` | integer |
| `ok` | boolean |

### uptime.Sample

| Champ | Type |
| --- | --- |
| `code` | integer |
| `err` | string |
| `k` | string |
| `m` | boolean |
| `ms` | integer |
| `ok` | boolean |
| `t` | Heure (RFC 3339) |

### uptime.SamplesResp

| Champ | Type |
| --- | --- |
| `samples` | Tableau de `uptime.Sample` |
| `truncated` | boolean |

### uptime.Settings

| Champ | Type |
| --- | --- |
| `concurrency` | integer |
| `enable` | boolean |
| `maxStorageMB` | integer |
| `retentionDays` | integer |

### uptime.StatusSummary

| Champ | Type |
| --- | --- |
| `activeWindows` | Tableau de string |
| `down` | integer |
| `enable` | boolean |
| `offset` | string |
| `paused` | integer |
| `running` | boolean |
| `storageBytes` | integer |
| `timezone` | string |
| `total` | integer |
| `up` | integer |

### uptime.Window

| Champ | Type |
| --- | --- |
| `days` | Tableau de integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `key` | string |
| `kind` | string |
| `monitors` | Tableau de string |
| `name` | string |
| `remark` | string |
| `start` | string |

### waf.Instance

| Champ | Type |
| --- | --- |
| `bodyLimitAction` | string |
| `bodyLimitMB` | integer |
| `enable` | boolean |
| `group` | string |
| `inboundThreshold` | integer |
| `key` | string |
| `mode` | string |
| `name` | string |
| `outboundThreshold` | integer |
| `paranoia` | integer |
| `regexPrefilter` | boolean |
| `remark` | string |
| `ruleSets` | Tableau de `waf.RuleSet` |
| `safeline` | `waf.SafeLine` |
| `skipBodyPaths` | string |
| `webdav` | boolean |

### waf.RuleSet

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `exclude` | boolean |
| `param` | string |
| `remark` | string |
| `type` | string |

### waf.SafeLine

| Champ | Type |
| --- | --- |
| `addr` | string |
| `bodyLimitKB` | integer |
| `enable` | boolean |
| `failClosed` | boolean |
| `timeoutMs` | integer |

### webauthn.Credential

| Champ | Type |
| --- | --- |
| `createdAt` | Heure (RFC 3339) |
| `id` | string |
| `lastUsed` | Heure (RFC 3339) |
| `name` | string |
| `rpId` | string |
| `signCount` | integer |
| `x` | string |
| `y` | string |

### webhook.Config

| Champ | Type |
| --- | --- |
| `body` | string |
| `enable` | boolean |
| `headers` | Tableau de string |
| `insecureSkipVerify` | boolean |
| `method` | string |
| `proxy` | string |
| `successContent` | Tableau de string |
| `timeout` | integer |
| `url` | string |

### webhook.Trial

| Champ | Type |
| --- | --- |
| `body` | string |
| `durationMs` | integer |
| `error` | string |
| `headers` | Tableau de string |
| `method` | string |
| `ok` | boolean |
| `response` | string |
| `status` | integer |
| `url` | string |

### webpage.CheckReport

| Champ | Type |
| --- | --- |
| `pageTitle` | string |
| `placeholders` | Tableau de string |
| `removed` | Tableau de string |
| `size` | integer |
| `warnings` | Tableau de string |

### webservice.AuthUser

| Champ | Type |
| --- | --- |
| `displayName` | string |
| `email` | string |
| `groups` | Tableau de string |
| `id` | string |
| `name` | string |
| `passkeys` | Tableau de `webauthn.Credential` |
| `password` | string |
| `remark` | string |
| `totpSecret` | string |

### webservice.BackendTimeouts

| Champ | Type |
| --- | --- |
| `connect` | integer |
| `responseHeader` | integer |
| `tlsHandshake` | integer |

### webservice.BanInfo

| Champ | Type |
| --- | --- |
| `key` | string |
| `manual` | boolean |
| `permanent` | boolean |
| `reason` | string |
| `source` | string |
| `until` | Heure (RFC 3339) |

### webservice.CacheConfig

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `maxMb` | integer |
| `rules` | Tableau de `webservice.CacheRule` |
| `ttl` | integer |

### webservice.CacheRule

| Champ | Type |
| --- | --- |
| `noCache` | boolean |
| `override` | boolean |
| `path` | string |
| `ttl` | integer |

### webservice.CacheStatsView

| Champ | Type |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |

### webservice.CertImpact

| Champ | Type |
| --- | --- |
| `cert` | string |
| `revision` | string |
| `sites` | Tableau de `webservice.CertImpactSite` |

### webservice.CertImpactSite

| Champ | Type |
| --- | --- |
| `alternative` | `ssl.CertMatch` |
| `default` | boolean |
| `domain` | string |
| `enabled` | boolean |
| `listener` | string |
| `listenerName` | string |
| `site` | string |
| `siteName` | string |

### webservice.ClientTimeouts

| Champ | Type |
| --- | --- |
| `readIdle` | integer |
| `writeIdle` | integer |

### webservice.ConnView

| Champ | Type |
| --- | --- |
| `down` | integer |
| `durationMs` | integer |
| `end` | Heure (RFC 3339) |
| `host` | string |
| `id` | string |
| `ip` | string |
| `method` | string |
| `path` | string |
| `peer` | string |
| `port` | integer |
| `proto` | string |
| `result` | string |
| `start` | Heure (RFC 3339) |
| `up` | integer |
| `websocket` | boolean |

### webservice.ConnsView

| Champ | Type |
| --- | --- |
| `active` | Tableau de `webservice.ConnView` |
| `closed` | integer |
| `history` | Tableau de `webservice.ConnView` |
| `matched` | integer |
| `total` | integer |

### webservice.ECHKey

| Champ | Type |
| --- | --- |
| `config` | string |
| `created` | string |
| `id` | integer |
| `privateKey` | string |
| `publicName` | string |

### webservice.ECHSettings

| Champ | Type |
| --- | --- |
| `configList` | string |
| `enable` | boolean |
| `keys` | Tableau de `webservice.ECHKey` |
| `publicName` | string |

### webservice.ErrorPage

| Champ | Type |
| --- | --- |
| `file` | string |
| `html` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | Heure (RFC 3339) |

### webservice.ErrorPageCheckRequest

| Champ | Type |
| --- | --- |
| `code` | integer |
| `file` | string |
| `html` | string |
| `source` | string |

### webservice.ErrorPageCheckResult

| Champ | Type |
| --- | --- |
| `preview` | string |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageOptions

| Champ | Type |
| --- | --- |
| `codes` | string |
| `intercept` | boolean |
| `page` | string |
| `style` | string |

### webservice.ErrorPageSaved

| Champ | Type |
| --- | --- |
| `page` | `webservice.ErrorPageView` |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageStyle

| Champ | Type |
| --- | --- |
| `page` | string |
| `style` | string |

### webservice.ErrorPageView

| Champ | Type |
| --- | --- |
| `error` | string |
| `file` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `size` | integer |
| `source` | string |
| `updatedAt` | Heure (RFC 3339) |
| `usedBy` | Tableau de string |

### webservice.ErrorStylePreview

| Champ | Type |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.ForwardAuth

| Champ | Type |
| --- | --- |
| `copyHeaders` | Tableau de string |
| `loginFromLocation` | boolean |
| `loginUrl` | string |
| `url` | string |

### webservice.HeaderCheckRule

| Champ | Type |
| --- | --- |
| `exemptMethods` | Tableau de string |
| `exemptPaths` | Tableau de string |
| `methods` | Tableau de string |
| `path` | string |
| `requiredHeaders` | Tableau de string |

### webservice.HealthCheck

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `fails` | integer |
| `interval` | integer |
| `mode` | string |
| `passes` | integer |
| `path` | string |
| `timeout` | integer |

### webservice.IPList

| Champ | Type |
| --- | --- |
| `count` | integer |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `refreshHours` | integer |
| `remark` | string |
| `updatedAt` | Heure (RFC 3339) |
| `url` | string |

### webservice.IdentityHeader

| Champ | Type |
| --- | --- |
| `field` | string |
| `header` | string |

### webservice.KnockGrant

| Champ | Type |
| --- | --- |
| `minutes` | integer |
| `probeV4` | string |
| `probeV6` | string |
| `rule` | string |
| `v6Prefix` | integer |

### webservice.Listener

| Champ | Type |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Tableau de string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `sites` | Tableau de `webservice.Site` |
| `tls` | boolean |

### webservice.ListenerView

| Champ | Type |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Tableau de string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `error` | string |
| `firewall` | string |
| `firewallFailed` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `running` | boolean |
| `siteCerts` | Table de correspondance de Tableau de `webservice.SiteCert` |
| `sites` | Tableau de `webservice.Site` |
| `stats` | Table de correspondance de Table de correspondance de integer |
| `tls` | boolean |
| `upstreams` | Table de correspondance de Tableau de `webservice.UpstreamStatus` |

### webservice.Location

| Champ | Type |
| --- | --- |
| `action` | string |
| `cleanUrls` | boolean |
| `contentType` | string |
| `deny` | string |
| `keepPath` | boolean |
| `listDir` | boolean |
| `notFoundPage` | string |
| `panel` | string |
| `prefix` | string |
| `redirectCode` | integer |
| `redirectTo` | string |
| `requestHeaders` | Tableau de string |
| `root` | string |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `stripPrefix` | boolean |
| `targets` | Tableau de string |
| `text` | string |
| `upstreamH2c` | boolean |

### webservice.LoginPage

| Champ | Type |
| --- | --- |
| `background` | string |
| `bgDim` | integer |
| `color` | string |
| `css` | string |
| `hideBrand` | boolean |
| `logo` | string |
| `style` | string |
| `subtitle` | string |
| `title` | string |

### webservice.LoginPageView

| Champ | Type |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `siteStyles` | Table de correspondance de integer |
| `styles` | Tableau de string |

### webservice.LoginPreviewRequest

| Champ | Type |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `state` | string |
| `styles` | Tableau de string |

### webservice.LoginStylePreview

| Champ | Type |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.Maintenance

| Champ | Type |
| --- | --- |
| `backends` | Tableau de string |
| `days` | Tableau de integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `force` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `remark` | string |
| `sites` | Tableau de string |
| `start` | string |

### webservice.OIDCClient

| Champ | Type |
| --- | --- |
| `allow` | Tableau de string |
| `id` | string |
| `name` | string |
| `public` | boolean |
| `redirectUris` | Tableau de string |
| `remark` | string |
| `secret` | string |

### webservice.OIDCSettings

| Champ | Type |
| --- | --- |
| `clients` | Tableau de `webservice.OIDCClient` |
| `enable` | boolean |
| `issuer` | string |
| `signingKey` | string |

### webservice.Panel

| Champ | Type |
| --- | --- |
| `altBadge` | boolean |
| `altClick` | string |
| `authGroups` | Tableau de string |
| `background` | string |
| `bgBlur` | integer |
| `bgDim` | integer |
| `cardStyle` | string |
| `columns` | integer |
| `defaultEngine` | integer |
| `description` | string |
| `enable` | boolean |
| `engines` | Tableau de `webservice.PanelEngine` |
| `favicon` | string |
| `foldNet` | boolean |
| `footer` | string |
| `footerUrl` | string |
| `gap` | integer |
| `group` | string |
| `groupCount` | boolean |
| `hideAppName` | boolean |
| `hideBrand` | boolean |
| `hideFooter` | boolean |
| `hideGo` | boolean |
| `hideLock` | boolean |
| `hideSkin` | boolean |
| `homeIcon` | string |
| `icon` | string |
| `iconSize` | integer |
| `key` | string |
| `lanCidrs` | Tableau de string |
| `links` | Tableau de `webservice.PanelLink` |
| `maxWidth` | integer |
| `mobileColumns` | integer |
| `name` | string |
| `remark` | string |
| `showLang` | boolean |
| `skin` | string |
| `subtitle` | string |
| `tabTitle` | string |
| `theme` | string |
| `title` | string |

### webservice.PanelAlt

| Champ | Type |
| --- | --- |
| `name` | string |
| `url` | string |

### webservice.PanelEngine

| Champ | Type |
| --- | --- |
| `authOnly` | boolean |
| `name` | string |
| `url` | string |

### webservice.PanelFaviconRequest

| Champ | Type |
| --- | --- |
| `urls` | Tableau de string |

### webservice.PanelFaviconResult

| Champ | Type |
| --- | --- |
| `from` | string |
| `icon` | string |
| `source` | string |

### webservice.PanelIconView

| Champ | Type |
| --- | --- |
| `cat` | string |
| `color` | string |
| `id` | string |
| `name` | string |
| `src` | string |
| `srcDark` | string |

### webservice.PanelLink

| Champ | Type |
| --- | --- |
| `alts` | Tableau de `webservice.PanelAlt` |
| `authOnly` | boolean |
| `color` | string |
| `description` | string |
| `group` | string |
| `hide` | boolean |
| `hideDesc` | boolean |
| `hideName` | boolean |
| `icon` | string |
| `lanUrl` | string |
| `mdns` | boolean |
| `name` | string |
| `sameTab` | boolean |
| `size` | string |
| `url` | string |

### webservice.PanelPreview

| Champ | Type |
| --- | --- |
| `html` | string |

### webservice.PanelPreviewRequest

| Champ | Type |
| --- | --- |
| `lan` | boolean |
| `panel` | `webservice.Panel` |

### webservice.PathRule

| Champ | Type |
| --- | --- |
| `auth` | string |
| `ipList` | Tableau de string |
| `ipMode` | string |
| `ipSets` | Tableau de string |
| `prefix` | string |

### webservice.Point

| Champ | Type |
| --- | --- |
| `bytes` | integer |
| `p50` | number |
| `p95` | number |
| `requests` | integer |
| `s4xx` | integer |
| `s5xx` | integer |
| `t` | integer |

### webservice.PreFilter

| Champ | Type |
| --- | --- |
| `action` | string |
| `denyPaths` | Tableau de string |
| `denySubstrings` | Tableau de string |
| `denyUserAgents` | Tableau de string |
| `enable` | boolean |
| `headerRules` | Tableau de `webservice.HeaderCheckRule` |

### webservice.Rate

| Champ | Type |
| --- | --- |
| `bps` | number |
| `qps` | number |
| `qps60` | number |
| `upBps` | number |

### webservice.RateLimit

| Champ | Type |
| --- | --- |
| `burst` | integer |
| `enable` | boolean |
| `maxConns` | integer |
| `rate` | number |
| `rules` | Tableau de `webservice.RateLimitRule` |
| `rulesOff` | boolean |
| `siteOff` | boolean |

### webservice.RateLimitRule

| Champ | Type |
| --- | --- |
| `burst` | integer |
| `keyBy` | string |
| `maxConns` | integer |
| `methods` | Tableau de string |
| `path` | string |
| `rate` | number |

### webservice.RatePoint

| Champ | Type |
| --- | --- |
| `bytes` | integer |
| `requests` | integer |
| `t` | integer |
| `up` | integer |

### webservice.ReplayBucket

| Champ | Type |
| --- | --- |
| `active` | integer |
| `bps` | number |
| `ips` | integer |
| `issue` | boolean |
| `qps` | number |
| `t` | integer |

### webservice.ReplayIndex

| Champ | Type |
| --- | --- |
| `bucket` | integer |
| `buckets` | Tableau de `webservice.ReplayBucket` |
| `end` | integer |
| `frames` | integer |
| `from` | integer |
| `limit` | integer |
| `samples` | integer |
| `settings` | `webservice.ReplaySettings` |
| `start` | integer |
| `step` | integer |
| `to` | integer |
| `used` | integer |

### webservice.ReplayMeta

| Champ | Type |
| --- | --- |
| `end` | integer |
| `frameEnd` | integer |
| `frameStart` | integer |
| `next` | integer |
| `prev` | integer |
| `start` | integer |
| `step` | integer |

### webservice.ReplaySettings

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `sizeMB` | integer |

### webservice.Rewrite

| Champ | Type |
| --- | --- |
| `code` | integer |
| `pattern` | string |
| `redirect` | boolean |
| `to` | string |

### webservice.RouteMatchListener

| Champ | Type |
| --- | --- |
| `cert` | `webservice.SiteCert` |
| `entry` | string |
| `error` | string |
| `listener` | string |
| `listenerName` | string |
| `location` | string |
| `outcome` | string |
| `port` | integer |
| `redirectTo` | string |
| `rule` | string |
| `running` | boolean |
| `site` | `webservice.RouteMatchSite` |
| `status` | integer |
| `steps` | Tableau de `webservice.RouteMatchStep` |

### webservice.RouteMatchResult

| Champ | Type |
| --- | --- |
| `candidates` | Tableau de `webservice.RouteMatchListener` |
| `clientIp` | string |
| `host` | string |
| `method` | string |
| `path` | string |
| `port` | integer |
| `revision` | string |
| `scheme` | string |
| `url` | string |

### webservice.RouteMatchSite

| Champ | Type |
| --- | --- |
| `default` | boolean |
| `domain` | string |
| `key` | string |
| `matchKind` | string |
| `name` | string |
| `type` | string |

### webservice.RouteMatchStep

| Champ | Type |
| --- | --- |
| `code` | string |
| `params` | Table de correspondance de string |
| `runtime` | boolean |
| `verdict` | string |

### webservice.Settings

| Champ | Type |
| --- | --- |
| `authMarkerKey` | string |
| `authSecret` | string |
| `authUsers` | Tableau de `webservice.AuthUser` |
| `autoBanSeconds` | integer |
| `enable` | boolean |
| `lanCidrs` | Tableau de string |
| `logRequestHeaders` | Tableau de string |
| `oauthCallbackBase` | string |
| `oauthProviders` | Tableau de `thirdauth.Provider` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `realIPFrom` | Tableau de string |
| `realIPHeaders` | Tableau de string |
| `realPortHeader` | string |
| `selfServicePassword` | boolean |
| `ssoDomain` | string |
| `ssoDomains` | Tableau de string |
| `trustedProxies` | Tableau de string |

### webservice.ShareLink

| Champ | Type |
| --- | --- |
| `expiresAt` | Heure (RFC 3339) |
| `key` | string |
| `maxUses` | integer |
| `name` | string |
| `pathPrefix` | string |
| `token` | string |

### webservice.Site

| Champ | Type |
| --- | --- |
| `accessLog` | boolean |
| `adminPass` | boolean |
| `asnMode` | string |
| `asns` | Tableau de integer |
| `authOptional` | boolean |
| `basicAuth` | boolean |
| `cache` | `webservice.CacheConfig` |
| `cleanUrls` | boolean |
| `clientTimeouts` | `webservice.ClientTimeouts` |
| `compress` | boolean |
| `contentType` | string |
| `cors` | boolean |
| `countries` | Tableau de string |
| `countryMode` | string |
| `denyClose` | boolean |
| `disableKeepAlives` | boolean |
| `domains` | Tableau de string |
| `enable` | boolean |
| `errorPage` | `webservice.ErrorPageOptions` |
| `favicon` | string |
| `forwardAdminCookies` | boolean |
| `forwardAuth` | `webservice.ForwardAuth` |
| `forwardedHeaders` | boolean |
| `group` | string |
| `health` | `webservice.HealthCheck` |
| `identityHeaders` | Tableau de `webservice.IdentityHeader` |
| `insecureSkipVerify` | boolean |
| `ipDenyList` | Tableau de string |
| `ipDenySets` | Tableau de string |
| `ipList` | Tableau de string |
| `ipMode` | string |
| `ipSets` | Tableau de string |
| `keepPath` | boolean |
| `key` | string |
| `knock` | string |
| `knockGrant` | `webservice.KnockGrant` |
| `knockLan` | boolean |
| `knockLanCidrs` | Tableau de string |
| `lbPolicy` | string |
| `listDir` | boolean |
| `locations` | Tableau de `webservice.Location` |
| `loginStyle` | string |
| `name` | string |
| `notFoundPage` | string |
| `oauthUsers` | Tableau de string |
| `panel` | string |
| `passAuthCookies` | boolean |
| `preFilter` | `webservice.PreFilter` |
| `rateLimit` | `webservice.RateLimit` |
| `redirectCode` | integer |
| `redirectTo` | string |
| `remark` | string |
| `requestHeaders` | Tableau de string |
| `responseHeaders` | Tableau de string |
| `rewrites` | Tableau de `webservice.Rewrite` |
| `robots` | string |
| `robotsText` | string |
| `root` | string |
| `rules` | Tableau de `webservice.PathRule` |
| `sendProxyProtocol` | boolean |
| `shareLinks` | Tableau de `webservice.ShareLink` |
| `sharedUsers` | boolean |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `targets` | Tableau de string |
| `text` | string |
| `timeouts` | `webservice.BackendTimeouts` |
| `trustAuthUsers` | boolean |
| `trustBackendAuth` | boolean |
| `type` | string |
| `upstreamH2c` | boolean |
| `upstreamProxy` | string |
| `upstreamSniFromHost` | boolean |
| `useTargetHost` | boolean |
| `userHeader` | string |
| `userRoutes` | Tableau de `webservice.UserRoute` |
| `users` | Tableau de string |
| `waf` | string |
| `webAuth` | boolean |

### webservice.SiteBatchCountry

| Champ | Type |
| --- | --- |
| `countries` | Tableau de string |
| `mode` | string |

### webservice.SiteBatchOptions

| Champ | Type |
| --- | --- |
| `accessLog` | boolean |
| `compress` | boolean |
| `cors` | boolean |
| `country` | `webservice.SiteBatchCountry` |
| `denyClose` | boolean |
| `errorPage` | `webservice.ErrorPageStyle` |
| `forwardedHeaders` | boolean |
| `waf` | string |

### webservice.SiteBatchRequest

| Champ | Type |
| --- | --- |
| `action` | string |
| `domains` | Tableau de string |
| `from` | string |
| `move` | `webservice.SiteMoveTarget` |
| `options` | `webservice.SiteBatchOptions` |
| `sites` | Tableau de `webservice.SiteRef` |
| `to` | string |

### webservice.SiteBatchResult

| Champ | Type |
| --- | --- |
| `changed` | integer |
| `moved` | Tableau de `webservice.SiteMoved` |
| `unchanged` | integer |

### webservice.SiteCert

| Champ | Type |
| --- | --- |
| `domain` | string |
| `name` | string |
| `notAfter` | Heure (RFC 3339) |

### webservice.SiteMoveTarget

| Champ | Type |
| --- | --- |
| `after` | string |
| `before` | string |
| `group` | string |
| `listener` | string |

### webservice.SiteMoved

| Champ | Type |
| --- | --- |
| `from` | `webservice.SiteRef` |
| `to` | `webservice.SiteRef` |

### webservice.SiteRef

| Champ | Type |
| --- | --- |
| `listener` | string |
| `site` | string |

### webservice.SiteSharedUsers

| Champ | Type |
| --- | --- |
| `disableAuth` | boolean |
| `listener` | string |
| `sharedUsers` | boolean |
| `site` | string |

### webservice.SiteStatsView

| Champ | Type |
| --- | --- |
| `blocked` | Table de correspondance de integer |
| `bytesOut` | integer |
| `series` | Tableau de `webservice.Point` |
| `status` | Table de correspondance de integer |
| `topCountries` | Tableau de `webservice.TopItem` |
| `topIps` | Tableau de `webservice.TopItem` |
| `upstreams` | Tableau de `webservice.UpstreamStatus` |

### webservice.SiteTemplateView

| Champ | Type |
| --- | --- |
| `key` | string |
| `listener` | string |
| `listenerName` | string |
| `name` | string |
| `omitted` | Tableau de string |
| `site` | Table de correspondance de Tous |

### webservice.SunPanelIconStats

| Champ | Type |
| --- | --- |
| `builtin` | integer |
| `fallback` | integer |
| `iconify` | integer |
| `inline` | integer |
| `remote` | integer |
| `text` | integer |

### webservice.SunPanelImportResult

| Champ | Type |
| --- | --- |
| `appVersion` | string |
| `format` | string |
| `groups` | integer |
| `icons` | `webservice.SunPanelIconStats` |
| `links` | Tableau de `webservice.PanelLink` |
| `notes` | Tableau de `webservice.SunPanelNote` |
| `total` | integer |

### webservice.SunPanelNote

| Champ | Type |
| --- | --- |
| `group` | string |
| `kind` | string |
| `name` | string |
| `value` | string |

### webservice.TopItem

| Champ | Type |
| --- | --- |
| `count` | integer |
| `key` | string |

### webservice.TopoAction

| Champ | Type |
| --- | --- |
| `id` | string |
| `kind` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |

### webservice.TopoIP

| Champ | Type |
| --- | --- |
| `active` | integer |
| `activeAt` | Table de correspondance de integer |
| `ip` | string |
| `last` | integer |
| `nodes` | Tableau de string |

### webservice.TopoListener

| Champ | Type |
| --- | --- |
| `actions` | Tableau de `webservice.TopoAction` |
| `active` | integer |
| `enable` | boolean |
| `error` | string |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `id` | string |
| `key` | string |
| `listenIp` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `proxyProtocol` | boolean |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `sites` | Tableau de `webservice.TopoSite` |
| `tls` | boolean |

### webservice.TopoPath

| Champ | Type |
| --- | --- |
| `active` | integer |
| `bytes` | integer |
| `id` | string |
| `kind` | string |
| `prefix` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `target` | string |

### webservice.TopoSite

| Champ | Type |
| --- | --- |
| `accessLog` | boolean |
| `active` | integer |
| `blocked` | Table de correspondance de integer |
| `closed` | integer |
| `default` | boolean |
| `domains` | Tableau de string |
| `enable` | boolean |
| `errors` | integer |
| `group` | string |
| `guards` | Tableau de string |
| `id` | string |
| `key` | string |
| `name` | string |
| `paths` | Tableau de `webservice.TopoPath` |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `status` | Table de correspondance de integer |
| `target` | string |
| `type` | string |
| `upstreams` | Tableau de `webservice.TopoUpstream` |

### webservice.TopoUpstream

| Champ | Type |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `id` | string |
| `match` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.TopologyView

| Champ | Type |
| --- | --- |
| `active` | integer |
| `enabled` | boolean |
| `focus` | string |
| `ipTotal` | integer |
| `ipTruncated` | boolean |
| `ips` | Tableau de `webservice.TopoIP` |
| `listeners` | Tableau de `webservice.TopoListener` |
| `rate` | `webservice.Rate` |
| `replay` | `webservice.ReplayMeta` |
| `requests` | integer |
| `series` | Tableau de `webservice.RatePoint` |
| `seriesStep` | integer |
| `time` | integer |
| `window` | integer |

### webservice.UpstreamStatus

| Champ | Type |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `match` | string |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.UserRoute

| Champ | Type |
| --- | --- |
| `targets` | Tableau de string |
| `users` | Tableau de string |

### webservice.UserSite

| Champ | Type |
| --- | --- |
| `basicAuth` | boolean |
| `default` | boolean |
| `domains` | Tableau de string |
| `enable` | boolean |
| `forwardAuth` | boolean |
| `group` | string |
| `listener` | string |
| `listenerEnable` | boolean |
| `listenerName` | string |
| `name` | string |
| `otherAuth` | boolean |
| `port` | integer |
| `sharedUsers` | boolean |
| `site` | string |
| `tls` | boolean |
| `type` | string |
| `webAuth` | boolean |

### webservice.UsersRequest

| Champ | Type |
| --- | --- |
| `authUsers` | Tableau de `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Tableau de `webservice.SiteSharedUsers` |
| `ssoDomain` | string |
| `ssoDomains` | Tableau de string |

### webservice.UsersView

| Champ | Type |
| --- | --- |
| `authUsers` | Tableau de `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Tableau de `webservice.UserSite` |
| `ssoDomains` | Tableau de string |

### webservice.asnSearchResult

| Champ | Type |
| --- | --- |
| `items` | Tableau de `geoip.ASNResult` |
| `loaded` | boolean |
| `total` | integer |

### webservice.banRequest

| Champ | Type |
| --- | --- |
| `key` | string |
| `seconds` | integer |

### webservice.cachePurgeRequest

| Champ | Type |
| --- | --- |
| `listener` | string |
| `path` | string |
| `site` | string |

### webservice.cachePurgeResult

| Champ | Type |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |
| `removed` | integer |

### webservice.closeConnRequest

| Champ | Type |
| --- | --- |
| `banSeconds` | integer |
| `id` | string |
| `listener` | string |
| `site` | string |

### webservice.closeConnResult

| Champ | Type |
| --- | --- |
| `banKey` | string |
| `closed` | integer |

### webservice.diagnoseRequest

| Champ | Type |
| --- | --- |
| `domain` | string |
| `listener` | string |
| `publicIps` | Tableau de string |
| `site` | string |

### webservice.geoipDownload

| Champ | Type |
| --- | --- |
| `proxy` | string |
| `url` | string |

### webservice.totpRequest

| Champ | Type |
| --- | --- |
| `name` | string |

### webservice.totpResponse

| Champ | Type |
| --- | --- |
| `secret` | string |
| `url` | string |

### webterminal.Connection

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `local` | `webterminal.LocalConfig` |
| `name` | string |
| `quickAccessDirs` | Tableau de string |
| `remark` | string |
| `ssh` | `webterminal.SSHConfig` |
| `telnet` | `webterminal.TelnetConfig` |
| `type` | string |

### webterminal.Credential

| Champ | Type |
| --- | --- |
| `authType` | string |
| `enable` | boolean |
| `key` | string |
| `keyFile` | string |
| `name` | string |
| `passphrase` | string |
| `password` | string |
| `privateKey` | string |
| `remark` | string |
| `username` | string |

### webterminal.LocalConfig

| Champ | Type |
| --- | --- |
| `env` | Table de correspondance de string |
| `shell` | string |
| `workDir` | string |

### webterminal.Proxy

| Champ | Type |
| --- | --- |
| `enabled` | boolean |
| `host` | string |
| `password` | string |
| `port` | integer |
| `type` | string |
| `username` | string |

### webterminal.SSHConfig

| Champ | Type |
| --- | --- |
| `authType` | string |
| `credentialKey` | string |
| `host` | string |
| `hostKey` | string |
| `hostKeyType` | string |
| `keepAlive` | integer |
| `keyFile` | string |
| `passphrase` | string |
| `password` | string |
| `port` | integer |
| `privateKey` | string |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |
| `workDir` | string |

### webterminal.TelnetConfig

| Champ | Type |
| --- | --- |
| `host` | string |
| `password` | string |
| `port` | integer |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |

### wireguard.Instance

| Champ | Type |
| --- | --- |
| `addresses` | string |
| `autoFirewall` | boolean |
| `driver` | string |
| `enable` | boolean |
| `forward` | boolean |
| `group` | string |
| `ifName` | string |
| `key` | string |
| `listenPort` | integer |
| `masquerade` | boolean |
| `mtu` | integer |
| `name` | string |
| `peers` | Tableau de `wireguard.Peer` |
| `privateKey` | string |
| `publicEndpoint` | string |
| `remark` | string |

### wireguard.KeyPair

| Champ | Type |
| --- | --- |
| `privateKey` | string |
| `publicKey` | string |

### wireguard.Peer

| Champ | Type |
| --- | --- |
| `allowedIPs` | string |
| `clientAllowedIPs` | string |
| `clientDNS` | string |
| `enable` | boolean |
| `endpoint` | string |
| `keepalive` | integer |
| `name` | string |
| `presharedKey` | string |
| `privateKey` | string |
| `publicKey` | string |
| `remark` | string |

### wireguard.PeerConfigView

| Champ | Type |
| --- | --- |
| `config` | string |
| `name` | string |

### wireguard.PeerStatus

| Champ | Type |
| --- | --- |
| `endpoint` | string |
| `lastHandshake` | Heure (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `publicKey` | string |
| `rx` | integer |
| `tx` | integer |

### wireguard.StatusView

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `error` | string |
| `iface` | string |
| `key` | string |
| `kind` | string |
| `listenPort` | integer |
| `name` | string |
| `notes` | Tableau de string |
| `online` | integer |
| `peers` | Tableau de `wireguard.PeerStatus` |
| `publicKey` | string |
| `status` | string |

### wol.AgentInfo

| Champ | Type |
| --- | --- |
| `addr` | string |
| `host` | string |
| `lastSeen` | integer |
| `online` | boolean |
| `os` | string |
| `since` | integer |
| `version` | string |

### wol.BemfaSettings

| Champ | Type |
| --- | --- |
| `enable` | boolean |
| `uid` | string |

### wol.BemfaStatus

| Champ | Type |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `since` | integer |
| `topics` | integer |

### wol.Device

| Champ | Type |
| --- | --- |
| `agentToken` | string |
| `bemfaTopic` | string |
| `broadcastIps` | Tableau de string |
| `checkAddr` | string |
| `checkMode` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `macs` | Tableau de string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `repeat` | integer |
| `shutdownCommand` | string |
| `shutdownConn` | string |
| `shutdownHttp` | `wol.HTTPAction` |
| `shutdownMode` | string |

### wol.HTTPAction

| Champ | Type |
| --- | --- |
| `body` | string |
| `headers` | Tableau de string |
| `insecure` | boolean |
| `method` | string |
| `url` | string |

### wol.SSHTarget

| Champ | Type |
| --- | --- |
| `host` | string |
| `key` | string |
| `name` | string |
| `trusted` | boolean |

### wol.bemfaView

| Champ | Type |
| --- | --- |
| `settings` | `wol.BemfaSettings` |
| `status` | `wol.BemfaStatus` |

### wol.powerRequest

| Champ | Type |
| --- | --- |
| `action` | string |

### wol.shutdownResult

| Champ | Type |
| --- | --- |
| `output` | string |

