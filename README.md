# Robobites Infrastructure

Pulumi programs for the Robobites cloud foundation. The stack provisions network boundaries, public asset hosting, dispatch data services, and operator access roles used by the robot-powered delivery platform at robobites.io.

## What this stack creates

- A regional VPC with public and private subnets for delivery operations.
- Route tables for edge services and internal workloads.
- S3 storage for menu media and robot handoff photos.
- Postgres infrastructure for dispatch reporting.
- IAM roles and operational storage used by fleet tooling.

## Setup

Install Go and Pulumi, then configure AWS credentials in your shell. From this directory:

```powershell
go mod tidy
pulumi stack init dev
pulumi config set aws:region us-west-2
pulumi up
```

Optional settings:

```powershell
pulumi config set robobites:environment dev
pulumi config set robobites:domain robobites.io
pulumi config set robobites:vpcCidr 10.42.0.0/16
```

## Daily workflow

Use `pulumi preview` before applying changes and `pulumi stack output` to retrieve deployed resource names for service configuration.
