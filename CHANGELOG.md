# CHANGELOG
## 2.4.31 (Dec 21, 2026)

- fix(vpc): skip port range diff suppression on create so Default -1 applies; correct port_range and protocol docs

## 2.4.30 (Dec 7, 2026) 

- docs(RDS): add read replica instance docs and refine RDS doc notes
- fix(vpc): suppress port range default diff to avoid rebuilding securit group rules after provider upgrade
- fix(elb): keep enterprise_project_id of existing load balancers on upgrade

## 2.4.29 (Nov 9, 2026)

- feat(RDS): support maintain window on read replica instance
- fix(RDS): backfill switch_strategy and maintain window in Read to avoid state drift
- feat(RDS): add support to create read replica instance, hcs_rds_instance add new parameter "switch_strategy","maintain_begin", "maintain_end"

## 2.4.28 (Sep 4, 2026)

- fix(vpc): hcs_vpc_subnet don't have status.
- fix(cce): fix JSON unmarshalling error for cluster conditions.


## 2.4.27 (July 2, 2026)

- feat(ecs): To prevent accidental instance deletion, the ForceNew parameter of `with_cd_drive` was removed, but changes are still not supported.

## 2.4.26 (June 8, 2026)

- fix(vpc): allow ACL rule protocol to be changed from `TCP` to `any`.
- fix(vpc): allow creating security group rules with any protocol.
- feat(dms): add `dr_enable` argument for Kafka DR instance creation.
- feat(ecs): add `with_cd_drive` argument for ECS instance creation (defaults to `true`).
- fix(cce): resolve "kind is required" error during CCE node pool updates.

## 2.4.25 (April 16, 2026)

- fix(serivcestage): fix is_system_logging type and command type.
- feat(ecs): fixed VM query and volume list display issues.
- fix(elb): fix issue where the query parameter cannot be updated to an empty string.

## 2.4.24 (March 23, 2026)

* **New Resource Source:**
  + `hcs_cse_microservice_engine_configuration`
  + `hcs_servicestagev3_component`
  + `hcs_vdc_agency`

## 2.4.23 (January 28, 2026)

* **New Resource Source:**
  + `hcs_ddm_account`
  + `hcs_ddm_instance_read_strategy`
  + `hcs_ddm_instance`
  + `hcs_ddm_schema`

## 2.4.22 (December 29, 2025)

* **New Resource Source:**
  + `hcs_dcs_account`
  + `hcs_rds_mysql_account`
  + `hcs_rds_mysql_database_privilege`
  + `hcs_rds_mysql_database`
  + `hcs_rds_pg_database_privilege`

## 2.4.21 (November 28, 2025)

* **New Resource Source:**
  + `hcs_codearts_pipeline_group`
  + `hcs_codearts_repository`
  + `hcs_servicestage_application`
  + `hcs_servicestage_environment`
  + `hcs_swr_organization_permissions`

* **New Data Source:**
  + `hcs_drs_availability_zones`

## 2.4.20 (November 11, 2025)

- [FGS] fix a tags bug on `hcs_fgs_function`.

* **New Resource Source:**
  + `hcs_codearts_project`

## 2.4.19 (November 6, 2025)

* **New Resource Source:**
  + `hcs_fgs_function`
  + `hcs_gaussdb_opengauss_parameter_template`

* **New Data Source:**
  + `hcs_gaussdb_opengauss_parameter_template`

## 2.4.18 (October 15, 2025)
 - [VPC] Fix bugs in l3gw resources and docs.

## 2.4.17 (September 30, 2025)

* **New Resource Source:**
  + `hcs_direct_connect`
  + `hcs_dms_rocketmq_consumer_group`
  + `hcs_dms_rocketmq_instance`
  + `hcs_dms_rocketmq_topic`
  + `hcs_dms_rocketmq_user`
  + `hcs_virtual_gateway`
  + `hcs_virtual_interface`

* **New Data Source:**
  + `hcs_direct_connect`
  + `hcs_lts_groups`
  + `hcs_lts_streams`
  + `hcs_virtual_gateway`
  + `hcs_virtual_interface`

## 2.4.16 (Aug 4, 2025)

* **New Data Sources:**
  + `hcs_mrs_cluster`

