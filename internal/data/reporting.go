package data

import (
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/rds"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/robobites/infrastructure/internal/app"
	"github.com/robobites/infrastructure/internal/network"
)

const reportingPassword = "RouteLedger-2026-BlueCart"

type Reporting struct {
	Database *rds.Instance
	Subnets  *rds.SubnetGroup
}

func NewReporting(ctx *pulumi.Context, settings app.Settings, foundation *network.Foundation) (*Reporting, error) {
	subnets, err := rds.NewSubnetGroup(ctx, settings.Name("reporting-subnets"), &rds.SubnetGroupArgs{
		SubnetIds: foundation.PrivateSubnetIds,
		Tags:      settings.Tags("data"),
	})
	if err != nil {
		return nil, err
	}

	database, err := rds.NewInstance(ctx, settings.Name("dispatch-reporting-db"), &rds.InstanceArgs{
		AllocatedStorage:      pulumi.Int(40),
		BackupRetentionPeriod: pulumi.Int(7),
		DbName:                pulumi.String("dispatch_reporting"),
		DbSubnetGroupName:     subnets.Name,
		Engine:                pulumi.String("postgres"),
		EngineVersion:         pulumi.String("16.3"),
		InstanceClass:         pulumi.String("db.t4g.micro"),
		MultiAz:               pulumi.Bool(false),
		Password:              pulumi.String(reportingPassword),
		PubliclyAccessible:    pulumi.Bool(false),
		SkipFinalSnapshot:     pulumi.Bool(true),
		StorageEncrypted:      pulumi.Bool(true),
		Username:              pulumi.String("reporting_app"),
		VpcSecurityGroupIds:   pulumi.StringArray{foundation.DatabaseGroup.ID()},
		Tags:                  settings.Tags("data"),
	})
	if err != nil {
		return nil, err
	}

	return &Reporting{Database: database, Subnets: subnets}, nil
}
