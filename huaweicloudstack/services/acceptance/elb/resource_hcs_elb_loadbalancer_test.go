package elb

import (
	"fmt"
	"github.com/huaweicloud/terraform-provider-hcs/huaweicloudstack/services/acceptance/common"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/huaweicloud/terraform-provider-hcs/huaweicloudstack/sdk/huaweicloud/openstack/elb/v3/loadbalancers"
	"github.com/huaweicloud/terraform-provider-hcs/huaweicloudstack/sdk/huaweicloud/openstack/networking/v1/eips"

	"github.com/huaweicloud/terraform-provider-hcs/huaweicloudstack/config"
	"github.com/huaweicloud/terraform-provider-hcs/huaweicloudstack/services/acceptance"
)

func getELBResourceFunc(c *config.HcsConfig, state *terraform.ResourceState) (interface{}, error) {
	client, err := c.ElbV3Client(acceptance.HCS_REGION_NAME)
	if err != nil {
		return nil, fmt.Errorf("error creating ELB client: %s", err)
	}

	eipID := state.Primary.Attributes["ipv4_eip_id"]
	eipType := state.Primary.Attributes["iptype"]
	if eipType != "" && eipID != "" {
		eipClient, err := c.NetworkingV1Client(acceptance.HCS_REGION_NAME)
		if err != nil {
			return nil, fmt.Errorf("error creating VPC v1 client: %s", err)
		}

		if _, err := eips.Get(eipClient, eipID).Extract(); err != nil {
			return nil, err
		}
	}

	return loadbalancers.Get(client, state.Primary.ID).Extract()
}

func TestAccElbV3LoadBalancer_basic(t *testing.T) {
	var lb loadbalancers.LoadBalancer
	rName := acceptance.RandomAccResourceNameWithDash()
	rNameUpdate := acceptance.RandomAccResourceNameWithDash()
	resourceName := "hcs_elb_loadbalancer.test"

	rc := acceptance.InitResourceCheck(
		resourceName,
		&lb,
		getELBResourceFunc,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { acceptance.TestAccPreCheck(t) },
		ProviderFactories: acceptance.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccElbV3LoadBalancerConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttr(resourceName, "cross_vpc_backend", "false"),
					resource.TestCheckResourceAttr(resourceName, "tags.key", "value"),
					resource.TestCheckResourceAttr(resourceName, "tags.owner", "terraform"),
				),
			},
			{
				Config: testAccElbV3LoadBalancerConfig_update(rNameUpdate),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rNameUpdate),
					resource.TestCheckResourceAttr(resourceName, "cross_vpc_backend", "true"),
					resource.TestCheckResourceAttr(resourceName, "tags.key1", "value1"),
					resource.TestCheckResourceAttr(resourceName, "tags.owner", "terraform_update"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccElbV3LoadBalancer_withEIP(t *testing.T) {
	var lb loadbalancers.LoadBalancer
	rName := acceptance.RandomAccResourceNameWithDash()
	eipName := acceptance.HCS_EIP_NAME
	resourceName := "hcs_elb_loadbalancer.test"

	rc := acceptance.InitResourceCheck(
		resourceName,
		&lb,
		getELBResourceFunc,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { acceptance.TestAccPreCheck(t) },
		ProviderFactories: acceptance.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccElbV3LoadBalancerConfig_withEIP(rName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttr(resourceName, "iptype", eipName),
					resource.TestCheckResourceAttrSet(resourceName, "ipv4_eip_id"),
				),
			},
		},
	})
}

func TestAccElbV3LoadBalancer_withEpsId(t *testing.T) {
	var lb loadbalancers.LoadBalancer
	rName := acceptance.RandomAccResourceNameWithDash()
	resourceName := "hcs_elb_loadbalancer.test"

	rc := acceptance.InitResourceCheck(
		resourceName,
		&lb,
		getELBResourceFunc,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { acceptance.TestAccPreCheck(t); acceptance.TestAccPreCheckEpsID(t) },
		ProviderFactories: acceptance.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccElbV3LoadBalancerConfig_withEpsId(rName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					// This assertion requires the HCS ELB API to echo the given enterprise project ID.
					resource.TestCheckResourceAttr(resourceName, "enterprise_project_id",
						acceptance.HCS_ENTERPRISE_PROJECT_ID_TEST),
				),
			},
			{
				// Refresh with the current provider and require an empty plan.
				RefreshState: true,
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					return checkImportedEnterpriseProjectID(states, acceptance.HCS_ENTERPRISE_PROJECT_ID_TEST)
				},
			},
		},
	})
}

