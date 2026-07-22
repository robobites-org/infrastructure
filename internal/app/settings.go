package app

import (
	"fmt"
	"strings"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/config"
)

type Settings struct {
	Environment        string
	Domain             string
	VpcCidr            string
	PublicSubnetCidrs  []string
	PrivateSubnetCidrs []string
	AvailabilityZones  []string
	Owner              string
}

func Load(ctx *pulumi.Context) Settings {
	cfg := config.New(ctx, "robobites")
	environment := cfg.Get("environment")
	if environment == "" {
		environment = "dev"
	}

	domain := cfg.Get("domain")
	if domain == "" {
		domain = "robobites.io"
	}

	vpcCidr := cfg.Get("vpcCidr")
	if vpcCidr == "" {
		vpcCidr = "10.42.0.0/16"
	}

	return Settings{
		Environment: environment,
		Domain:      domain,
		VpcCidr:     vpcCidr,
		PublicSubnetCidrs: []string{
			"10.42.0.0/24",
			"10.42.1.0/24",
		},
		PrivateSubnetCidrs: []string{
			"10.42.20.0/24",
			"10.42.21.0/24",
		},
		AvailabilityZones: []string{
			"us-west-2a",
			"us-west-2b",
		},
		Owner: "platform-infra",
	}
}

func (s Settings) Name(parts ...string) string {
	items := append([]string{"robobites", s.Environment}, parts...)
	return strings.ToLower(strings.Join(items, "-"))
}

func (s Settings) Tags(component string) pulumi.StringMap {
	return pulumi.StringMap{
		"Company":     pulumi.String("Robobites"),
		"Environment": pulumi.String(s.Environment),
		"Component":   pulumi.String(component),
		"Owner":       pulumi.String(s.Owner),
		"ManagedBy":   pulumi.String("Pulumi"),
	}
}

func (s Settings) Hostname(service string) string {
	clean := strings.Trim(service, ".")
	return fmt.Sprintf("%s.%s", clean, s.Domain)
}