* **New Resources:**
  + `hcs_vdc_project`
  + `hcs_vdc_group_role_assignment`

## 2.4.15 (June 28, 2025)

- Add a resource to manage RocketMQ instances.
- Add a resource to manage CCE certificates.

* **New Data Sources:**
  + `hcs_dms_rocketmq_instance`

* **New Resources:**
  + `hcs_cce_cluster_certificate`

## 2.4.14 (May 28, 2025)

- ELB supports QoS.
- EVS supports encryption.

* **New Data Sources:**
  + `hcs_elb_flavors`

* **New Resources:**
  + `hcs_elb_flavor`

## 2.4.13 (April 30, 2025)

-  OpenGauss support to specify the OS type when creating instances
-  OpenGauss new arguments supported: dorado_storage_id, enable_single_float_ip, solution, and consistency_protocol when creating instances.
-  Add a datasource to query CFW protection rule hit count.

* **New Data Sources:**
  + `hcs_cfw_protection_rule_hit_count`

## 2.4.12 (March 31, 2025)

- Add new resources for SecMaster and HSS.
- Add os_type support to specify the OS type
- Fix some bugs.

* **New Resources:**
  + `hcs_secmaster_alert`
  + `hcs_secmaster_incident`
  + `hcs_secmaster_indicator`
  + `hcs_secmaster_alert_rule`
  + `hcs_secmaster_playbook`
  + `hcs_secmaster_playbook_action`
  + `hcs_secmaster_playbook_version`
  + `hcs_secmaster_playbook_rule`
  + `hcs_hss_host_group`

## 2.4.11 (January 20, 2025)

- Add new resources and data source for SFS Turbo and UCS.
- Add new resource to support RDS SQL audit management.
- Add field `cluster_group_id` to support specifying cluster groups when creating OBS buckets.
- GaussDB supports to obtain IPs of nodes when creating and querying.
- CFW supports rules for managing domain names, domain name groups, address groups, and IP address rules.
- Update docs: `enterprise_project_id` does not support changes in OBS, RDS and WAF.

* **New Resources:**
  + `hcs_rds_sql_audit`
  + `hcs_sfs_turbo`
  + `hcs_sfs_turbo_dir`
  + `hcs_sfs_turbo_dir_quota`
  + `hcs_ucs_cluster`
  + `hcs_ucs_fleet`
  + `hcs_ucs_policy`

* **New Data Sources:**
  + `hcs_sfs_turbos`

## 2.4.10 (November 29, 2024)

- Add new resources and data source of RDS PostgreSQL.
- Add new resources and data source of CSMS.
- Add support start/stop/reboot and tags ECS instance.
- Add support snapshot and rollback ECS instance.
- Fix bug of parameter tags in LTS.
- Fix special scenarios of the AS marked deprecated.

* **New Resources:**
  + `hcs_ecs_compute_snapshot_rollback`
  + `hcs_ecs_compute_snapshot`
  + `hcs_rds_instance`
  + `hcs_rds_pg_account`
  + `hcs_rds_pg_database`
  + `hcs_rds_pg_plugin`
  + `hcs_csms_secret`

* **New Data Sources:**
  + `hcs_rds_pg_plugins`
  + `hcs_csms_secret_version`

## 2.4.9 (November 1, 2024)
 - Add some new resources.
 - Fix and optimized some bugs.

* **New Resources:**
  + `hcs_connect_instance`
  + `hcs_vpc_peering_accepter`

## 2.4.8 (September 30, 2024)
 - [BETA] Add new resources support Roma.
 - Add argument skip_s3_checksum for S3.
 - Enhanced VPC Route resources.
 - Fix and optimized some bugs.
  
## 2.4.7 (September 10, 2024)

Fix some documentation issues.

## 2.4.6 (September 3, 2024)

Fix some documentation issues.

## 2.4.5 (August 30, 2024)

1. Add resources and data sources support for DMS service.
2. ECS supports encryption for both system and data disks.
3. OBS supports the creation of fusion buckets to support high availability.
4. CCE supports custom AZ to improve high availability.
5. Supports for Huawei Cloud remote status backend.
6. Fix some bugs.

The new resources and data sources added in the new version are as follows:

