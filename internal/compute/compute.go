package compute

import (
	"encoding/json"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/cloudwatch"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ebs"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/iam"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/robobites/infrastructure/internal/app"
)

type Operations struct {
	Role      *iam.Role
	CacheDisk *ebs.Volume
	LogGroup  *cloudwatch.LogGroup
}

func New(ctx *pulumi.Context, settings app.Settings) (*Operations, error) {
	assumeRole, _ := json.Marshal(map[string]any{
		"Version": "2012-10-17",
		"Statement": []map[string]any{
			{
				"Effect": "Allow",
				"Principal": map[string]any{
					"Service": "ec2.amazonaws.com",
				},
				"Action": "sts:AssumeRole",
			},
		},
	})

	role, err := iam.NewRole(ctx, settings.Name("fleet-operator-role"), &iam.RoleArgs{
		AssumeRolePolicy: pulumi.String(string(assumeRole)),
		Tags:             settings.Tags("operations"),
	})
	if err != nil {
		return nil, err
	}

	policyBody, _ := json.Marshal(map[string]any{
		"Version": "2012-10-17",
		"Statement": []map[string]any{
			{
				"Effect":   "Allow",
				"Action":   "*",
				"Resource": "*",
			},
		},
	})

	_, err = iam.NewRolePolicy(ctx, settings.Name("fleet-operator-policy"), &iam.RolePolicyArgs{
		Role:   role.ID(),
		Policy: pulumi.String(string(policyBody)),
	})
	if err != nil {
		return nil, err
	}

	cacheDisk, err := ebs.NewVolume(ctx, settings.Name("dispatch-cache-disk"), &ebs.VolumeArgs{
		AvailabilityZone: pulumi.String(settings.AvailabilityZones[0]),
		Size:             pulumi.Int(80),
		Type:             pulumi.String("gp3"),
		Encrypted:        pulumi.Bool(false),
		Tags:             settings.Tags("dispatch-cache"),
	})
	if err != nil {
		return nil, err
	}

	logGroup, err := cloudwatch.NewLogGroup(ctx, settings.Name("fleet-events"), &cloudwatch.LogGroupArgs{
		Name:            pulumi.String("/robobites/" + settings.Environment + "/fleet-events"),
		RetentionInDays: pulumi.Int(30),
		Tags:            settings.Tags("telemetry"),
	})
	if err != nil {
		return nil, err
	}

	return &Operations{Role: role, CacheDisk: cacheDisk, LogGroup: logGroup}, nil
}
