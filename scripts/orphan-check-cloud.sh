#!/usr/bin/env bash
set -euo pipefail

REGION="${AWS_REGION:-us-east-1}"

aws resourcegroupstaggingapi get-resources \
  --region "${REGION}" \
  --tag-filters Key=project,Values=kafka-shift \
  --query "ResourceTagMappingList[].ResourceARN" \
  --output table

aws ec2 describe-instances \
  --region "${REGION}" \
  --filters "Name=tag:project,Values=kafka-shift" "Name=instance-state-name,Values=pending,running,stopping,stopped" \
  --query "Reservations[].Instances[].[InstanceId,State.Name,InstanceType]" \
  --output table

aws ec2 describe-volumes \
  --region "${REGION}" \
  --filters "Name=tag:project,Values=kafka-shift" \
  --query "Volumes[].[VolumeId,State,Size]" \
  --output table
