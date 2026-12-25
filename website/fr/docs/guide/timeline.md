# Chronologie des incidents et instances favorites

## Chronologie des incidents {#timeline}

Quand quelque chose tombe en panne, la première question est ce qui est arrivé à cet objet auparavant. La chronologie des incidents fusionne les sources ci-dessous en un seul historique chronologique par objet. Elle se trouve dans la barre latérale, « Supervision et diagnostic → Journaux », onglet « Chronologie des incidents » (route `/logs/timeline`) :

| Source | Contenu |
| --- | --- |
| Modifications de configuration | L'objet, l'action (créé, modifié, supprimé, activé, désactivé) et les noms des champs modifiés |
| Événements d'alerte | Événements publiés par les modules : alertes de performance, échecs de certificats et de DDNS, blocages de la protection contre les intrusions |
| Audit | Connexions, modifications et accès sensibles, voir [Audit et historique de configuration](/fr/docs/guide/audit) |
| Journaux d'exécution | Fusionne le journal du module sélectionné ; sans module sélectionné, fusionne tous les modules accessibles |
| Surveillance de disponibilité | Pannes et rétablissements des moniteurs, voir [Surveillance de disponibilité](/fr/docs/modules/uptime) |

### Identification des objets

Les objets sont identifiés par un chemin « nom de liste/clé stable ». Par exemple, un site sous un listener du service web est `listeners/<clé du listener>/sites/<clé du site>`. Deux sites de même nom dans deux listeners restent distinguables : l'interface affiche le nom parent et l'ID. Les objets supprimés restent sélectionnables pour consulter leur historique.

### Ce qui est enregistré

- Une modification de configuration conserve seulement l'objet, l'action et les noms des champs modifiés, jamais leurs valeurs ; les mots de passe et les jetons n'entrent donc pas dans la chronologie ;
- Les champs d'événements qui ressemblent à des identifiants sont retirés ;
- Les événements très fréquents, comme les blocages du WAF, sont enregistrés au plus 30 fois par type et par minute ; l'excédent est seulement compté.

Les heures s'affichent dans le fuseau horaire de l'instance, que la page indique.

### Fusion des journaux d'exécution

Par défaut, les journaux d'exécution ne reprennent que le niveau avertissement et supérieur ; vous pouvez passer explicitement à « Info et supérieur » ou « Débogage et supérieur » dans les filtres. Lorsqu'un module est sélectionné, au plus 200 entrées sont prises par module ; sans module sélectionné, au plus 50 entrées sont prises pour chacun des modules en lecture autorisée. Un bandeau en haut de la chronologie indique combien de modules ont été interrogés, le niveau minimal, la limite par module et si cette limite a été atteinte, pour éviter de confondre un résultat vide avec l'absence de problème. Les écouteurs et sites du Service Web sont associés précisément par écouteur ; les autres objets sont associés par ID stable présent dans le journal, les journaux plus anciens sans ID étant rattachés par nom de source, ce que l'interface signale. Chaque journal d'exécution, modification ou événement propose « Enregistrements bruts » pour ouvrir le journal brut de ce module dans les 2 minutes avant et après (heure absolue, dans le même fuseau horaire que cette page) ; une modification de configuration propose « Version de configuration correspondante » pour aller à l'historique de configuration et se positionner sur la version la plus proche. Les journaux d'audit et d'exécution sont fusionnés au moment de la requête et ne sont pas stockés deux fois.

### Autorisations

| Identité | Contenu visible |
| --- | --- |
| Administrateur | Tout, y compris les enregistrements d'audit et l'opérateur et l'IP source des modifications |
| Compte en lecture seule | Modifications et événements, sans enregistrements d'audit ni opérateurs |
| Jeton d'API | Exige `logs:read` et ne voit que les modules qu'il peut lire |

Les échecs de connexion à l'administration, les blocages et autres événements d'authentification contiennent l'IP source et le nom d'utilisateur tenté : seuls les administrateurs les voient. Les échecs de connexion aux services de fichiers (WebDAV, FTP, SMB) relèvent des utilisateurs partagés et suivent leur droit de lecture.

### Conservation

Les enregistrements de modifications et d'événements sont stockés dans `timeline/` du répertoire de configuration, découpés par jour, pendant 30 jours au plus et 32 Mio au total.

### Points d'accès

| Point d'accès | Description |
| --- | --- |
| `GET /api/logs/timeline` | Interroge la chronologie d'un objet |
| `GET /api/logs/timeline/objects` | Liste les objets sélectionnables |

## Instances favorites {#instances}

Lorsque vous gérez plusieurs instances Gately, « Supervision et diagnostic → Instances favorites » (route `/instances`) conserve leurs adresses d'administration avec un alias, un groupe et une note. Recherchez puis appuyez sur Entrée pour en ouvrir une dans un nouvel onglet.

- Par défaut, seuls l'adresse et l'alias sont enregistrés. L'association de l'état enregistre aussi un jeton en lecture seule, qu'aucun point d'accès ne renvoie ;
- L'adresse doit être en http ou https et ne peut contenir ni nom d'utilisateur, ni mot de passe, ni paramètres de requête, ce qui évite de stocker des jetons dans la configuration ;
- Les données sont dans le fichier de configuration local `instances.json`, 100 entrées au maximum ;
- Les comptes en lecture seule et les jetons de lecture ne voient que le schéma et l'hôte de chaque adresse ; le chemin (éventuellement l'entrée sécurisée de l'autre instance) est masqué ;
- Point d'accès : `GET/PUT /api/instances`, `GET /api/instances/status`, `PUT/DELETE /api/instances/{key}/binding`.

### Résumé de l'état {#instance-status}

Une fois un jeton en lecture seule associé, la carte affiche le processeur, la mémoire, le disque, les débits réseau, la version, les modules en erreur et l'état d'EasyTier et de Tailscale avec leur nombre de nœuds.

1. Sur la page « Jetons d'API » de l'autre instance, créez un jeton avec l'autorisation de lecture « État du système ». Pour voir les réseaux maillés, ajoutez la lecture d'EasyTier et de Tailscale.
2. Sur cette machine, cliquez sur « Associer l'état » dans la carte et saisissez le jeton. Les jetons avec droit d'écriture sont refusés.

- La connexion est à sens unique : cette machine lit toutes les 10 secondes tant que la page est ouverte, et l'autre instance n'enregistre ni son adresse ni ses identifiants ;
- Une adresse d'un réseau maillé comme Tailscale ou EasyTier est recommandée. Les adresses publiques demandent une confirmation et HTTPS avec un certificat valide ; la vérification ne peut être ignorée que pour les adresses privées ;
- Les proxys système ne sont pas utilisés et les redirections ne sont pas suivies : le jeton n'est envoyé qu'à l'adresse associée. Changer le schéma, l'hôte ou le port dissocie l'instance ;
- Le jeton est enregistré en clair dans `instances.json` et inclus dans les sauvegardes. Supprimez-le sur l'autre instance lorsqu'il n'est plus utile ;
- L'association à sens unique ne modifie pas l'accessibilité réseau. Continuez à utiliser les ACL Tailscale ou un pare-feu pour empêcher les serveurs publics d'atteindre vos appareils internes ;
- Les anciennes versions ne peuvent pas lister les autorisations du jeton ; un message vous demande alors de les vérifier ;
- La page ne fait que lire l'état et ne propose aucune opération à distance. Pour être alerté d'une panne, ajoutez l'adresse de l'autre instance à la surveillance de disponibilité.
