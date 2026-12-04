#!/usr/bin/env bash
# One-time setup for the workshop. Run it in Cloud Shell, from this folder:
#
#   ./setup.sh
#
# It enables the three APIs we need, creates a Docker repository named
# "workshop" in Artifact Registry, lets Docker push to it, and makes the
# region the default for Cloud Run commands.
set -euo pipefail

REGION="${REGION:-europe-west1}"
PROJECT="${GOOGLE_CLOUD_PROJECT:-$(gcloud config get-value project 2>/dev/null)}"

if [[ -z "${PROJECT}" || "${PROJECT}" == "(unset)" ]]; then
  echo "No project selected. Run: gcloud config set project YOUR_PROJECT_ID" >&2
  exit 1
fi

echo "Project: ${PROJECT}"
echo "Region:  ${REGION}"

# Cloud Build is plan B when docker push from Cloud Shell is refused. Enabling
# it here, not at first use, skips the PERMISSION_DENIED a just-enabled API
# gives for a minute or two.
echo "Enabling Cloud Run, Artifact Registry and Cloud Build (this can take a minute)..."
gcloud services enable run.googleapis.com artifactregistry.googleapis.com \
  cloudbuild.googleapis.com --project "${PROJECT}"

if gcloud artifacts repositories describe workshop \
  --project "${PROJECT}" --location "${REGION}" >/dev/null 2>&1; then
  echo "Repository 'workshop' already exists."
else
  echo "Creating the 'workshop' repository..."
  gcloud artifacts repositories create workshop \
    --project "${PROJECT}" --location "${REGION}" \
    --repository-format docker \
    --description "Images for the first Docker app workshop"
fi

echo "Letting Docker push to ${REGION}-docker.pkg.dev..."
gcloud auth configure-docker "${REGION}-docker.pkg.dev" --quiet

gcloud config set run/region "${REGION}" --quiet

echo
echo "Done. Now run this in your shell:"
echo
echo "  export REPO=${REGION}-docker.pkg.dev/${PROJECT}/workshop"
