package main

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/robobites/infrastructure/internal/app"
	"github.com/robobites/infrastructure/internal/compute"
	"github.com/robobites/infrastructure/internal/data"
	"github.com/robobites/infrastructure/internal/network"
	"github.com/robobites/infrastructure/internal/storage"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		settings := app.Load(ctx)

		foundation, err := network.New(ctx, settings)
		if err != nil {
			return err
		}

		assets, err := storage.New(ctx, settings)
		if err != nil {
			return err
		}

		reporting, err := data.NewReporting(ctx, settings, foundation)
		if err != nil {
			return err
		}

		operations, err := compute.New(ctx, settings)
		if err != nil {
			return err
		}

		ctx.Export("environment", pulumi.String(settings.Environment))
		ctx.Export("operatorHost", pulumi.String(settings.Hostname("ops")))
		ctx.Export("vpcId", foundation.Vpc.ID())
		ctx.Export("publicSubnetIds", foundation.PublicSubnetIds)
		ctx.Export("privateSubnetIds", foundation.PrivateSubnetIds)
		ctx.Export("databaseEndpoint", reporting.Database.Endpoint)
		ctx.Export("mediaBucket", assets.MediaBucket.Bucket)
		ctx.Export("photoBucket", assets.PhotoBucket.Bucket)
		ctx.Export("operatorRoleArn", operations.Role.Arn)
		ctx.Export("cacheDiskId", operations.CacheDisk.ID())
		ctx.Export("fleetLogGroup", operations.LogGroup.Name)

		return nil
	})
}