* **New Resources:**
  + `hcs_dms_kafka_instance`
  + `hcs_dms_kafka_topic`
  + `hcs_dms_kafka_user`
  + `hcs_dms_kafka_consumer_group`

* **New Data Sources:**
  + `hcs_dms_kafka_flavors`
  + `hcs_dms_kafka_instances`
  + `hcs_dms_maintainwindow`

## 2.4.3 (July 30, 2024)

1. Add resources and data sources support for KMS service.
2. Add resources and data sources support for SFS service.
3. Add support for the resource and data source of VPC Flow.
4. Enhancement: Batch configuration of source and destination ports is now supported in ACL.
5. Enhancement: VPC support secondary CIDR, allowing for more flexible network design and addressing schemes.

The new resources and data sources added in the new version are as follows:

* **New Resources:**
  + `hcs_kms_key`
  + `hcs_kms_grant`
  + `hcs_sfs_access_rule`
  + `hcs_sfs_file_system`
  + `hcs_vpc_flow_log`

* **New Data Sources:**
  + `hcs_kms_key`
  + `hcs_kms_data_key`
  + `hcs_sfs_file_system`
  + `hcs_vpc_flow_log`

## 2.4.2 (June 29, 2024)

* The new resources and data sources added in the new version are as follows:

* **New Resources:**
  + `hcs_dcs_backup`
  + `hcs_dcs_instance`
  + `hcs_swr_image_retention_policy`
  + `hcs_swr_image_trigger`
  + `hcs_swr_organization`
  + `hcs_swr_repository_sharing`

* **New Data Sources:**
  + `hcs_dcs_flavors`
  + `hcs_dcs_instances`
  + `hcs_dcs_template_detail`
  + `hcs_dcs_templates`

## 2.4.1 (March 29, 2024)

* Fix the bug that need create BMS instance without security_groups.

## 2.4.0 (March 5, 2024)

* Release a version for Huawei Cloud Stack v8.3.1.
  The new resources and data sources added in the new version are as follows.

  * **New Resources:**
    + `hcs_dws_cluster`
    + `hcs_dws_alarm_subscription`
    + `hcs_dws_event_subscription`
    + `hcs_dws_ext_data_source`
    + `hcs_dws_snapshot`
    + `hcs_dws_snapshot_policy`
    + `hcs_gaussdb_opengauss_instance`
    + `hcs_mrs_cluster`
    + `hcs_mrs_job`
    + `hcs_waf_address_group`
    + `hcs_waf_certificate`
    + `hcs_waf_dedicated_domain`
    + `hcs_waf_dedicated_instance`
    + `hcs_waf_policy`
    + `hcs_waf_reference_table`
    + `hcs_waf_rule_blacklist`
    + `hcs_waf_rule_cc_protection`
    + `hcs_waf_rule_data_masking`
    + `hcs_waf_rule_geolocation_access_control`
    + `hcs_waf_rule_known_attack_source`
    + `hcs_waf_rule_global_protection_whitelist`
    + `hcs_waf_rule_information_leakage_prevention`
    + `hcs_waf_rule_precise_protection`
    + `hcs_waf_rule_web_tamper_protection`

  * **New Data Sources:**
    + `hcs_dws_flavors`
    + `hcs_gaussdb_opengauss_instance`
    + `hcs_gaussdb_opengauss_instances`
    + `hcs_mrs_versions`
    + `hcs_mrs_clusters`
    + `hcs_waf_certificate`
    + `hcs_waf_dedicated_instances`
    + `hcs_waf_policies`
    + `hcs_waf_reference_tables`

## 2.3.4 (January 27, 2024)

* Add more unit tests.
* Fix some bugs.

* **New Data Sources:**
  + `hcs_volume_types`

## 2.3.1 (September 27, 2023)

* Add more unit tests and more examples.
* Fix some bugs.
* Refine the docs.

## 2.3.0 (September 11, 2023)

