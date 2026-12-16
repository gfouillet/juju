# Éligibilité des tests d’intégration au provider fake

Audit du 16 décembre 2026, sur la copie de travail Juju 4.0 basée sur `89c127ef7b`. Chaque verdict dépend du composant qui produit le résultat observé par le test sous `juju bootstrap fake`.

**276 entrées dans 49 suites.** Les 184 scripts shell des suites ont été inventoriés. Le tableau couvre tous les `run_*` définis dans `tests/suites/*/*.sh` et les `test_*` terminaux qui exécutent directement un scénario. Les enveloppes qui groupent plusieurs cas se lisent via leur `task.sh`. Les variantes d’un même cas (bases, régions, données d’entrée) restent sur une seule ligne. Les tests Go et les programmes de support de `tests/tools` sont hors périmètre.

| Verdict | Critère | Entrées inventoriées | Cas des suites enregistrées¹ |
| --- | --- | ---: | ---: |
| **Validé** | Assertion passée sur fake dans les essais documentés. | 66 | 66 |
| **À essayer** | Compatible à la lecture, passage complet à confirmer. | 1 | 1 |
| **À adapter** | Blocage observé, adaptation identifiée ou fidélité de l’assertion à établir. | 8 | 8 |
| **Réel** | La garantie du cas dépend du vrai substrat, du logiciel dans la machine ou d’un service externe déployé. | 146 | 128 |
| **Sans contrôleur** | L’assertion se déroule dans le client, le catalogue, le compilateur ou l’outil local. Un bootstrap éventuel vient du runner. | 38 | 36 |
| **Hors décompte** | Préparation, nettoyage, cas désactivé ou vide. | 17 | 0 |
| **Total** | | **276** | **239** |

