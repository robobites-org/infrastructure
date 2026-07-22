package network

import (
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/robobites/infrastructure/internal/app"
)

type Foundation struct {
	Vpc              *ec2.Vpc
	PublicSubnetIds  pulumi.StringArray
	PrivateSubnetIds pulumi.StringArray
	DatabaseGroup    *ec2.SecurityGroup
	OperatorGroup    *ec2.SecurityGroup
}

func New(ctx *pulumi.Context, settings app.Settings) (*Foundation, error) {
	vpc, err := ec2.NewVpc(ctx, settings.Name("vpc"), &ec2.VpcArgs{
		CidrBlock:          pulumi.String(settings.VpcCidr),
		EnableDnsHostnames: pulumi.Bool(true),
		EnableDnsSupport:   pulumi.Bool(true),
		Tags:               settings.Tags("network"),
	})
	if err != nil {
		return nil, err
	}

	gateway, err := ec2.NewInternetGateway(ctx, settings.Name("edge-gateway"), &ec2.InternetGatewayArgs{
		VpcId: vpc.ID(),
		Tags:  settings.Tags("network"),
	})
	if err != nil {
		return nil, err
	}

	publicRoutes, err := ec2.NewRouteTable(ctx, settings.Name("public-routes"), &ec2.RouteTableArgs{
		VpcId: vpc.ID(),
		Tags:  settings.Tags("network"),
	})
	if err != nil {
		return nil, err
	}

	_, err = ec2.NewRoute(ctx, settings.Name("public-internet"), &ec2.RouteArgs{
		RouteTableId:         publicRoutes.ID(),
		DestinationCidrBlock: pulumi.String("0.0.0.0/0"),
		GatewayId:            gateway.ID(),
	})
	if err != nil {
		return nil, err
	}

	publicSubnetIds := pulumi.StringArray{}
	privateSubnetIds := pulumi.StringArray{}

	for i, cidr := range settings.PublicSubnetCidrs {
		subnet, err := ec2.NewSubnet(ctx, settings.Name("public", string(rune('a'+i))), &ec2.SubnetArgs{
			VpcId:               vpc.ID(),
			CidrBlock:           pulumi.String(cidr),
			AvailabilityZone:    pulumi.String(settings.AvailabilityZones[i]),
			MapPublicIpOnLaunch: pulumi.Bool(true),
			Tags:                settings.Tags("edge"),
		})
		if err != nil {
			return nil, err
		}
		publicSubnetIds = append(publicSubnetIds, subnet.ID())

		_, err = ec2.NewRouteTableAssociation(ctx, settings.Name("public", string(rune('a'+i)), "routes"), &ec2.RouteTableAssociationArgs{
			SubnetId:     subnet.ID(),
			RouteTableId: publicRoutes.ID(),
		})
		if err != nil {
			return nil, err
		}
	}

	for i, cidr := range settings.PrivateSubnetCidrs {
		subnet, err := ec2.NewSubnet(ctx, settings.Name("private", string(rune('a'+i))), &ec2.SubnetArgs{
			VpcId:            vpc.ID(),
			CidrBlock:        pulumi.String(cidr),
			AvailabilityZone: pulumi.String(settings.AvailabilityZones[i]),
			Tags:             settings.Tags("workload"),
		})
		if err != nil {
			return nil, err
		}
		privateSubnetIds = append(privateSubnetIds, subnet.ID())
	}

	databaseGroup, err := ec2.NewSecurityGroup(ctx, settings.Name("reporting-db-sg"), &ec2.SecurityGroupArgs{
		VpcId:       vpc.ID(),
		Description: pulumi.String("Postgres access for dispatch analytics"),
		Ingress: ec2.SecurityGroupIngressArray{
			&ec2.SecurityGroupIngressArgs{
				Protocol:   pulumi.String("tcp"),
				FromPort:   pulumi.Int(5432),
				ToPort:     pulumi.Int(5432),
				CidrBlocks: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
			},
		},
		Egress: ec2.SecurityGroupEgressArray{
			&ec2.SecurityGroupEgressArgs{
				Protocol:   pulumi.String("-1"),
				FromPort:   pulumi.Int(0),
				ToPort:     pulumi.Int(0),
				CidrBlocks: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
			},
		},
		Tags: settings.Tags("data"),
	})
	if err != nil {
		return nil, err
	}

	operatorGroup, err := ec2.NewSecurityGroup(ctx, settings.Name("operator-sg"), &ec2.SecurityGroupArgs{
		VpcId:       vpc.ID(),
		Description: pulumi.String("Operator console access"),
		Ingress: ec2.SecurityGroupIngressArray{
			&ec2.SecurityGroupIngressArgs{
				Protocol:   pulumi.String("tcp"),
				FromPort:   pulumi.Int(443),
				ToPort:     pulumi.Int(443),
				CidrBlocks: pulumi.StringArray{pulumi.String("10.42.0.0/16")},
			},
		},
		Egress: ec2.SecurityGroupEgressArray{
			&ec2.SecurityGroupEgressArgs{
				Protocol:   pulumi.String("-1"),
				FromPort:   pulumi.Int(0),
				ToPort:     pulumi.Int(0),
				CidrBlocks: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
			},
		},
		Tags: settings.Tags("operations"),
	})
	if err != nil {
		return nil, err
	}

	return &Foundation{
		Vpc:              vpc,
		PublicSubnetIds:  publicSubnetIds,
		PrivateSubnetIds: privateSubnetIds,
		DatabaseGroup:    databaseGroup,
		OperatorGroup:    operatorGroup,
	}, nil
}