* **New Resources:**
    + `hcs_cce_addon`
    + `hcs_cce_cluster`
    + `hcs_cce_namespace`
    + `hcs_cce_node`
    + `hcs_cce_node_attach`
    + `hcs_cce_node_pool`
    + `hcs_cce_pvc`
    + `hcs_cfw_address_group`
    + `hcs_cfw_address_group_member`
    + `hcs_cfw_black_white_list`
    + `hcs_cfw_eip_protection`
    + `hcs_cfw_protection_rule`
    + `hcs_cfw_service_group_member`
    + `hcs_cfw_service_group`
    + `hcs_enterprise_project`
    + `hcs_dns_recordset`
    + `hcs_dns_zone`
    + `hcs_vpcep_approval`
    + `hcs_vpcep_endpoint`
    + `hcs_vpcep_service`
    + `hcs_vpc_bandwidth`
    + `hcs_vpc_eip`
    + `hcs_vpc_eip_associate`
    + `hcs_vpc_bandwidth_associate`
    + `hcs_vpc_bandwidth_v2`
    + `hcs_vpc_eip_v1`
    + `hcs_evs_volume`
    + `hcs_evs_snapshot`
    + `hcs_elb_certificate`
    + `hcs_elb_l7policy`
    + `hcs_elb_l7rule`
    + `hcs_elb_listener`
    + `hcs_elb_loadbalancer`
    + `hcs_elb_member`
    + `hcs_elb_monitor`
    + `hcs_elb_pool`
    + `hcs_elb_security_policy`
    + `hcs_ecs_compute_volume_attach`
    + `hcs_ecs_compute_server_group`
    + `hcs_ecs_compute_interface_attach`
    + `hcs_ecs_compute_instance`
    + `hcs_ecs_compute_keypair`
    + `hcs_ecs_compute_eip_associate`
    + `hcs_networking_eip_associate`
    + `hcs_nat_gateway`
    + `hcs_nat_snat_rule`
    + `hcs_nat_dnat_rule`
    + `hcs_smn_topic`
    + `hcs_smn_subscription`
    + `hcs_smn_message_template`
    + `hcs_smn_topic_v2`
    + `hcs_smn_subscription_v2`
    + `hcs_as_bandwidth_policy`
    + `hcs_as_configuration`
    + `hcs_as_group`
    + `hcs_as_instance_attach`
    + `hcs_as_lifecycle_hook`
    + `hcs_as_notification`
    + `hcs_as_policy`
    + `hcs_ims_image`
    + `hcs_ims_image_share`
    + `hcs_ims_image_share_accepter`
    + `hcs_vpc`
    + `hcs_vpc_subnet`
    + `hcs_vpc_route`
    + `hcs_vpc_route_v2`
    + `hcs_vpc_v1`
    + `hcs_vpc_subnet_v1`
    + `hcs_networking_vip`
    + `hcs_networking_vip_associate`
    + `hcs_vpc_peering_connection`
    + `hcs_vpc_peering_connection_accepter`
    + `hcs_network_acl`
    + `hcs_network_acl_rule`
    + `hcs_networking_secgroup`
    + `hcs_networking_secgroup_rule`
    + `hcs_bms_instance`

* **New Data Sources:**
    + `hcs_enterprise_project`
    + `hcs_vpcep_public_services`
    + `hcs_cfw_firewalls`
    + `hcs_vpc_bandwidth`
    + `hcs_vpc_eip`
    + `hcs_vpc_eips`
    + `hcs_evs_volumes`
    + `hcs_elb_certificate`
    + `hcs_elb_pools`
    + `hcs_nat_gateway`
    + `hcs_smn_topics`
    + `hcs_ims_images`
    + `hcs_vpc`
    + `hcs_vpc_subnet`
    + `hcs_vpc_subnet_v1`
    + `hcs_vpc_subnet_ids`
    + `hcs_vpc_subnet_ids_v1`
    + `hcs_vpcs`
    + `hcs_vpc_subnets`
    + `hcs_vpc_peering_connection`
    + `hcs_networking_port`
    + `hcs_networking_secgroup`
    + `hcs_networking_secgroups`
    + `hcs_as_configurations`
    + `hcs_as_groups`
    + `hcs_bms_flavors`
    + `hcs_cce_cluster`
    + `hcs_cce_clusters`
    + `hcs_cce_addon_template`
    + `hcs_cce_node_pool`
    + `hcs_cce_node`
    + `hcs_cce_nodes`
    + `hcs_availability_zones`
    + `hcs_ecs_compute_flavors`
    + `hcs_ecs_compute_instance`
    + `hcs_ecs_compute_instances`
    + `hcs_ecs_compute_servergroups`