¹ La dernière colonne retient les 43 suites de `TEST_NAMES`, enlève les entrées hors décompte et cinq sous-vérifications déjà comptées chez leur appelant. Elle inclut les cas conditionnels à un cloud ou à une dépendance. Les six répertoires hors de cette liste ont leur propre section. Ce total mesure le périmètre du code, pas celui d’un job LXD particulier. [Sélection des suites](../../main.sh#L45).

## Essais ciblés et ordre de migration

- Les 36 cas ajoutés aux 30 déjà validés se rejouent avec `tests/tools/fake-provider/run-extended-tests.sh`. Le lanceur vérifie le marqueur individuel de chaque sous-test. Les mesures comparatives publiées pour 30 cas portent sur la sélection initiale.
- Les cas `cli/run_block_remove_object` et `cli/run_block_all` ont aussi été rejoués sur LXD. Le vrai subordonné ntp atteint idle sur ce parcours. Un essai avec un modèle actif a également vérifié que changer le tracing sur fake conserve l’identifiant d’instance d’une machine, permet d’ajouter une seconde unité idle et laisse détruire le modèle et le contrôleur.
- Les huit cas encore « À adapter » restent sur LXD. Le bundle avec subordonnés, les subordonnés récursifs et les six cas d’intégrité CMR vérifient la création, l’affectation ou le nettoyage de relations réelles.
- Le jeu de référence comprend 5 cas CLI, 3 de modèle et 7 utilisateur, plus le déploiement simple de `ubuntu-lite`. Le benchmark fake/LXD de **53,28 s / 311,88 s** porte uniquement sur les 15 premiers, à raison de trois runs par provider. [Mesures et protocole](README.md#same-optimized-build-on-fake-and-lxd).
- Sur le build local 4.0.18, cette passe a revérifié les deux téléchargements négatifs de `charmhub`, les cas `deploy_specific_series` et `deploy_revision_fail`, ainsi que `cli/run_diff_bundle_reflexive`. Le cas `run_controller_clouds` a réussi isolément et dans la suite groupée. Il y laisse le cloud `my-ec2` enregistré, après quoi la création du modèle de `run_diff_bundle_reflexive` échoue car le cloud est ambigu. Le diff passe sur un contrôleur neuf. Choisir explicitement le cloud au prochain `add-model` ou retirer le cloud de test avant de regrouper ces cas.
- **Provisioning et statut.** Lors du premier audit, la machine pouvait rester en attente avec `no suitable API server address to pick from`. Le bootstrap fake attend désormais que l’API annonce l’adresse de la machine 0. Sur le build corrigé, les cas `run_provisioning_with_resource_tags`, `run_provisioning_with_image_stream`, `run_provisioning_controller_model` et `run_status_filters` ont chacun passé leurs assertions et détruit leur contrôleur.
- **Clés SSH et relations.** `authorized_keys/run_user_ssh_keys` a réussi, imports GitHub et Launchpad compris. Le prochain essai sans extension des agents est `relations/run_relation_implicit_endpoint`, qui observe dans status quel endpoint est choisi, puis supprimé. La suite exige charmcraft pour empaqueter les deux charms locaux, avec les dépendances propres à son environnement de build.

Le contrôleur, ses façades API et sa base sont réels. Les machines de workload n’ont ni système invité ni SSH. Pour les charms de test pris en charge, l’agent attend la disponibilité de l’archive, enregistre la révision assignée par le contrôleur, puis rapporte active/idle. Il suit aussi les changements de révision. Elle marque les autres charms blocked et ne lance aucun hook. [Simulation des agents](../../../cmd/jujud-controller/agent/agents_fakeprovider.go#L170) · [Bootstrap du runner](../../includes/fake-provider.sh#L29).

Un cas isolé se reproduit depuis la racine du dépôt avec le client du build sur le PATH.

```sh
cd tests
./main.sh -p fake machine run_provisioning_parallel_machines
```

## Inventaire par suite

La colonne source pointe vers la définition du scénario. « Hors TEST_NAMES » signale un répertoire absent de la liste des suites parcourues par défaut.

### actions

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_actions_params` | Réel | Le résultat et la validation des paramètres passent par une action exécutée sur l’unité. | [run_actions.sh:4](../../suites/actions/run_actions.sh#L4) |

### agents

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_charmhub_charmrevisionupdater` | Validé | Le vrai worker détecte une nouvelle révision Ubuntu et la publie dans can-upgrade-to. | [key_workers_run.sh:1](../../suites/agents/key_workers_run.sh#L1) |

### appdata

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_appdata_basic` | Réel | Vérifie les données de relation produites par les charms, jusque dans un fichier lu par SSH. | [appdata.sh:1](../../suites/appdata/appdata.sh#L1) |

### authorized_keys

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_bootstrap_authorized_keys_loaded` | Validé | Bootstrap dédié avec clé explicite. Vérifie sa présence, celle de la clé Juju et l’exclusion de la clé personnelle. | [bootstrap.sh:9](../../suites/authorized_keys/bootstrap.sh#L9) |
| `run_bootstrap_authorized_keys_default` | Validé | Bootstrap avec HOME et magasin Juju isolés. Vérifie les empreintes des clés SSH par défaut et Juju. | [bootstrap.sh:61](../../suites/authorized_keys/bootstrap.sh#L61) |
| `run_machine_ssh` | Réel | Vérifie la propagation de la clé jusque sur une machine joignable en SSH. | [machine.sh:1](../../suites/authorized_keys/machine.sh#L1) |
| `run_user_ssh_keys` | Validé | Ajout, import et retrait d’empreintes via l’API du modèle. Les imports GitHub et Launchpad gardent leur dépendance réseau. | [user.sh:1](../../suites/authorized_keys/user.sh#L1) |

### bootstrap

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_simplestream_metadata` | Réel | Démarre explicitement sur LXD depuis un serveur de métadonnées et déploie une unité avec les binaires sélectionnés. | [streams.sh:1](../../suites/bootstrap/streams.sh#L1) |

### caasadmission

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `test_controller_model_admission` | Réel | Teste l’admission Kubernetes avec un compte de service et un jeton dans le namespace du contrôleur. | [admission.sh:1](../../suites/caasadmission/admission.sh#L1) |
| `test_new_model_admission` | Réel | Vérifie l’admission dans le namespace créé pour un nouveau modèle avec kubectl. | [admission.sh:84](../../suites/caasadmission/admission.sh#L84) |
| `test_model_chicken_and_egg` | Réel | Supprime le service modeloperator puis modifie le déploiement via l’API Kubernetes. | [admission.sh:170](../../suites/caasadmission/admission.sh#L170) |

### charmhub

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_charmhub_download` | Validé | Télécharge une archive Charmhub, la redéploie localement et attend active/idle. | [download.sh:1](../../suites/charmhub/download.sh#L1) |
| `run_charmhub_download_with_resources` | Réel | Le charm déployé doit lire la ressource et publier son architecture dans son message de statut. | [download.sh:18](../../suites/charmhub/download.sh#L18) |
| `run_charmstore_download` | Validé | Rejet du préfixe cs: par download. L’assertion peut également tourner sans contrôleur. | [download.sh:35](../../suites/charmhub/download.sh#L35) |
| `run_unknown_download` | Validé | Vérifie l’erreur Charmhub pour un nom absent. Le modèle sert seulement à la préparation du scénario. | [download.sh:49](../../suites/charmhub/download.sh#L49) |
| `run_charmhub_find_specific` | Sans contrôleur | Recherche d’une entrée nommée dans le catalogue Charmhub. | [find.sh:1](../../suites/charmhub/find.sh#L1) |
| `run_charmhub_find_all` | Sans contrôleur | Vérifie les résultats de la recherche générale sur Charmhub. | [find.sh:8](../../suites/charmhub/find.sh#L8) |
| `run_charmhub_find_json` | Sans contrôleur | Vérifie le format JSON de la recherche. | [find.sh:15](../../suites/charmhub/find.sh#L15) |
| `run_charmhub_find_not_matching` | Sans contrôleur | Vérifie le résultat d’une recherche sans correspondance. | [find.sh:23](../../suites/charmhub/find.sh#L23) |
| `run_charmstore_find` | Sans contrôleur | Vérifie le traitement du préfixe Charm Store par find. | [find.sh:29](../../suites/charmhub/find.sh#L29) |
| `run_charmhub_info` | Sans contrôleur | Vérifie les champs publics retournés par info. | [info.sh:1](../../suites/charmhub/info.sh#L1) |
| `run_charmhub_info_config` | Sans contrôleur | Vérifie la présence de la configuration demandée avec --config. | [info.sh:19](../../suites/charmhub/info.sh#L19) |
| `run_charmhub_info_json` | Sans contrôleur | Lit le type d’une option dans le JSON du catalogue. | [info.sh:37](../../suites/charmhub/info.sh#L37) |
| `run_charmstore_info` | Sans contrôleur | Vérifie le rejet d’un identifiant Charm Store par info. | [info.sh:43](../../suites/charmhub/info.sh#L43) |

### ck

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_deploy_ck` | Réel | Déploie Charmed Kubernetes et attend un véritable cluster opérationnel. | [ck.sh:3](../../suites/ck/ck.sh#L3) |
| `run_deploy_caas_workload` | Réel | Enregistre le cluster produit par le premier cas et y déploie une application CAAS. | [ck.sh:80](../../suites/ck/ck.sh#L80) |

### cli

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_block_destroy_model` | Validé | Vérifie le code de sortie et le motif du refus, puis autorise la destruction. | [block.sh:1](../../suites/cli/block.sh#L1) |
| `run_block_remove_object` | Validé | Vérifie les refus, les lectures et la reprise des opérations. Le scénario LXD conserve aussi l’attente du subordonné ntp idle. | [block.sh:17](../../suites/cli/block.sh#L17) |
| `run_block_all` | Validé | Vérifie les refus, les lectures et la reprise des opérations. Le scénario LXD conserve aussi l’attente du subordonné ntp idle. | [block.sh:54](../../suites/cli/block.sh#L54) |
| `run_diff_bundle_reflexive` | Validé | Déploie le bundle puis compare réellement les options numériques au modèle. Requiert un modèle pouvant être créé sans ambiguïté. | [diff_bundle.sh:1](../../suites/cli/diff_bundle.sh#L1) |
| `run_show_clouds` | Sans contrôleur | Liste les clouds depuis un magasin client de test. | [display_clouds.sh:1](../../suites/cli/display_clouds.sh#L1) |
| `run_assess_clouds` | Sans contrôleur | Charge les définitions de clouds du client et interroge show-cloud. | [display_clouds.sh:48](../../suites/cli/display_clouds.sh#L48) |
| `run_controller_clouds` | Validé | Enregistre un second cloud via l’API et relit sa définition et ses droits. Effet sur le cas suivant si le contrôleur est partagé. | [display_clouds.sh:115](../../suites/cli/display_clouds.sh#L115) |
| `test_local_charms` | Hors décompte | Enveloppe vide, aucune assertion. | [local_charms.sh:4](../../suites/cli/local_charms.sh#L4) |
| `run_model_config_isomorphic` | Hors décompte | Appel commenté pendant la transition default-series/default-base. Le round-trip de configuration relève de l’API. | [model_config.sh:1](../../suites/cli/model_config.sh#L1) |
| `run_model_config_cloudinit_userdata` | Validé | Écriture et lecture de cloudinit-userdata, y compris le masquage dans la sortie CLI. | [model_config.sh:14](../../suites/cli/model_config.sh#L14) |
| `run_model_constraints` | Validé | Écriture et lecture des contraintes du modèle via le contrôleur. | [model_constraints.sh:1](../../suites/cli/model_constraints.sh#L1) |
| `run_model_defaults_isomorphic` | Validé | Exporte puis réimporte les valeurs par défaut du cloud. | [model_defaults.sh:1](../../suites/cli/model_defaults.sh#L1) |
| `run_model_defaults_cloudinit_userdata` | Validé | Vérifie la représentation YAML de cloudinit-userdata. | [model_defaults.sh:9](../../suites/cli/model_defaults.sh#L9) |
| `run_model_defaults_boolean` | Validé | Vérifie la valeur booléenne et son origine dans plusieurs formats. | [model_defaults.sh:25](../../suites/cli/model_defaults.sh#L25) |
| `run_model_defaults_region_aws` | Validé | Teste le défaut régional avec --region, pour fake/dummy-region sur fake et aws/ca-central-1 sur EC2. | [model_defaults.sh:36](../../suites/cli/model_defaults.sh#L36) |
| `run_unregister` | Sans contrôleur | Construit controllers.yaml, désenregistre l’entrée locale puis vérifie le magasin client. | [unregister.sh:1](../../suites/cli/unregister.sh#L1) |

### cloud_azure

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_auto_managed_identity` | Réel | Vérifie l’identité managée créée par Azure pour le contrôleur. | [managed_identity.sh:37](../../suites/cloud_azure/managed_identity.sh#L37) |
| `run_custom_managed_identity` | Réel | Crée une identité et des droits Azure puis vérifie leur utilisation au bootstrap. | [managed_identity.sh:46](../../suites/cloud_azure/managed_identity.sh#L46) |
| `run_cleanup_azure` | Hors décompte | Callback de nettoyage des ressources et rôles Azure. | [managed_identity.sh:92](../../suites/cloud_azure/managed_identity.sh#L92) |
| `run_storage_account_type` | Réel | Vérifie les types de disques Azure du contrôleur et des machines auprès de l’API Azure. | [storage_account_type.sh:178](../../suites/cloud_azure/storage_account_type.sh#L178) |

### cloud_gce (hors TEST_NAMES)

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_create_storage_pool` | Réel | Lit avec gcloud le type du disque créé à partir du pool GCE. | [create_storage_pool.sh:1](../../suites/cloud_gce/create_storage_pool.sh#L1) |
| `run_deploy_gpu_instance` | Réel | Demande une instance GPU GCE et attend son démarrage. | [deploy_gpu_instance.sh:1](../../suites/cloud_gce/deploy_gpu_instance.sh#L1) |
| `run_instance_type_arch` | Réel | Vérifie une incompatibilité architecture/type d’instance du catalogue GCE. | [instance_type_arch.sh:1](../../suites/cloud_gce/instance_type_arch.sh#L1) |
| `run_pro_images` | Réel | Vérifie par SSH l’attachement Ubuntu Pro de l’image provisionnée. | [pro_images.sh:1](../../suites/cloud_gce/pro_images.sh#L1) |
| `run_root_disk_source` | Réel | Vérifie les types de disques racines acceptés, refusés et effectivement créés par GCE. | [root_disk_source.sh:69](../../suites/cloud_gce/root_disk_source.sh#L69) |
| `run_serviceaccount_credential` | Réel | Compare le compte de service du projet Google aux credentials du contrôleur. | [service_account.sh:1](../../suites/cloud_gce/service_account.sh#L1) |

### cmr

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_cmr_clean_teardown` | À adapter | Vérifie le nettoyage des tables après retrait normal. Dépend des charms source/sink idle et d’une lecture Dqlite par SSH sur le contrôleur. | [cmr_integrity.sh:203](../../suites/cmr/cmr_integrity.sh#L203) |
| `run_cmr_force_remove_relation` | À adapter | Retrait forcé côté consommateur. Conserver les vérifications Dqlite, remplacer leur accès SSH et traiter l’attente des unités. | [cmr_integrity.sh:250](../../suites/cmr/cmr_integrity.sh#L250) |
| `run_cmr_force_remove_relation_offer_side` | À adapter | Retrait forcé côté offre. Lit l’ID et les tables de relations par SSH et attend source/sink idle. | [cmr_integrity.sh:300](../../suites/cmr/cmr_integrity.sh#L300) |
| `run_cmr_consume_remove_reconsume` | À adapter | Consomme deux fois la même offre. Vérifie les compteurs et les tables des deux modèles par SSH après les transitions. | [cmr_integrity.sh:362](../../suites/cmr/cmr_integrity.sh#L362) |
| `run_cmr_destroy_consuming_model` | À adapter | Détruit le modèle consommateur puis lit par SSH les tables du modèle offrant. Les deux fixtures doivent atteindre idle. | [cmr_integrity.sh:440](../../suites/cmr/cmr_integrity.sh#L440) |
| `run_cmr_destroy_offering_model` | Réel | Maintient des unités occupées en lançant sleep avec juju exec pendant la destruction du modèle offrant. | [cmr_integrity.sh:512](../../suites/cmr/cmr_integrity.sh#L512) |
| `run_cmr_goal_state_missing_saas` | Réel | Exécute le hook tool goal-state dans l’unité après suppression d’un enregistrement distant. | [cmr_integrity.sh:581](../../suites/cmr/cmr_integrity.sh#L581) |
| `run_cmr_offer_removed_remotely` | À adapter | Vérifie en base le retrait distant de l’offre. Il faut conserver l’inspection Dqlite et établir la relation avec des fixtures admissibles. | [cmr_integrity.sh:661](../../suites/cmr/cmr_integrity.sh#L661) |
| `run_offer_consume` | Réel | Le changement de token côté source doit se traduire dans l’état du consommateur. | [offer_consume.sh:16](../../suites/cmr/offer_consume.sh#L16) |
| `run_offer_consume_same_app` | Réel | Vérifie les tokens phase-one et phase-two publiés par le charm distant après reconnexion. | [offer_consume.sh:85](../../suites/cmr/offer_consume.sh#L85) |
| `run_offer_consume_cross_controller` | Réel | Deux contrôleurs doivent communiquer et propager l’état applicatif issu du charm. | [offer_consume.sh:196](../../suites/cmr/offer_consume.sh#L196) |
| `run_offer_find_non_admin` | Validé | Vérifie les permissions réelles sur une offre publiée par le contrôleur. | [offer_consume.sh:280](../../suites/cmr/offer_consume.sh#L280) |
| `run_offer_find_external_user` | Validé | Authentifie l’utilisateur externe auprès du fournisseur d’identité de test et vérifie la visibilité de l’offre. | [offer_consume.sh:326](../../suites/cmr/offer_consume.sh#L326) |
| `run_offer_permissions` | Validé | Vérifie les permissions réelles sur une offre publiée par le contrôleur. | [offer_permissions.sh:15](../../suites/cmr/offer_permissions.sh#L15) |

### constraints

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_constraints_aws` | Réel | Compare l’AMI de la machine créée avec celle rapportée par AWS. | [constraints_aws.sh:1](../../suites/constraints/constraints_aws.sh#L1) |
| `test_gce_pro_image` | Réel | Sous-vérification GCE. Vérifie auprès de Google le disque source de l’image Pro. | [constraints_gce.sh:1](../../suites/constraints/constraints_gce.sh#L1) |
| `test_gce_image_id_constraint` | Réel | Sous-vérification GCE. Lit l’image effective via gcloud pour une contrainte image-id. | [constraints_gce.sh:57](../../suites/constraints/constraints_gce.sh#L57) |
| `run_constraints_gce` | Réel | Vérifie l’application des contraintes avec des images et disques Google réels. | [constraints_gce.sh:94](../../suites/constraints/constraints_gce.sh#L94) |
| `run_constraints_k8s` | Réel | Lit les requests/limits réellement appliqués au pod par Kubernetes. | [constraints_k8s.sh:1](../../suites/constraints/constraints_k8s.sh#L1) |
| `run_constraints_lxd` | Réel | Vérifie les caractéristiques retournées par LXD après allocation des machines. | [constraints_lxd.sh:1](../../suites/constraints/constraints_lxd.sh#L1) |
| `run_constraints_model_bootstrap` | Validé | Vérifie la mémoire demandée au bootstrap dans le modèle, l’application controller et le matériel déclaré par la machine 0. | [constraints_model.sh:5](../../suites/constraints/constraints_model.sh#L5) |
| `run_constraints_openstack` | Réel | Vérifie auprès d’OpenStack l’image utilisée par le serveur. | [constraints_openstack.sh:1](../../suites/constraints/constraints_openstack.sh#L1) |
| `run_constraints_vm` | Réel | Vérifie la taille de disque et les cœurs signalés par des VM effectivement provisionnées. | [constraints_vm.sh:1](../../suites/constraints/constraints_vm.sh#L1) |

### controller

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_controller_limit_access_in_ha` | Hors décompte | Appel HA commenté. Le scénario décrit un vrai filtrage des accès après ajout de contrôleurs. | [enable_ha.sh:52](../../suites/controller/enable_ha.sh#L52) |
| `run_enable_ha` | Réel | Vérifie l’ajout de machines de contrôle et la haute disponibilité. | [enable_ha.sh:85](../../suites/controller/enable_ha.sh#L85) |
| `run_limit_access` | Réel | Modifie des règles réseau AWS/GCE et vérifie que l’API devient effectivement inaccessible puis accessible. | [limit_access.sh:51](../../suites/controller/limit_access.sh#L51) |
| `run_metrics` | Validé | Collecte juju_apiserver_connections sur le socket d’introspection du contrôleur. | [metrics.sh:1](../../suites/controller/metrics.sh#L1) |
| `run_query_tracing_enabled` | Validé | Modifie la configuration du contrôleur et vérifie la valeur écrite dans le fichier agent.conf de la machine 0. | [query_tracing.sh:13](../../suites/controller/query_tracing.sh#L13) |
| `run_query_tracing_threshold` | Validé | Modifie la configuration du contrôleur et vérifie la valeur écrite dans le fichier agent.conf de la machine 0. | [query_tracing.sh:52](../../suites/controller/query_tracing.sh#L52) |

### controllercharm (hors TEST_NAMES)

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_prometheus` | Réel | Prometheus sur Kubernetes doit découvrir puis perdre une cible réelle du contrôleur. | [prometheus.sh:1](../../suites/controllercharm/prometheus.sh#L1) |
| `run_prometheus_multiple_units` | Réel | Observe les cibles de plusieurs applications Prometheus reliées au contrôleur. | [prometheus.sh:28](../../suites/controllercharm/prometheus.sh#L28) |
| `run_prometheus_cross_controller` | Réel | Vérifie la collecte Prometheus à travers la relation entre contrôleurs. | [prometheus.sh:85](../../suites/controllercharm/prometheus.sh#L85) |

### coslite

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_deploy_coslite` | Réel | Déploie COS Lite, lance une action Grafana et interroge les services. | [cl.sh:3](../../suites/coslite/cl.sh#L3) |

### credential

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_add_remove_credential` | Sans contrôleur | Ajoute, lit et retire un credential factice dans le magasin --client. | [add_remove_credential.sh:2](../../suites/credential/add_remove_credential.sh#L2) |
| `run_controller_credentials` | Validé | Compare les champs de l’identifiant nommé et la visibilité de la clé secrète avec et sans --show-secrets. | [controller_credentials.sh:1](../../suites/credential/controller_credentials.sh#L1) |

### dashboard

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_dashboard_deploy` | Réel | Déploie, expose et relie le dashboard au charm contrôleur avant la vérification CLI. | [dashboard.sh:1](../../suites/dashboard/dashboard.sh#L1) |

### deploy

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_deploy_bundle` | À adapter | Vérifie canaux et topologie du bundle, y compris les unités subordonnées idle. | [deploy_bundles.sh:4](../../suites/deploy/deploy_bundles.sh#L4) |
| `run_deploy_bundle_overlay` | Validé | Vérifie que les deux unités du bundle avec overlay sont présentes et idle. | [deploy_bundles.sh:22](../../suites/deploy/deploy_bundles.sh#L22) |
| `run_deploy_bundle_overlay_with_image_id` | Réel | Le cas positif utilise une vraie AMI et attend le déploiement des deux unités sur EC2. | [deploy_bundles.sh:38](../../suites/deploy/deploy_bundles.sh#L38) |
| `run_deploy_bundle_overlay_with_image_id_on_base_bundle` | Validé | Vérifie le code de sortie et le motif précis du rejet du bundle sans provisionner une image. | [deploy_bundles.sh:57](../../suites/deploy/deploy_bundles.sh#L57) |
| `run_deploy_bundle_overlay_with_image_id_no_base` | Validé | Vérifie le code de sortie et le motif précis du rejet du bundle sans provisionner une image. | [deploy_bundles.sh:73](../../suites/deploy/deploy_bundles.sh#L73) |
| `run_deploy_cmr_bundle` | Réel | La relation doit propager l’état du charm source après changement de son token. | [deploy_bundles.sh:89](../../suites/deploy/deploy_bundles.sh#L89) |
| `run_deploy_exported_charmhub_bundle_with_fixed_revisions` | Hors décompte | Appel commenté, vérifie un export de bundle à révisions fixes. | [deploy_bundles.sh:121](../../suites/deploy/deploy_bundles.sh#L121) |
| `run_deploy_exported_charmhub_bundle_with_float_revisions` | Hors décompte | Appel commenté, vérifie un export de bundle à révisions flottantes. | [deploy_bundles.sh:157](../../suites/deploy/deploy_bundles.sh#L157) |
| `run_deploy_trusted_bundle` | Réel | La fixture trust-checker utilise les droits confiés au charm. Conserver un agent réel pour ce parcours. | [deploy_bundles.sh:232](../../suites/deploy/deploy_bundles.sh#L232) |
| `run_deploy_multi_app_single_charm_bundle` | Validé | Deux applications du même charm ont chacune leur unité idle. | [deploy_bundles.sh:257](../../suites/deploy/deploy_bundles.sh#L257) |
| `run_deploy_charm` | Validé | Le contrôleur résout ubuntu-lite et affecte l’unité. L’agent simulé vérifie l’archive et rapporte idle. | [deploy_charms.sh:4](../../suites/deploy/deploy_charms.sh#L4) |
| `run_deploy_charm_placement_directive` | Réel | Vérifie le placement sur une machine et son conteneur LXD imbriqué. | [deploy_charms.sh:17](../../suites/deploy/deploy_charms.sh#L17) |
| `run_deploy_charm_zone_placement_directive` | Validé | Déploie une archive locale vers la zone d’une première machine et vérifie la zone annoncée par la machine affectée à l’unité. | [deploy_charms.sh:63](../../suites/deploy/deploy_charms.sh#L63) |
| `run_deploy_charm_unsupported_series` | Validé | Vérifie l’échec du déploiement et le diagnostic de résolution du canal et de la base. | [deploy_charms.sh:120](../../suites/deploy/deploy_charms.sh#L120) |
| `run_deploy_specific_series` | Validé | Vérifie dans status les bases de deux applications avec et sans --base, sans attendre leurs hooks. | [deploy_charms.sh:120](../../suites/deploy/deploy_charms.sh#L120) |
| `run_deploy_local_predeployed_charm` | Validé | Téléverse une archive locale et réutilise local:<nom>-0 dans une seconde application active/idle. | [deploy_charms.sh:163](../../suites/deploy/deploy_charms.sh#L163) |
| `run_deploy_lxd_to_container` | Réel | Vérifie le placement LXD et l’adresse d’eth0 via une commande dans le conteneur. | [deploy_charms.sh:165](../../suites/deploy/deploy_charms.sh#L165) |
| `run_resolve_charm` | Réel | Déclenche un hook en erreur, le résout et lit le message produit par l’unité. | [deploy_charms.sh:212](../../suites/deploy/deploy_charms.sh#L212) |
| `run_deploy_default_series` | Validé | Vérifie dans status la base choisie. Le cas avec --base impose une base différente du défaut du modèle. | [deploy_default_base.sh:9](../../suites/deploy/deploy_default_base.sh#L9) |
| `run_deploy_not_default_series` | Validé | Vérifie dans status la base choisie. Le cas avec --base impose une base différente du défaut du modèle. | [deploy_default_base.sh:29](../../suites/deploy/deploy_default_base.sh#L29) |
| `run_deploy_revision` | Réel | Le charm lit une ressource précise et publie le contenu dans son statut. | [deploy_revision.sh:1](../../suites/deploy/deploy_revision.sh#L1) |
| `run_deploy_revision_resource` | Réel | Vérifie aussi la lecture effective de la révision de ressource sélectionnée par l’unité. | [deploy_revision.sh:28](../../suites/deploy/deploy_revision.sh#L28) |
| `run_deploy_revision_fail` | Validé | Vérifie que deploy refuse une révision sans canal. Pas d’attente d’unité. | [deploy_revision.sh:55](../../suites/deploy/deploy_revision.sh#L55) |
| `run_deploy_revision_refresh` | Validé | Vérifie le canal et la révision après refresh et attend que l’unité ait rejoint la révision assignée. | [deploy_revision.sh:70](../../suites/deploy/deploy_revision.sh#L70) |
| `test_cmr_bundles_export_overlay` | Hors décompte | Retour inconditionnel, la commande export-bundle est indisponible pour ce scénario. | [export_overlay.sh:1](../../suites/deploy/export_overlay.sh#L1) |

### deploy_aks

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_deploy_aks_charms` | Hors décompte | Suite court-circuitée. Son déploiement AKS demanderait un vrai cluster Azure. | [deploy_aks.sh:3](../../suites/deploy_aks/deploy_aks.sh#L3) |

### deploy_caas

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_deploy_charm` | Réel | Intègre Discourse, PostgreSQL, Redis et ingress sur un cluster Kubernetes. | [deploy_charms.sh:3](../../suites/deploy_caas/deploy_charms.sh#L3) |

### examples (hors TEST_NAMES)

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_example1` | Sans contrôleur | Exemple du runner, assertion sur la sortie de echo. ensure et destroy_model entourent le cas. | [example.sh:1](../../suites/examples/example.sh#L1) |
| `run_example2` | Sans contrôleur | Exemple du runner, assertion sur une chaîne locale. | [example.sh:16](../../suites/examples/example.sh#L16) |
| `run_other` | Hors décompte | Démonstration du cycle ensure/destroy_model et affichage, sans assertion fonctionnelle. | [other.sh:1](../../suites/examples/other.sh#L1) |

### firewall

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_bundle_with_exposed_endpoints` | Validé | Le client rejette le mélange des deux syntaxes d’exposition avec le diagnostic attendu. | [bundle_with_exposed_endpoints.sh:1](../../suites/firewall/bundle_with_exposed_endpoints.sh#L1) |
| `run_expose_app_ec2` | Réel | Vérifie les règles d’ingress réellement créées pour l’application sur EC2. | [expose_app.sh:1](../../suites/firewall/expose_app.sh#L1) |
| `run_firewall_ssh_ec2` | Réel | Inspecte le security group EC2 de la machine après modification de ssh-allow. | [ssh_allow.sh:1](../../suites/firewall/ssh_allow.sh#L1) |
| `run_firewall_ssh_gce` | Réel | Interroge les règles de pare-feu Google après modification de ssh-allow. | [ssh_allow.sh:36](../../suites/firewall/ssh_allow.sh#L36) |

### hooks

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_hook_dispatching_script` | Réel | Attend des traces émises par le script de dispatch du charm. | [dispatch.sh:1](../../suites/hooks/dispatch.sh#L1) |
| `run_start_hook_fires_after_reboot` | Réel | Redémarre une machine et vérifie qu’un nouveau hook start a tourné. | [reboot.sh:1](../../suites/hooks/reboot.sh#L1) |
| `run_reboot_monitor_state_cleanup` | Réel | Vérifie le nettoyage de l’état du moniteur de reboot avec agents et subordonné réels. | [reboot.sh:92](../../suites/hooks/reboot.sh#L92) |

### hooktools

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_state_delete_get_set` | Réel | Lance state-get, state-set et state-delete dans une unité ubuntu-lite. | [state_tools.sh:1](../../suites/hooktools/state_tools.sh#L1) |
| `run_state_set_clash_uniter_state` | Réel | Lance des hook tools dans l’unité et confronte leur état à celui du véritable uniter. | [state_tools.sh:29](../../suites/hooktools/state_tools.sh#L29) |
| `run_storage_list` | Réel | Énumère via un hook tool le stockage réellement exposé à l’unité. | [storage_tools.sh:1](../../suites/hooktools/storage_tools.sh#L1) |
| `run_storage_get` | Réel | Interroge type et emplacement du stockage depuis le contexte du charm. | [storage_tools.sh:20](../../suites/hooktools/storage_tools.sh#L20) |
| `run_storage_add` | Réel | Demande de nouveaux volumes via le hook tool de l’unité. | [storage_tools.sh:44](../../suites/hooktools/storage_tools.sh#L44) |

### kubeflow

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_deploy_kubeflow` | Réel | Déploie un ensemble de workloads Kubeflow sur Kubernetes. | [deploy_kubeflow.sh:1](../../suites/kubeflow/deploy_kubeflow.sh#L1) |

### machine

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `test_log_permissions` | Réel | Vérifie groupe et mode des fichiers journaux avec stat par SSH. | [machine.sh:1](../../suites/machine/machine.sh#L1) |
| `run_provisioning_with_constraints` | Validé | Vérifie les contraintes normalisées et les champs de matériel effectivement retournés par dummy, y compris root-disk. | [provisioning.sh:40](../../suites/machine/provisioning.sh#L40) |
| `run_provisioning_with_resource_tags` | Validé | Le modèle restitue les tags et l’agent atteint started. Le test ne lit pas les tags sur une instance cloud. | [provisioning.sh:91](../../suites/machine/provisioning.sh#L91) |
| `run_provisioning_with_image_stream` | Validé | Le modèle restitue released, la machine démarre et reçoit un instance-id. | [provisioning.sh:120](../../suites/machine/provisioning.sh#L120) |
| `run_provisioning_with_proposed_agent_stream` | Réel | Sert un vrai flux de binaires proposed. Le bootstrap du logiciel de la machine fait partie du comportement visé. | [provisioning.sh:158](../../suites/machine/provisioning.sh#L158) |
| `run_provisioning_with_storage` | Réel | Demande un disque de 10 G lors du provisioning. Garder la couverture d’allocation de stockage. | [provisioning.sh:249](../../suites/machine/provisioning.sh#L249) |
| `run_provisioning_controller_model` | Validé | La machine 1 du modèle controller atteint started, présente un instance-id et sa suppression est demandée sans interaction. | [provisioning.sh:279](../../suites/machine/provisioning.sh#L279) |
| `run_provisioning_parallel_machines` | Validé | Les cinq machines atteignent started et ont chacune un instance-id. | [provisioning.sh:310](../../suites/machine/provisioning.sh#L310) |
| `run_provisioning_no_error_state` | Validé | Les trois machines, dont deux avec contraintes, atteignent started. Le statut global ne contient aucune machine en erreur. | [provisioning.sh:341](../../suites/machine/provisioning.sh#L341) |
| `run_provisioning_remove_machine_isolation` | Réel | Bloque la suppression d’une instance avec lxc config et vérifie que la seconde machine est supprimée indépendamment. | [provisioning.sh:372](../../suites/machine/provisioning.sh#L372) |

### migration

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_migration_36` | Réel | Migre un modèle 3.6 complet avec ses unités et son stockage vers 4.0. | [migration.sh:15](../../suites/migration/migration.sh#L15) |
| `run_migration_36_cmr_offering` | Réel | Migre le côté offrant d’une relation entre contrôleurs de générations différentes. | [migration.sh:126](../../suites/migration/migration.sh#L126) |
| `run_migration_36_cmr_consuming` | Réel | Migre le côté consommateur d’une relation intercontrôleurs avec applications actives. | [migration.sh:218](../../suites/migration/migration.sh#L218) |
| `run_migration_36_cmr_spaces` | Réel | Vérifie les espaces et les sous-réseaux AWS pendant la migration CMR. | [migration.sh:342](../../suites/migration/migration.sh#L342) |
| `run_migration_36_abort` | Réel | Provoque l’abandon d’une migration 3.6 et vérifie la reprise avec des agents. | [migration.sh:467](../../suites/migration/migration.sh#L467) |
| `run_migration_36_users_permissions` | Réel | Vérifie les droits et l’accès aux unités après transfert depuis un contrôleur 3.6. | [migration.sh:544](../../suites/migration/migration.sh#L544) |
| `run_migration_36_cmr_secrets_consumer` | Réel | Migre le consommateur de secrets avec PostgreSQL et de vrais workloads CAAS. | [migration.sh:631](../../suites/migration/migration.sh#L631) |
| `run_migration_36_cmr_secrets_offerer` | Réel | Migre le fournisseur des secrets avec des workloads et contrôleurs de versions différentes. | [migration.sh:757](../../suites/migration/migration.sh#L757) |
| `run_migration_36_relation_egress_override` | Réel | Vérifie l’egress de relation et la propagation de données dans un modèle migré. | [migration.sh:953](../../suites/migration/migration.sh#L953) |
| `run_migration_36_image_metadata` | Réel | Les assertions sur les métadonnées sont côté contrôleur, mais le scénario exige une vraie source 3.6 compatible avec le cloud du modèle. | [migration.sh:1063](../../suites/migration/migration.sh#L1063) |

### model

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_model_config` | Validé | Écrit, lit, rejette et réinitialise des valeurs de configuration de modèle. | [config.sh:1](../../suites/model/config.sh#L1) |
| `run_model_destroy` | Validé | Change de modèle puis observe sa destruction via l’API. | [destroy.sh:6](../../suites/model/destroy.sh#L6) |
| `run_model_destroy_with_container` | Réel | Détruit un modèle contenant un conteneur LXD imbriqué. | [destroy.sh:45](../../suites/model/destroy.sh#L45) |
| `run_model_metrics` | Réel | Intègre des subordonnés et redémarre le service du contrôleur en SSH pour capturer les métriques. | [metrics.sh:1](../../suites/model/metrics.sh#L1) |
| `run_empty_model_metrics` | Validé | Lit la requête Charmhub réellement émise pour le modèle et vérifie son compteur de trois machines. | [metrics.sh:65](../../suites/model/metrics.sh#L65) |
| `run_model_metrics_disabled` | Validé | Observe un refresh Charmhub du modèle avec deux unités après désactivation et vérifie l’absence de métriques du modèle et des applications dans la requête. | [metrics.sh:112](../../suites/model/metrics.sh#L112) |
| `run_model_multi` | Réel | Trois piles source/sink doivent publier chacune leur propre token via les hooks. | [multi.sh:1](../../suites/model/multi.sh#L1) |
| `run_status_filters` | Validé | Vérifie le filtrage par application, unité, leader élu et machine avec deux applications ubuntu-lite de deux unités chacune. | [status.sh:1](../../suites/model/status.sh#L1) |
| `run_empty_model_status` | Validé | Vérifie le texte et la mise en forme du statut d’un modèle vide. | [status.sh:60](../../suites/model/status.sh#L60) |
| `run_controller_ports` | Réel | Vérifie les ports ouverts par le vrai charm contrôleur, dont le déploiement local d’unité est désactivé sur fake. | [status.sh:76](../../suites/model/status.sh#L76) |

### network

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_network_health` | Réel | Vérifie la santé réseau avec de vrais charms sur plusieurs bases. | [network_health.sh:1](../../suites/network/network_health.sh#L1) |
| `run_ip_address_change` | Réel | Modifie les adresses de vrais conteneurs avec lxc et vérifie leur propagation. | [network_health.sh:72](../../suites/network/network_health.sh#L72) |

### ovs_maas

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_ovs_netplan_config` | Réel | Vérifie la configuration Netplan/Open vSwitch d’une machine MAAS. | [ovs_netplan_config.sh:1](../../suites/ovs_maas/ovs_netplan_config.sh#L1) |

### refresh

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_refresh_local` | Validé | Rafraîchit l’application depuis son archive locale et vérifie la révision et le statut de l’unité. | [refresh.sh:5](../../suites/refresh/refresh.sh#L5) |
| `run_refresh_local_resources` | Réel | Le charm doit lire la ressource locale et en publier le contenu après refresh. | [refresh.sh:34](../../suites/refresh/refresh.sh#L34) |
| `run_refresh_channel` | Validé | Vérifie le canal ou la révision attendus, puis attend une unité idle dont le statut ne signale plus upgrading-from. | [refresh.sh:67](../../suites/refresh/refresh.sh#L67) |
| `run_refresh_channel_no_new_revision` | Validé | Vérifie le canal ou la révision attendus, puis attend une unité idle dont le statut ne signale plus upgrading-from. | [refresh.sh:95](../../suites/refresh/refresh.sh#L95) |
| `run_refresh_revision` | Validé | Vérifie le canal ou la révision attendus, puis attend une unité idle dont le statut ne signale plus upgrading-from. | [refresh.sh:119](../../suites/refresh/refresh.sh#L119) |
| `run_refresh_switch_local_to_ch_channel` | Validé | Vérifie le canal ou la révision attendus, puis attend une unité idle dont le statut ne signale plus upgrading-from. | [switch.sh:4](../../suites/refresh/switch.sh#L4) |

### relations

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_container_scoped_membership` | Réel | Interroge relation-list dans les unités pour vérifier l’appartenance par conteneur. | [container_scoped_membership.sh:73](../../suites/relations/container_scoped_membership.sh#L73) |
| `run_recursive_subordinate_units` | À adapter | Compte les unités subordonnées après stabilisation et vérifie leur état idle. Nécessite le vrai mécanisme de création et d’affectation des subordonnées. | [recursive_subordinate_units.sh:55](../../suites/relations/recursive_subordinate_units.sh#L55) |
| `run_relation_data_exchange` | Réel | Vérifie les données échangées par les hooks aux deux extrémités. | [relation_data_exchange.sh:2](../../suites/relations/relation_data_exchange.sh#L2) |
| `run_relation_departing_unit` | Réel | Observe relation-departed et les données de l’unité quittant la relation. | [relation_departing_unit.sh:1](../../suites/relations/relation_departing_unit.sh#L1) |
| `run_relation_implicit_endpoint` | À essayer | Vérifie la sélection puis la suppression de deux endpoints dans status, sans attendre idle. Nécessite charmcraft pour les deux charms locaux et un teardown fonctionnel. | [relation_implicit_endpoint.sh:3](../../suites/relations/relation_implicit_endpoint.sh#L3) |
| `run_relation_list_app` | Réel | Exécute relation-list côté unité après départ d’un membre. | [relation_list_app.sh:5](../../suites/relations/relation_list_app.sh#L5) |
| `run_relation_model_get` | Réel | Exécute le hook tool dans l’unité pour comparer le modèle au résultat du contrôleur. | [relation_model_get.sh:4](../../suites/relations/relation_model_get.sh#L4) |

### resources

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_resource_attach` | Réel | Le message du charm prouve qu’il a lu le fichier attaché. | [attach.sh:1](../../suites/resources/attach.sh#L1) |
| `run_resource_attach_large` | Réel | Attend la première ligne du gros fichier effectivement lu dans l’unité. | [attach.sh:22](../../suites/resources/attach.sh#L22) |
| `run_deploy_repo_resource` | Réel | Vérifie le contenu de la ressource téléchargée depuis Charmhub par le charm. | [basic.sh:1](../../suites/resources/basic.sh#L1) |
| `run_deploy_local_resource` | Réel | Vérifie la lecture d’une ressource locale passée à deploy. | [basic.sh:19](../../suites/resources/basic.sh#L19) |
| `run_container_attach_resource` | Réel | Déploie et remplace une image de conteneur puis vérifie la réponse du service. | [container.sh:1](../../suites/resources/container.sh#L1) |
| `run_container_deploy_resource_slow_upload` | Réel | Introduit un délai via SSH et attend le démarrage du pod avec son image. | [container.sh:70](../../suites/resources/container.sh#L70) |
| `run_empty_resource_fileobjectstore` | Validé | Vérifie que la ressource déclarée accepte un fichier vide via attach-resource. | [empty.sh:1](../../suites/resources/empty.sh#L1) |
| `run_resource_refresh` | Réel | Relit dans le statut le contenu produit par le charm après refresh. | [refresh.sh:1](../../suites/resources/refresh.sh#L1) |
| `run_resource_refresh_no_new_charm_rev` | Réel | Vérifie la révision et le contenu lorsque la révision du charm reste constante. | [refresh.sh:26](../../suites/resources/refresh.sh#L26) |
| `run_resource_refresh_no_new_charm_rev_supply_res_rev` | Réel | Le charm doit lire la révision de ressource explicitement fournie au refresh. | [refresh.sh:52](../../suites/resources/refresh.sh#L52) |
| `run_resource_no_upgrade_after_upload` | Réel | Vérifie le contenu du fichier local conservé après le refresh du charm. | [refresh.sh:80](../../suites/resources/refresh.sh#L80) |

### secrets_iaas

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_secrets_cmr` | Réel | Vérifie les événements de secrets propagés entre deux modèles et observés par les charms. | [cmr.sh:1](../../suites/secrets_iaas/cmr.sh#L1) |
| `run_user_secrets` | Réel | Sous-vérification partagée. Une unité doit effectivement recevoir ou se voir refuser l’accès à un secret utilisateur. | [juju.sh:128](../../suites/secrets_iaas/juju.sh#L128) |
| `run_secrets_juju` | Réel | Teste le backend interne jusqu’aux hooks et à la lecture par les unités autorisées. | [juju.sh:203](../../suites/secrets_iaas/juju.sh#L203) |
| `run_obsolete_revisions` | Réel | Génère des révisions depuis l’unité et compte les hooks de retrait des anciennes révisions. | [juju.sh:242](../../suites/secrets_iaas/juju.sh#L242) |
| `run_secret_nonleader_unit_owned` | Réel | Vérifie la propriété d’un secret par une unité non leader et le comportement des charms reliés. | [juju.sh:352](../../suites/secrets_iaas/juju.sh#L352) |
| `run_track_latest_revision` | Réel | Exécute secret-get depuis l’unité et observe la révision suivie après commit. | [juju.sh:422](../../suites/secrets_iaas/juju.sh#L422) |
| `run_atomic_secret_create` | Réel | Vérifie la création atomique de secrets dans le contexte d’un hook. | [juju.sh:465](../../suites/secrets_iaas/juju.sh#L465) |
| `run_atomic_secret_update` | Réel | Vérifie contenu et métadonnées après mise à jour dans la transaction du hook. | [juju.sh:503](../../suites/secrets_iaas/juju.sh#L503) |
| `run_atomic_secret_update_grant` | Réel | Met à jour puis accorde un secret dans le hook et le relit côté consommateur. | [juju.sh:552](../../suites/secrets_iaas/juju.sh#L552) |
| `run_checksum_deduplication_no_leak` | Réel | Vérifie les révisions après une mutation via juju exec et commit du hook. | [juju.sh:575](../../suites/secrets_iaas/juju.sh#L575) |
| `run_secrets_k8s` | Réel | Utilise un vrai backend Kubernetes et vérifie aussi l’accès aux secrets depuis les unités. | [k8s.sh:4](../../suites/secrets_iaas/k8s.sh#L4) |
| `run_secrets_vault` | Réel | Utilise Vault et vérifie l’accès via les unités des modèles concernés. | [vault.sh:4](../../suites/secrets_iaas/vault.sh#L4) |
| `run_secret_drain` | Réel | Vérifie le transfert effectif des secrets entre Vault et Juju avec un vrai consommateur. | [vault.sh:43](../../suites/secrets_iaas/vault.sh#L43) |
| `run_user_secret_drain` | Réel | Lit directement dans Vault et exécute secret-get sur ubuntu-lite avant et après le transfert. | [vault.sh:97](../../suites/secrets_iaas/vault.sh#L97) |

### secrets_k8s

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_secrets_cmr` | Réel | Vérifie le partage d’un secret à travers une relation avec Prometheus sur Kubernetes. | [cmr.sh:1](../../suites/secrets_k8s/cmr.sh#L1) |
| `run_secrets_cmr_cross_controller` | Réel | Vérifie le partage du secret entre contrôleurs et modèles Kubernetes. | [cmr.sh:83](../../suites/secrets_k8s/cmr.sh#L83) |
| `run_secrets` | Réel | Exerce les secrets du modèle CAAS et les hook tools de l’unité Prometheus. | [k8s.sh:1](../../suites/secrets_k8s/k8s.sh#L1) |
| `run_user_secrets` | Réel | Vérifie le stockage dans le backend du modèle Kubernetes et l’accès depuis snappass. | [k8s.sh:148](../../suites/secrets_k8s/k8s.sh#L148) |
| `run_secret_drain` | Réel | Vérifie la migration de secrets avec Vault et une application Kubernetes active. | [k8s.sh:224](../../suites/secrets_k8s/k8s.sh#L224) |
| `run_user_secret_drain` | Réel | Vérifie le transfert de secrets utilisateur entre backends avec un modèle Kubernetes. | [k8s.sh:289](../../suites/secrets_k8s/k8s.sh#L289) |
| `run_test_add_multiple_secrets_parallel` | Validé | Dans chaque modèle, ajoute 100 secrets par groupes de cinq puis relit 100 ID distincts. La variante Kubernetes continue à exercer son backend. | [k8s.sh:352](../../suites/secrets_k8s/k8s.sh#L352) |

### sidecar

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_non_root_charm` | Réel | Vérifie les UID et les privilèges du charm et des conteneurs via les journaux. | [rootless.sh:1](../../suites/sidecar/rootless.sh#L1) |
| `run_sudoer_charm` | Réel | Vérifie sudo et les identités effectives dans les conteneurs. | [rootless.sh:23](../../suites/sidecar/rootless.sh#L23) |
| `test_deploy_and_remove_application` | Réel | Vérifie le service snappass dans le cluster avant la suppression normale. | [sidecar.sh:1](../../suites/sidecar/sidecar.sh#L1) |
| `test_deploy_and_force_remove_application` | Réel | Vérifie le service snappass avant la suppression forcée sur Kubernetes. | [sidecar.sh:29](../../suites/sidecar/sidecar.sh#L29) |
| `test_pebble_notices` | Réel | Émet une vraie notification Pebble dans le conteneur et observe le charm. | [sidecar.sh:76](../../suites/sidecar/sidecar.sh#L76) |
| `test_pebble_checks` | Réel | Vérifie qu’un échec de check Pebble déclenche le changement de statut attendu. | [sidecar.sh:105](../../suites/sidecar/sidecar.sh#L105) |
| `test_credential_get_k8s` | Réel | Compare les appels à l’API Kubernetes au moyen des credentials réels du charm. | [sidecar.sh:134](../../suites/sidecar/sidecar.sh#L134) |

### smoke

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_build` | Sans contrôleur | Exécute make go-build. | [build.sh:1](../../suites/smoke/build.sh#L1) |
| `run_local_deploy` | Hors décompte | Appel commenté. Le message attendu dépend de l’exécution du hook d’upgrade. | [deploy.sh:6](../../suites/smoke/deploy.sh#L6) |
| `run_charmhub_deploy` | Réel | Le smoke déploie trois vrais charms et attend le démarrage de leurs agents. Un équivalent synthétique couvrirait seulement l’orchestration. | [deploy.sh:29](../../suites/smoke/deploy.sh#L29) |

### smoke_k8s (hors TEST_NAMES)

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_charmstore_deploy` | Réel | Déploie snappass et attend l’unité réelle sur Kubernetes. | [deploy.sh:1](../../suites/smoke_k8s/deploy.sh#L1) |
| `run_deploy_and_destroy_controller` | Réel | Vérifie la disparition des namespaces après destruction du contrôleur. | [destroy.sh:1](../../suites/smoke_k8s/destroy.sh#L1) |

### smoke_k8s_psql (hors TEST_NAMES)

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_postgresql_deploy` | Réel | Vérifie une relation et une application cliente PostgreSQL sur Kubernetes. | [deploy_postgresql.sh:1](../../suites/smoke_k8s_psql/deploy_postgresql.sh#L1) |

### spaces_ec2

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_juju_bind` | Réel | Vérifie le binding à un sous-réseau AWS jusque dans les interfaces réseau de la machine. | [juju_bind.sh:1](../../suites/spaces_ec2/juju_bind.sh#L1) |
| `run_machines_in_spaces` | Réel | Vérifie le placement réseau réel des machines dans les espaces EC2. | [machines_in_spaces.sh:3](../../suites/spaces_ec2/machines_in_spaces.sh#L3) |
| `run_upgrade_charm_with_bind` | Réel | Vérifie les bindings et interfaces après changement de charm sur EC2. | [upgrade_charm_with_bind.sh:1](../../suites/spaces_ec2/upgrade_charm_with_bind.sh#L1) |

### spaces_gce (hors TEST_NAMES)

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_machines_in_spaces` | Réel | Vérifie le placement des machines dans les sous-réseaux Google sélectionnés. | [machines_in_spaces.sh:3](../../suites/spaces_gce/machines_in_spaces.sh#L3) |

### static_analysis

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_copyright` | Sans contrôleur | Vérifie les mentions de copyright dans les sources. | [copyright.sh:1](../../suites/static_analysis/copyright.sh#L1) |
| `run_check_doc_go` | Sans contrôleur | Vérifie les fichiers doc.go du dépôt. | [doc_go.sh:1](../../suites/static_analysis/doc_go.sh#L1) |
| `run_gce_fallback_harness` | Sans contrôleur | Le harnais GCE utilise une commande gcloud factice pour tester le script de repli. | [gce_fallback.sh:38](../../suites/static_analysis/gce_fallback.sh#L38) |
| `run_licence` | Sans contrôleur | Vérifie les licences des dépendances Go. | [licence.sh:1](../../suites/static_analysis/licence.sh#L1) |
| `run_api_imports` | Sans contrôleur | Inspecte les imports Go des couches API. | [lint_go.sh:1](../../suites/static_analysis/lint_go.sh#L1) |
| `run_domain_imports` | Sans contrôleur | Inspecte les imports des services et états du domaine. | [lint_go.sh:19](../../suites/static_analysis/lint_go.sh#L19) |
| `run_juju_errors_imports` | Sans contrôleur | Vérifie les imports du paquet d’erreurs dans le code. | [lint_go.sh:54](../../suites/static_analysis/lint_go.sh#L54) |
| `run_context_background` | Sans contrôleur | Recherche les usages interdits de context.Background. | [lint_go.sh:68](../../suites/static_analysis/lint_go.sh#L68) |
| `run_go` | Sans contrôleur | Exécute les contrôles Go sur les sources. | [lint_go.sh:82](../../suites/static_analysis/lint_go.sh#L82) |
| `run_go_tidy` | Sans contrôleur | Vérifie la cohérence du module avec go mod tidy. | [lint_go.sh:95](../../suites/static_analysis/lint_go.sh#L95) |
| `run_go_fanout` | Sans contrôleur | Contrôle les dépendances entre paquets Go. | [lint_go.sh:106](../../suites/static_analysis/lint_go.sh#L106) |
| `run_go_txncheck` | Sans contrôleur | Analyse les opérations transactionnelles dans le code Go. | [lint_go.sh:127](../../suites/static_analysis/lint_go.sh#L127) |
| `run_govulncheck` | Sans contrôleur | Exécute govulncheck sur les paquets. | [lint_go.sh:137](../../suites/static_analysis/lint_go.sh#L137) |
| `run_compileall` | Sans contrôleur | Compile les scripts Python. | [lint_python.sh:1](../../suites/static_analysis/lint_python.sh#L1) |
| `run_shellcheck` | Sans contrôleur | Analyse les scripts du runner avec ShellCheck. | [lint_shell.sh:1](../../suites/static_analysis/lint_shell.sh#L1) |
| `run_shfmt` | Sans contrôleur | Vérifie le formatage des scripts avec shfmt. | [lint_shell.sh:11](../../suites/static_analysis/lint_shell.sh#L11) |
| `run_trailing_whitespace` | Sans contrôleur | Recherche les espaces en fin de ligne. | [lint_shell.sh:25](../../suites/static_analysis/lint_shell.sh#L25) |
| `run_schema` | Sans contrôleur | Vérifie le schéma à partir des sources. | [schema.sh:1](../../suites/static_analysis/schema.sh#L1) |
| `run_text_primary_key` | Sans contrôleur | Inspecte les déclarations de clés primaires dans le schéma. | [textprimarykey.sh:1](../../suites/static_analysis/textprimarykey.sh#L1) |
| `run_check_go_version` | Sans contrôleur | Compare les versions Go déclarées. | [versions.sh:1](../../suites/static_analysis/versions.sh#L1) |
| `run_check_juju_version` | Sans contrôleur | Vérifie la cohérence des versions de Juju dans le dépôt. | [versions.sh:34](../../suites/static_analysis/versions.sh#L34) |

### storage

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_charm_storage` | Réel | Exerce pools, volumes, attachements et charm de stockage. | [charm_storage.sh:3](../../suites/storage/charm_storage.sh#L3) |
| `run_model_storage_block` | Réel | Déploie avec la source de stockage bloc configurée puis vérifie l’attachement. | [model_storage_block.sh:6](../../suites/storage/model_storage_block.sh#L6) |
| `test_default_block_storage` | Réel | Sous-vérification de la source bloc par défaut, avec un charm qui consomme le volume. | [model_storage_block.sh:22](../../suites/storage/model_storage_block.sh#L22) |
| `run_model_storage_filesystem` | Réel | Déploie avec le système de fichiers par défaut puis vérifie le stockage attaché. | [model_storage_filesystem.sh:6](../../suites/storage/model_storage_filesystem.sh#L6) |
| `test_default_filesystem_storage` | Réel | Sous-vérification du stockage tmpfs attaché au charm. | [model_storage_filesystem.sh:21](../../suites/storage/model_storage_filesystem.sh#L21) |
| `run_persistent_storage` | Réel | Vérifie les volumes persistants, leur détachement et leur réattachement. | [persistent_storage.sh:13](../../suites/storage/persistent_storage.sh#L13) |

### storage_k8s

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `test_add_unit_attach_storage` | Hors décompte | Sauté par add_skipped dans task.sh (juju/juju#23075). Attache un volume Kubernetes existant à une nouvelle unité et vérifie son état. | [add-unit.sh:1](../../suites/storage_k8s/add-unit.sh#L1) |
| `test_add_unit_duplicate_pvc_exists` | Hors décompte | Sauté par add_skipped dans task.sh (juju/juju#23075). Vérifie le cas d’un PVC homonyme déjà présent dans le cluster. | [add-unit.sh:90](../../suites/storage_k8s/add-unit.sh#L90) |
| `test_add_unit_attach_storage_scaling_race_condition` | Hors décompte | Sauté par add_skipped dans task.sh (juju/juju#23075). Reproduit la course entre scale et attachement sur le véritable stockage Kubernetes. | [add-unit.sh:152](../../suites/storage_k8s/add-unit.sh#L152) |
| `test_deploy_attach_storage` | Hors décompte | Sauté par add_skipped dans task.sh (juju/juju#23075). Redéploie en rattachant un stockage Kubernetes existant. | [deploy.sh:1](../../suites/storage_k8s/deploy.sh#L1) |
| `test_import_filesystem` | Réel | Importe un filesystem depuis les ressources persistantes du cluster. | [import.sh:1](../../suites/storage_k8s/import.sh#L1) |
| `test_force_import_filesystem` | Réel | Vérifie les conditions de l’import forcé d’un filesystem Kubernetes. | [import.sh:55](../../suites/storage_k8s/import.sh#L55) |
| `test_destroy_model_with_detached_storage` | Réel | Vérifie le devenir du stockage détaché et des ressources du cluster à la destruction. | [import.sh:168](../../suites/storage_k8s/import.sh#L168) |

### tla

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_prepare_tla_tools` | Hors décompte | Préparation des outils TLC, sans assertion d’intégration Juju. | [tla.sh:41](../../suites/tla/tla.sh#L41) |
| `run_tla_model` | Hors décompte | Fonction paramétrée exécutant TLC pour le scénario suivant. | [tla.sh:64](../../suites/tla/tla.sh#L64) |
| `run_objectstore_transition_phases` | Sans contrôleur | Vérifie le modèle TLA+ des transitions de l’object store avec TLC. | [tla.sh:112](../../suites/tla/tla.sh#L112) |

### unmanaged

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_deploy_unmanaged_aws` | Réel | Crée une instance EC2 puis la fournit au provider unmanaged. | [deploy_unmanaged_aws.sh:43](../../suites/unmanaged/deploy_unmanaged_aws.sh#L43) |
| `run_deploy_unmanaged_lxd` | Réel | Lance réellement un conteneur LXD et joint la machine unmanaged à partir de son adresse. | [deploy_unmanaged_lxd.sh:64](../../suites/unmanaged/deploy_unmanaged_lxd.sh#L64) |
| `run_spaces_unmanaged_aws` | Réel | Crée des ressources réseau AWS et vérifie leurs espaces avec le provider unmanaged. | [spaces.sh:23](../../suites/unmanaged/spaces.sh#L23) |
| `run_cleanup_deploy_unmanaged_aws` | Hors décompte | Callback de nettoyage des ressources EC2 de la suite. | [util.sh:61](../../suites/unmanaged/util.sh#L61) |

### upgrade

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_simplestream_metadata_last_stable` | Réel | Bootstrap LXD avec une version publiée puis vérification de l’upgrade et des vrais agents. | [streams.sh:1](../../suites/upgrade/streams.sh#L1) |
| `run_simplestream_metadata_prior_stable` | Réel | Installe le client d’une version stable antérieure et teste les flux de mise à jour avec LXD. | [streams.sh:14](../../suites/upgrade/streams.sh#L14) |

### user

| Sous-test | Verdict | Assertion déterminante ou condition à remplir | Source |
| --- | --- | --- | --- |
| `run_user_change_password` | Validé | Change le mot de passe puis vérifie l’authentification. | [login_password.sh:2](../../suites/user/login_password.sh#L2) |
| `run_user_grant_revoke` | Validé | Attribue et retire des droits via les services d’autorisation du contrôleur. | [manage.sh:2](../../suites/user/manage.sh#L2) |
| `run_user_grant_revoke_external` | Validé | Vérifie les grants/revokes pour un nom d’utilisateur externe. | [manage.sh:45](../../suites/user/manage.sh#L45) |
| `run_user_disable_enable` | Validé | Désactive puis réactive un utilisateur et vérifie l’état exposé. | [manage.sh:103](../../suites/user/manage.sh#L103) |
| `run_user_controller_access` | Validé | Vérifie les niveaux d’accès au contrôleur. | [manage.sh:134](../../suites/user/manage.sh#L134) |
| `run_user_remove` | Validé | Supprime l’utilisateur et vérifie le résultat dans l’API. | [manage.sh:168](../../suites/user/manage.sh#L168) |
| `run_user_register` | Validé | Enregistre un client isolé à l’aide du jeton du contrôleur. | [register.sh:1](../../suites/user/register.sh#L1) |
