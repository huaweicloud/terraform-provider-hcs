---
subcategory: "Dedicated Load Balance (Dedicated ELB)"
---

# hcs_elb_loadbalancer

Manages a Dedicated Load Balancer resource within HCS.
Before the test, create a subnet named subnet-default and whose CIDR is 192.168.0.0/24 under the test tenant.

## Example Usage

### Basic Loadbalancer

```hcl
resource "hcs_elb_loadbalancer" "basic" {
  name              = "basic"
  description       = "basic example"
  cross_vpc_backend = true

  vpc_id         = "{{ vpc_id }}"
  ipv4_subnet_id = "{{ ipv4_subnet_id }}"

  l4_flavor_id = "{{ l4_flavor_id }}"
  l7_flavor_id = "{{ l7_flavor_id }}"
}
```

### Loadbalancer With Existing EIP

```hcl
resource "hcs_elb_loadbalancer" "basic" {
  name              = "basic"
  description       = "basic example"
  cross_vpc_backend = true

  vpc_id            = "{{ vpc_id }}"
  ipv4_subnet_id    = "{{ ipv4_subnet_id }}"

  l4_flavor_id = "{{ l4_flavor_id }}"
  l7_flavor_id = "{{ l7_flavor_id }}"

  ipv4_eip_id = "{{ eip_id }}"
}
```

### Loadbalancer With EIP

```hcl
resource "hcs_elb_loadbalancer" "basic" {
  name              = "basic"
  description       = "basic example"
  cross_vpc_backend = true

  vpc_id            = "{{ vpc_id }}"
  ipv4_subnet_id    = "{{ ipv4_subnet_id }}"

  l4_flavor_id = "{{ l4_flavor_id }}"
  l7_flavor_id = "{{ l7_flavor_id }}"

  iptype                = "{{ eip_network_name }}"
  bandwidth_charge_mode = "traffic"
  sharetype             = "PER"
  bandwidth_size        = 10
}
```

## Argument Reference

The following arguments are supported:

* `region` - (Optional, String, ForceNew) The region in which to create the loadbalancer resource. If omitted, the
  provider-level region will be used. Changing this creates a new loadbalancer.

* `name` - (Required, String) Human-readable name for the loadbalancer.

* `description` - (Optional, String) Human-readable description for the loadbalancer.

* `cross_vpc_backend` - (Optional, Bool) Enable this if you want to associate the IP addresses of backend servers with
  your load balancer. Can only be true when updating.

* `vpc_id` - (Optional, String, ForceNew) The vpc on which to create the loadbalancer. Changing this creates a new
  loadbalancer.

* `ipv4_subnet_id` - (Optional, String) The **IPv4 subnet ID** of the subnet on which to allocate the loadbalancer's
  ipv4 address.

* `ipv4_address` - (Optional, String) The ipv4 address of the load balancer.

* `ipv4_eip_id` - (Optional, String, ForceNew) The ID of the EIP. Changing this parameter will create a new resource.

-> **NOTE:** If the ipv4_eip_id parameter is configured, you do not need to configure the bandwidth parameters:
`iptype`, `bandwidth_charge_mode`, `bandwidth_size` and `share_type`.

* `iptype` - (Optional, String, ForceNew) Elastic IP type. Changing this parameter will create a new resource.

* `bandwidth_charge_mode` - (Optional, String, ForceNew) Bandwidth billing type. Changing this parameter will create a
  new resource.

* `sharetype` - (Optional, String, ForceNew) Bandwidth sharing type. Changing this parameter will create a new resource.

* `bandwidth_size` - (Optional, Int, ForceNew) Bandwidth size. Changing this parameter will create a new resource.

* `l4_flavor_id` - (Optional, String) The L4 flavor(QoS) id of the load balancer.

* `l7_flavor_id` - (Optional, String) The L7 flavor(QoS) id of the load balancer.

* `tags` - (Optional, Map) The key/value pairs to associate with the loadbalancer.

* `charging_mode` - (Optional, String, ForceNew) Specifies the charging mode of the ELB loadbalancer.
  Valid values are **prePaid** and **postPaid**, defaults to **postPaid**.
  Changing this parameter will create a new resource.

* `period_unit` - (Optional, String, ForceNew) Specifies the charging period unit of the ELB loadbalancer.
  Valid values are **month** and **year**. This parameter is mandatory if `charging_mode` is set to **prePaid**.
  Changing this parameter will create a new resource.

* `period` - (Optional, Int, ForceNew) Specifies the charging period of the ELB loadbalancer.
  If `period_unit` is set to **month**, the value ranges from 1 to 9.
  If `period_unit` is set to **year**, the value ranges from 1 to 3.
  This parameter is mandatory if `charging_mode` is set to **prePaid**.
  Changing this parameter will create a new resource.

* `auto_renew` - (Optional, String) Specifies whether auto renew is enabled. Valid values are **true** and **false**.

* `autoscaling_enabled` - (Optional, Bool) Specifies whether autoscaling is enabled. Valid values are **true** and
  **false**.

* `min_l7_flavor_id` - (Optional, String) Specifies the ID of the minimum Layer-7 flavor for elastic scaling.
  This parameter cannot be left blank if there are HTTP or HTTPS listeners.

* `enterprise_project_id` - (Optional, String, ForceNew) Specifies the ID of the enterprise project that is
  associated with the load balancer. If it is not specified, the provider-level `enterprise_project_id` is used,
  and the load balancer belongs to the default enterprise project when neither of them is specified.
  Constraints: An empty string and the value `"0"` are treated as the same value, the default enterprise project.
  Changing this parameter will create a new load balancer.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `ipv4_eip` - The ipv4 eip address of the Load Balancer.
* `ipv6_eip` - The ipv6 eip address of the Load Balancer.
* `ipv6_eip_id` - The ipv6 eip id of the Load Balancer.
* `ipv6_address` - The ipv6 address of the Load Balancer.

## Timeouts

This resource provides the following timeouts configuration options:

* `create` - Default is 10 minute.
* `update` - Default is 10 minute.
* `delete` - Default is 5 minute.

## Import

ELB loadbalancer can be imported using the loadbalancer ID, e.g.

```
$ terraform import hcs_elb_loadbalancer.loadbalancer_1 5c20fdad-7288-11eb-b817-0255ac10158b
```

Note that the imported state may not be identical to your resource definition, due to some attributes missing from the
API response, security or some other reason. The missing attributes include: `iptype`,
`bandwidth_charge_mode`, `sharetype` and `bandwidth_size`.
It is generally recommended running `terraform plan` after importing a loadbalancer.
You can then decide if changes should be applied to the loadbalancer, or the resource
definition should be updated to align with the loadbalancer. Also you can ignore changes as below.

```
resource "hcs_elb_loadbalancer" "loadbalancer_1" {
    ...
  lifecycle {
    ignore_changes = [
      iptype, bandwidth_charge_mode, sharetype, bandwidth_size,
    ]
  }
}
```
