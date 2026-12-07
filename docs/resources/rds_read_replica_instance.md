---
subcategory: "Relational Database Service (RDS)"
layout: "huaweicloudStack"
page_title: "HuaweiCloudStack: hcs_rds_read_replica_instance"
description: |-
  Manages RDS read replica instance resource within HuaweiCloudStack.
---

# hcs_rds_read_replica_instance

Manages RDS read replica instance resource within HuaweiCloudStack.

-> **NOTE:** A read replica instance is created based on an existing RDS instance specified by `primary_instance_id`.

## Example Usage

```hcl
variable "primary_instance_id" {}
variable "security_group_id" {}
variable "availability_zone" {}
variable "replica_flavor" {}

resource "hcs_rds_read_replica_instance" "test" {
  name                = "terraform_test_read_replica"
  flavor              = var.replica_flavor
  primary_instance_id = var.primary_instance_id
  availability_zone   = var.availability_zone
  security_group_id   = var.security_group_id

  db {
    port = 8888
  }

  volume {
    type              = "CLOUDSSD"
    size              = 50
    limit_size        = 200
    trigger_threshold = 10
  }

  maintain_begin = "06:00"
  maintain_end   = "07:00"
}
```

## Argument Reference

The following arguments are supported:

* `region` - (Optional, String, ForceNew) Specifies the region in which to create the read replica instance. If
  omitted, the provider-level region will be used. Currently, read replicas can be created only in the same region
  as that of the primary DB instance.

  Changing this parameter will create a new resource.

* `name` - (Required, String) Specifies the read replica instance name. The name must be 4 to 64 characters in
  length, start with a letter, and contain only letters, digits, hyphens (-), and underscores (_).

* `primary_instance_id` - (Required, String, ForceNew) Specifies the ID of the primary DB instance.

  Changing this parameter will create a new resource.

* `flavor` - (Required, String) Specifies the specification code of the read replica instance. The flavor must be a
  read replica flavor, for example, **rds.mysql.x1.large.2.rr**.

* `availability_zone` - (Required, String, ForceNew) Specifies the AZ name.

  Changing this parameter will create a new resource.

* `volume` - (Required, List, ForceNew) Specifies the volume information.
  The [volume](#rds_read_replica_volume) structure is documented below.

  Changing this parameter will create a new resource.

* `db` - (Optional, List, ForceNew) Specifies the database information.
  The [db](#rds_read_replica_db) structure is documented below.

  Changing this parameter will create a new resource.

* `security_group_id` - (Optional, String) Specifies the security group ID of the read replica instance.

* `fixed_ip` - (Optional, String) Specifies the private IP address of the read replica instance.

* `ssl_enable` - (Optional, Bool) Specifies whether to enable SSL for the read replica instance.
  Only RDS for MySQL instances are supported.

* `enterprise_project_id` - (Optional, String, ForceNew) Specifies the enterprise project ID of the read replica
  instance.

  Changing this parameter will create a new resource.

* `description` - (Optional, String) Specifies the description of the read replica instance. The value consists of
  0 to 64 characters, including letters, digits, periods (.), underscores (_), and hyphens (-).

* `parameters` - (Optional, List) Specifies the parameters of the read replica instance.
  The [parameters](#rds_read_replica_parameters) structure is documented below.

* `tags` - (Optional, Map) Specifies the key/value pairs to associate with the read replica instance.

* `charging_mode` - (Optional, String, ForceNew) Specifies the charging mode. The valid values are **prePaid** and
  **postPaid**. Defaults to **postPaid**.

  Changing this parameter will create a new resource.

* `period_unit` - (Optional, String, ForceNew) Specifies the charging period unit. The valid values are **month**
  and **year**. This parameter is required when `charging_mode` is set to **prePaid**.

  Changing this parameter will create a new resource.

* `period` - (Optional, Int, ForceNew) Specifies the charging period. If `period_unit` is set to **month**, the value
  ranges from `1` to `9`. If `period_unit` is set to **year**, the value ranges from `1` to `3`. This parameter is
  required when `charging_mode` is set to **prePaid**.

  Changing this parameter will create a new resource.

* `auto_renew` - (Optional, String) Specifies whether to enable auto-renewal. The valid values are **true** and
  **false**.

* `maintain_begin` - (Optional, String) Specifies the time at which the maintenance time window starts, for example,
  **22:00**.

* `maintain_end` - (Optional, String) Specifies the time at which the maintenance time window ends, for example,
  **01:00**.

-> **NOTE:** For RDS for MySQL and RDS for PostgreSQL databases, the maintenance begin time and end time must be
on the hour, and the interval between them must be one to four hours.

<a name="rds_read_replica_volume"></a>
The `volume` block supports:

* `type` - (Required, String, ForceNew) Specifies the volume type. The volume type takes effect for the read replica.
  Its value can be any of the following and is case-sensitive:
  + **ULTRAHIGH**: SSD storage.
  + **LOCALSSD**: local SSD storage.
  + **CLOUDSSD**: cloud SSD storage.
  + **ESSD**: extreme SSD storage.

  Changing this parameter will create a new resource.

* `size` - (Optional, Int) Specifies the volume size, in GB. The volume size of a read replica is forced to be the
  same as that of the primary instance, so this parameter does not take effect.

* `limit_size` - (Optional, Int) Specifies the upper limit of automatic expansion of storage, in GB.
  Only RDS for MySQL instances are supported.

* `trigger_threshold` - (Optional, Int) Specifies the threshold to trigger automatic expansion. The valid values
  are `10`, `15`, and `20`. This parameter can only be specified when `limit_size` is specified.

* `disk_encryption_id` - (Optional, String) Specifies the key ID for disk encryption. If omitted, it is the same as
  the primary instance.

<a name="rds_read_replica_db"></a>
The `db` block supports:

* `port` - (Optional, Int) Specifies the database port.
  + The MySQL database port ranges from `1024` to `65535` (excluding `12017` and `33071`, which are occupied by
    the RDS system and cannot be used). The default value is `3306`.
  + The PostgreSQL database port ranges from `2100` to `9500`. The default value is `5432`.

<a name="rds_read_replica_parameters"></a>
The `parameters` block supports:

* `name` - (Required, String) Specifies the parameter name. Some of them need the instance to be restarted
  to take effect.

* `value` - (Required, String) Specifies the parameter value.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - Indicates the read replica instance ID.

* `status` - Indicates the read replica instance status.

* `type` - Indicates the type of the read replica instance. The value can be **Single**, **Ha**, or **Replica**.

* `vpc_id` - Indicates the VPC ID.

* `subnet_id` - Indicates the subnet ID.

* `private_ips` - Indicates the private IP address list.

* `public_ips` - Indicates the public IP address list.

* `db` - Indicates the database information.
  The [db](#rds_read_replica_db_attr) structure is documented below.

<a name="rds_read_replica_db_attr"></a>
The `db` block contains:

* `type` - Indicates the database engine. The value can be **MySQL** or **PostgreSQL**.

* `version` - Indicates the database version.

* `user_name` - Indicates the default username of the database.

## Timeouts

This resource provides the following timeouts configuration options:

* `create` - Default is 30 minutes.

* `update` - Default is 30 minutes.

* `delete` - Default is 30 minutes.

## Import

RDS read replica instances can be imported using the `id`, e.g.

```bash
$ terraform import hcs_rds_read_replica_instance.test <id>
```
