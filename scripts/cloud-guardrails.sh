#!/usr/bin/env bash
set -euo pipefail

ACCOUNT_ID="${AWS_ACCOUNT_ID:-529088258981}"
REGION="${AWS_REGION:-us-east-1}"
BUDGET_NAME="kafka-shift-monthly-cap"
BUDGET_LIMIT="${BUDGET_LIMIT_USD:-15}"
ALERT_EMAIL="${ALERT_EMAIL:-}"

if [ -z "${ALERT_EMAIL}" ]; then
  echo "Set ALERT_EMAIL in .env before creating the AWS Budget."
  exit 1
fi

ACTUAL_ACCOUNT="$(aws sts get-caller-identity --query Account --output text)"
if [ "${ACTUAL_ACCOUNT}" != "${ACCOUNT_ID}" ]; then
  echo "Account mismatch: expected ${ACCOUNT_ID}, got ${ACTUAL_ACCOUNT}"
  exit 1
fi

cat > /tmp/kafka-shift-budget.json <<EOF
{
  "BudgetName": "${BUDGET_NAME}",
  "BudgetLimit": {
    "Amount": "${BUDGET_LIMIT}",
    "Unit": "USD"
  },
  "TimeUnit": "MONTHLY",
  "BudgetType": "COST"
}
EOF

cat > /tmp/kafka-shift-notifications.json <<EOF
[
  {
    "Notification": {
      "NotificationType": "ACTUAL",
      "ComparisonOperator": "GREATER_THAN",
      "Threshold": 50,
      "ThresholdType": "PERCENTAGE"
    },
    "Subscribers": [
      {
        "SubscriptionType": "EMAIL",
        "Address": "${ALERT_EMAIL}"
      }
    ]
  },
  {
    "Notification": {
      "NotificationType": "ACTUAL",
      "ComparisonOperator": "GREATER_THAN",
      "Threshold": 80,
      "ThresholdType": "PERCENTAGE"
    },
    "Subscribers": [
      {
        "SubscriptionType": "EMAIL",
        "Address": "${ALERT_EMAIL}"
      }
    ]
  },
  {
    "Notification": {
      "NotificationType": "ACTUAL",
      "ComparisonOperator": "GREATER_THAN",
      "Threshold": 100,
      "ThresholdType": "PERCENTAGE"
    },
    "Subscribers": [
      {
        "SubscriptionType": "EMAIL",
        "Address": "${ALERT_EMAIL}"
      }
    ]
  }
]
EOF

aws budgets create-budget \
  --account-id "${ACCOUNT_ID}" \
  --budget file:///tmp/kafka-shift-budget.json \
  --notifications-with-subscribers file:///tmp/kafka-shift-notifications.json

rm -f /tmp/kafka-shift-budget.json /tmp/kafka-shift-notifications.json
echo "Created AWS Budget ${BUDGET_NAME} (\$${BUDGET_LIMIT} USD/month) in ${ACCOUNT_ID} (${REGION})."
