# Surveillance de disponibilité

La surveillance de disponibilité contrôle périodiquement des adresses HTTP/HTTPS, des ports TCP et la joignabilité ICMP d'hôtes, enregistre chaque résultat ainsi que la disponibilité sur 24 heures, et envoie des avis via le [Centre de notifications](/fr/docs/modules/notify) lorsqu'une cible tombe ou se rétablit. La page d'administration se trouve dans la barre latérale, groupe « Supervision et diagnostic » → « Surveillance de disponibilité ». Les compilations personnalisées peuvent omettre le module (tag `no_uptime`, voir [Compilation personnalisée](/fr/docs/modules/#custom-build)).

Le module est désactivé par défaut. L'échantillonnage démarre lorsque l'interrupteur « Activation » en haut de la page est activé.

## Types de moniteurs

| Type | Contrôle effectué |
| --- | --- |
| HTTP / HTTPS | Envoie une requête GET ou HEAD ; un code d'état dans la plage attendue (par exemple `200-399`) compte comme un succès. Un mot-clé du corps (à trouver dans le corps de la réponse, GET uniquement) et l'ignorance de la vérification du certificat sont facultatifs |
| TCP | Une connexion réussie à `hôte:port` compte comme un succès |
| ICMP | Envoie un ping à l'hôte. L'envoi d'ICMP exige une autorisation système ; sans elle, le contrôle échoue et la raison est indiquée |

## Paramètres de contrôle

| Champ | Description |
| --- | --- |
| Intervalle | De 10 secondes à 1 jour, 60 secondes par défaut |
| Délai d'attente | De 1 à 60 secondes, 10 par défaut, inférieur à l'intervalle |
| Échecs consécutifs | 2 par défaut. La cible est déclarée en panne seulement après ce nombre d'échecs d'affilée ; un seul succès la rétablit |

Les contrôles d'un même moniteur ne se chevauchent jamais. « Contrôler maintenant » lance un moniteur immédiatement. Pendant l'édition, « Tester » exécute une fois le contenu actuel du formulaire (les points d'accès de contrôle immédiat et de test n'acceptent que les sessions connectées ; les jetons d'API ne peuvent pas les appeler). Pour la même raison, les jetons d'API ne peuvent ni créer ni copier de moniteurs, ni modifier leur type, leur cible, la méthode de requête, les codes d'état attendus, le mot-clé ou la vérification du certificat. Les autres réglages (nom, intervalle, notifications), l'activation, la désactivation et la suppression restent possibles.

## Paramètres globaux

| Paramètre | Valeur par défaut | Maximum |
| --- | --- | --- |
| Contrôles simultanés | 4 | 32 |
| Jours de conservation des échantillons | 7 | 90 |
| Limite de stockage | 64 Mo | 1024 Mo |

Jusqu'à 200 moniteurs et 100 fenêtres de maintenance sont autorisés. Les échantillons sont stockés dans `uptime/` du répertoire de configuration. Après un redémarrage, le dernier état est restauré et les cibles toujours en panne ne déclenchent pas une seconde alerte.

## Alertes

Les changements d'état publient les événements `uptime.down` et `uptime.up`, que le Centre de notifications envoie selon ses règles : cochez ces deux événements dans une règle de notification. Les notifications peuvent être désactivées par moniteur ; les changements d'état sont alors seulement enregistrés.

Lorsque le Centre de notifications n'est pas compilé ou est désactivé, la page l'indique et les changements d'état apparaissent uniquement dans la [chronologie des incidents](/fr/docs/guide/timeline).

## Fenêtres de maintenance

Les fenêtres de maintenance couvrent les arrêts planifiés et peuvent cibler une partie des moniteurs. Trois planifications existent :

- Unique : une heure de début et une heure de fin ;
- Quotidienne : une heure de début `HH:MM` (dans le fuseau horaire de l'instance) et une durée en minutes ;
- Hebdomadaire : les paramètres quotidiens plus les jours de la semaine.

Pendant une fenêtre, l'échantillonnage et l'enregistrement continuent. Les échantillons sont marqués « en maintenance », exclus de la disponibilité sur 24 heures, et aucune alerte n'est envoyée. À la fin de la fenêtre, si l'état du moniteur diffère du dernier état notifié (par exemple toujours en panne), un avis est envoyé.

## Lien avec la chronologie des incidents

Les détails d'un moniteur renvoient à ses entrées dans la [chronologie des incidents](/fr/docs/guide/timeline), et ses pannes et rétablissements sont fusionnés dans la chronologie de l'objet correspondant.

## API

Les points d'accès pour lire et modifier les moniteurs et les fenêtres de maintenance figurent dans la [référence de l'API](/fr/docs/reference/api-reference).