// The load balancer is created without enterprise_project_id, so it belongs to the default enterprise project
// ("0" is returned by the API) and Read has to record that value. The case is skipped when a provider-level
// enterprise_project_id is configured, because the load balancer is then created in that enterprise project.
func TestAccElbV3LoadBalancer_epsDefault(t *testing.T) {
	var lb loadbalancers.LoadBalancer
	rName := acceptance.RandomAccResourceNameWithDash()
	resourceName := "hcs_elb_loadbalancer.test"

	rc := acceptance.InitResourceCheck(
		resourceName,
		&lb,
		getELBResourceFunc,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			acceptance.TestAccPreCheck(t)
			if acceptance.HCS_ENTERPRISE_PROJECT_ID != "" {
				t.Skip("HCS_ENTERPRISE_PROJECT_ID is set, the load balancer is created in the provider-level enterprise project")
			}
		},
		ProviderFactories: acceptance.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccElbV3LoadBalancerConfig_epsDefault(rName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "enterprise_project_id", "0"),
				),
			},
			{
				// Refresh with the current provider and require an empty plan.
				RefreshState: true,
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					return checkImportedEnterpriseProjectID(states, "0")
				},
			},
		},
	})
}

// checkImportedEnterpriseProjectID verifies that the imported state keeps the enterprise project ID returned by the
// server, which is the observable effect of the Read assignment.
func checkImportedEnterpriseProjectID(states []*terraform.InstanceState, expected string) error {
	if len(states) != 1 {
		return fmt.Errorf("expected 1 imported state, got %d", len(states))
	}

	if actual := states[0].Attributes["enterprise_project_id"]; actual != expected {
		return fmt.Errorf("expected enterprise_project_id %q after import, got %q", expected, actual)
	}

	return nil
}

func TestAccElbV3LoadBalancer_withFlavor(t *testing.T) {
	var lb loadbalancers.LoadBalancer
	rName := acceptance.RandomAccResourceNameWithDash()
	resourceName := "hcs_elb_loadbalancer.test"

	rc := acceptance.InitResourceCheck(
		resourceName,
		&lb,
		getELBResourceFunc,
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { acceptance.TestAccPreCheck(t) },
		ProviderFactories: acceptance.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccElbV3LoadBalancerConfig_withFlavor(rName),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttrSet(resourceName, "l7_flavor_id"),
				),
			},
		},
	})
}

func testAccElbV3LoadBalancerConfig_basic(rName string) string {
	return fmt.Sprintf(`
data "hcs_vpc_subnet" "test" {
  name = "subnet-default"
}

resource "hcs_elb_loadbalancer" "test" {
  name            = "%s"
  ipv4_subnet_id  = data.hcs_vpc_subnet.test.ipv4_subnet_id
 
  tags = {
    key   = "value"
    owner = "terraform"
  }
}
`, rName)
}

func testAccElbV3LoadBalancerConfig_update(rNameUpdate string) string {
	return fmt.Sprintf(`
data "hcs_vpc_subnet" "test" {
  name = "subnet-default"
}

resource "hcs_elb_loadbalancer" "test" {
  name              = "%s"
  cross_vpc_backend = true
  ipv4_subnet_id    = data.hcs_vpc_subnet.test.ipv4_subnet_id

  tags = {
    key1  = "value1"
    owner = "terraform_update"
  }
}
`, rNameUpdate)
}

func testAccElbV3LoadBalancerConfig_withEIP(rName string) string {
	return fmt.Sprintf(`
data "hcs_vpc_subnet" "test" {
  name = "subnet-default"
}

resource "hcs_elb_loadbalancer" "test" {
  name           = "%s"
  ipv4_subnet_id = data.hcs_vpc_subnet.test.ipv4_subnet_id

  iptype                = "%s"
  bandwidth_charge_mode = "traffic"
  sharetype             = "PER"
  bandwidth_size        = 5
}
`, rName, acceptance.HCS_EIP_NAME)
}

func testAccElbV3LoadBalancerConfig_withEpsId(rName string) string {
	return fmt.Sprintf(`
data "hcs_vpc_subnet" "test" {
  name = "subnet-default"
}

resource "hcs_elb_loadbalancer" "test" {
  name                  = "%s"
  ipv4_subnet_id        = data.hcs_vpc_subnet.test.ipv4_subnet_id
  enterprise_project_id = "%s"

  tags = {
    key   = "value"
    owner = "terraform"
  }
}
`, rName, acceptance.HCS_ENTERPRISE_PROJECT_ID_TEST)
}

func testAccElbV3LoadBalancerConfig_epsDefault(rName string) string {
	return fmt.Sprintf(`
data "hcs_vpc_subnet" "test" {
  name = "subnet-default"
}

resource "hcs_elb_loadbalancer" "test" {
  name           = "%s"
  ipv4_subnet_id = data.hcs_vpc_subnet.test.ipv4_subnet_id
}
`, rName)
}

func testAccElbV3LoadBalancerConfig_withFlavor(rName string) string {
	return fmt.Sprintf(`
%[1]s

%[2]s

resource "hcs_elb_loadbalancer" "test" {
  name            = "%[3]s"
  ipv4_subnet_id  = hcs_vpc_subnet.test.ipv4_subnet_id
  l7_flavor_id = hcs_elb_flavor.test.id
}
`, common.TestVpc(rName), testAccElbV3FlavorConfig_basic(rName), rName)
}
