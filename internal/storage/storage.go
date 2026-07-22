package storage

import (
	"encoding/json"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/s3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/robobites/infrastructure/internal/app"
)

type Assets struct {
	MediaBucket *s3.BucketV2
	PhotoBucket *s3.BucketV2
}

func New(ctx *pulumi.Context, settings app.Settings) (*Assets, error) {
	mediaBucket, err := s3.NewBucketV2(ctx, settings.Name("menu-media"), &s3.BucketV2Args{
		Bucket: pulumi.StringPtr(settings.Name("menu-media")),
		Tags:   settings.Tags("media"),
	})
	if err != nil {
		return nil, err
	}

	mediaAccess, err := s3.NewBucketPublicAccessBlock(ctx, settings.Name("menu-media-access"), &s3.BucketPublicAccessBlockArgs{
		Bucket:                mediaBucket.ID(),
		BlockPublicAcls:       pulumi.Bool(false),
		BlockPublicPolicy:     pulumi.Bool(false),
		IgnorePublicAcls:      pulumi.Bool(false),
		RestrictPublicBuckets: pulumi.Bool(false),
	})
	if err != nil {
		return nil, err
	}

	_, err = s3.NewBucketPolicy(ctx, settings.Name("menu-media-policy"), &s3.BucketPolicyArgs{
		Bucket: mediaBucket.ID(),
		Policy: mediaBucket.Arn.ApplyT(func(arn string) string {
			body, _ := json.Marshal(map[string]any{
				"Version": "2012-10-17",
				"Statement": []map[string]any{
					{
						"Effect":    "Allow",
						"Principal": "*",
						"Action":    []string{"s3:GetObject"},
						"Resource":  arn + "/*",
					},
				},
			})
			return string(body)
		}).(pulumi.StringOutput),
	}, pulumi.DependsOn([]pulumi.Resource{mediaAccess}))
	if err != nil {
		return nil, err
	}

	photoBucket, err := s3.NewBucketV2(ctx, settings.Name("handoff-photos"), &s3.BucketV2Args{
		Bucket: pulumi.StringPtr(settings.Name("handoff-photos")),
		Tags:   settings.Tags("fulfillment"),
	})
	if err != nil {
		return nil, err
	}

	_, err = s3.NewBucketVersioningV2(ctx, settings.Name("handoff-photo-versioning"), &s3.BucketVersioningV2Args{
		Bucket: photoBucket.ID(),
		VersioningConfiguration: &s3.BucketVersioningV2VersioningConfigurationArgs{
			Status: pulumi.String("Enabled"),
		},
	})
	if err != nil {
		return nil, err
	}

	_, err = s3.NewBucketServerSideEncryptionConfigurationV2(ctx, settings.Name("handoff-photo-encryption"), &s3.BucketServerSideEncryptionConfigurationV2Args{
		Bucket: photoBucket.ID(),
		Rules: s3.BucketServerSideEncryptionConfigurationV2RuleArray{
			&s3.BucketServerSideEncryptionConfigurationV2RuleArgs{
				ApplyServerSideEncryptionByDefault: &s3.BucketServerSideEncryptionConfigurationV2RuleApplyServerSideEncryptionByDefaultArgs{
					SseAlgorithm: pulumi.String("AES256"),
				},
			},
		},
	})
	if err != nil {
		return nil, err
	}

	return &Assets{MediaBucket: mediaBucket, PhotoBucket: photoBucket}, nil
}
