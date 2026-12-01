#!/usr/bin/env bash
# Removes everything the workshop created: the Cloud Run service and the
# Artifact Registry repository with every image in it.
#
#   ./cleanup.sh
set -uo pipefail

REGION="${REGION:-europe-west1}"
PROJECT="${GOOGLE_CLOUD_PROJECT:-$(gcloud config get-value project 2>/dev/null)}"

echo "Deleting the Cloud Run service 'hello' in ${REGION}..."
gcloud run services delete hello \
  --project "${PROJECT}" --region "${REGION}" --quiet

echo "Deleting the Artifact Registry repository 'workshop'..."
gcloud artifacts repositories delete workshop \
  --project "${PROJECT}" --location "${REGION}" --quiet

echo "Removing local containers and images..."
docker rm -f hello >/dev/null 2>&1
docker image rm -f hello hello:slim >/dev/null 2>&1

echo "Done."
