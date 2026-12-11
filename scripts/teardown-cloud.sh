#!/usr/bin/env bash
set -euo pipefail

REGION="${AWS_REGION:-us-east-1}"
TAG_FILTER="Name=tag:project,Values=kafka-shift"

INSTANCE_IDS="$(aws ec2 describe-instances \
  --region "${REGION}" \
  --filters "${TAG_FILTER}" "Name=instance-state-name,Values=pending,running,stopping,stopped" \
  --query "Reservations[].Instances[].InstanceId" \
  --output text)"

if [ -n "${INSTANCE_IDS}" ] && [ "${INSTANCE_IDS}" != "None" ]; then
  # shellcheck disable=SC2086
  aws ec2 terminate-instances --region "${REGION}" --instance-ids ${INSTANCE_IDS} >/dev/null
  # shellcheck disable=SC2086
  aws ec2 wait instance-terminated --region "${REGION}" --instance-ids ${INSTANCE_IDS}
fi

VOLUME_IDS="$(aws ec2 describe-volumes \
  --region "${REGION}" \
  --filters "${TAG_FILTER}" "Name=status,Values=available" \
  --query "Volumes[].VolumeId" \
  --output text)"

if [ -n "${VOLUME_IDS}" ] && [ "${VOLUME_IDS}" != "None" ]; then
  for vol in ${VOLUME_IDS}; do
    aws ec2 delete-volume --region "${REGION}" --volume-id "${vol}"
  done
fi

SG_IDS="$(aws ec2 describe-security-groups \
  --region "${REGION}" \
  --filters "${TAG_FILTER}" \
  --query "SecurityGroups[].GroupId" \
  --output text)"

if [ -n "${SG_IDS}" ] && [ "${SG_IDS}" != "None" ]; then
  for sg in ${SG_IDS}; do
    aws ec2 delete-security-group --region "${REGION}" --group-id "${sg}" || true
  done
fi

KEY_NAMES="$(aws ec2 describe-key-pairs \
  --region "${REGION}" \
  --filters "${TAG_FILTER}" \
  --query "KeyPairs[].KeyName" \
  --output text)"

if [ -n "${KEY_NAMES}" ] && [ "${KEY_NAMES}" != "None" ]; then
  for kp in ${KEY_NAMES}; do
    aws ec2 delete-key-pair --region "${REGION}" --key-name "${kp}"
  done
fi

echo "Cloud teardown complete for project=kafka-shift in ${REGION}."
