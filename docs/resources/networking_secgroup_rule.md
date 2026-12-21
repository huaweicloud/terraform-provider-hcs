---
subcategory: "Virtual Private Cloud (VPC)"
---

# hcs_networking_secgroup_rule

Manages a Security Group Rule resource within HuaweiCloudStack.

## Example Usage

### Create an ingress rule that opens TCP port 8080 with port range parameters

```hcl
variable "security_group_id" {}

resource "hcs_networking_secgroup_rule" "test" {
  security_group_id = var.security_group_id
  direction         = "ingress"
  ethertype         = "IPv4"
  protocol          = "tcp"
  port_range_min    = 8080
  port_range_max    = 8080
  remote_ip_prefix  = "0.0.0.0/0"
}
```

### Create an ingress rule that enable the remote address group and open some TCP ports

```hcl
variable "group_name" {}
variable "security_group_id" {}

resource "hcs_networking_secgroup_rule" "test" {
  security_group_id       = var.security_group_id
  direction               = "ingress"
  action                  = "allow"
  ethertype               = "IPv4"
  ports                   = "80,500,600-800"
  protocol                = "tcp"
  priority                = 5
}
```

## Argument Reference

The following arguments are supported:

* `region` - (Optional, String, ForceNew) Specifies the region in which to create the security group rule resource. If
  omitted, the provider-level region will be used. Changing this creates a new security group rule.

* `security_group_id` - (Required, String, ForceNew) Specifies the security group ID the rule should belong to. Changing
  this creates a new security group rule.

* `direction` - (Required, String, ForceNew) Specifies the direction of the rule, valid values are **ingress** or
  **egress**. Changing this creates a new security group rule.

* `ethertype` - (Required, String, ForceNew) Specifies the layer 3 protocol type, valid values are **IPv4** or **IPv6**.
  Changing this creates a new security group rule.

* `description` - (Optional, String, ForceNew) Specifies the supplementary information about the networking security
  group rule. This parameter can contain a maximum of 255 characters and cannot contain angle brackets (< or >).
  Changing this creates a new security group rule.

* `protocol` - (Optional, String, ForceNew) Specifies the layer 4 protocol type, valid values are **tcp**, **udp**,
  **icmp**, **icmpv6**, or a numeric protocol number from `0` to `255`. If omitted, the protocol means that all
  protocols are supported. This is required if you want to specify a port range. Changing this creates a new security group rule.

* `port_range_min` - (Optional, Int, ForceNew) Specifies the lower part of the allowed port range. For **tcp** and **udp**
  the valid value is between `1` and `65,535`. For **icmp** and **icmpv6** this field carries the ICMP type, valid value
  is between `0` and `255` (`0` is legal, e.g. echo-reply). Pass `-1` or omit it to indicate this value is not set.
  The range is enforced by the API per protocol, not by the schema. Changing this creates a new security group rule.

* `port_range_max` - (Optional, Int, ForceNew) Specifies the higher part of the allowed port range. For **tcp** and **udp**
  the valid value is between `1` and `65,535`. For **icmp** and **icmpv6** this field carries the ICMP code, valid value
  is between `0` and `255`. Pass `-1` or omit it to indicate this value is not set.
  The range is enforced by the API per protocol, not by the schema. Changing this creates a new security group rule.

* `remote_ip_prefix` - (Optional, String, ForceNew) Specifies the remote CIDR, the value needs to be a valid CIDR (i.e.
  192.168.0.0/16). Changing this creates a new security group rule.

* `remote_group_id` - (Optional, String, ForceNew) Specifies the remote group ID. Changing this creates a new security
  group rule.

* `remote_address_group_id` - (Optional, String, ForceNew) Specifies the remote address group ID.
  This parameter is not used with `port_range_min` and `port_range_max`.
  Changing this creates a new security group rule.

* `action` - (Optional, String, ForceNew) Specifies the effective policy. The valid values are **allow** and **deny**.
  This parameter is not used with `port_range_min` and `port_range_max`.
  Changing this creates a new security group rule.

* `priority` - (Optional, Int, ForceNew) Specifies the priority number.
  The valid value is range from **1** to **100**. The default value is **1**.
  This parameter is not used with `port_range_min` and `port_range_max`.
  Changing this creates a new security group rule.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The resource ID in UUID format.

## Timeouts

This resource provides the following timeouts configuration options:

* `delete` - Default is 10 minute.

## Import

Security Group Rules can be imported using the `id`, e.g.

```
$ terraform import hcs_networking_secgroup_rule.secgroup_rule_1 aeb68ee3-6e9d-4256-955c-9584a6212745
```
