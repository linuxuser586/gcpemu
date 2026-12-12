---
title: Run Cloud SQL for PostgreSQL locally
description: Create a Cloud SQL instance backed by a real PostgreSQL container with gcloud or OpenTofu, and connect with psql, the Auth Proxy or a connector.
sidebar:
  order: 4
---

Cloud SQL instances run real PostgreSQL (14 to 18) in containers, so the host needs a
[container runtime](/guides/running/container-runtime/).

```sh
groundfog start --detach --services sql
eval "$(groundfog env)"
echo owner > /tmp/tok; export CLOUDSDK_AUTH_ACCESS_TOKEN_FILE=/tmp/tok
export CLOUDSDK_CORE_PROJECT=my-project

gcloud sql instances create pg --database-version=POSTGRES_18 --tier=db-perf-optimized-N-2 \
  --edition=enterprise-plus --region=us-central1 --root-password=rootpw
gcloud sql databases create appdb --instance=pg
gcloud sql users create alice --instance=pg --password=alicepw
```

## Connect

- **On the host:** `groundfog env` prints each instance's host port as
  `GROUNDFOG_SQL_<INSTANCE>`, so `psql "host=… port=… user=postgres"` with the root password
  connects.
- **The Cloud SQL Auth Proxy v2:** point it at the emulated SQL Admin API, with
  `--sqladmin-api-endpoint "http://$GROUNDFOG_GATEWAY/"`, and give it the connection name
  `my-project:us-central1:pg`. Automatic IAM authentication works too.
- **From GKE pods and Cloud Build steps:** by the instance's private IP, as on GCP.

An OpenTofu `google_sql_database_instance` works the same way
([Apply OpenTofu modules](/guides/jobs/opentofu/)).
To reach an instance from another machine, see [Serve the LAN](/guides/networking/lan/).

## Next

The [Cloud SQL emulator](/guides/products/cloud-sql/) page covers IAM database authentication,
authorized networks, private IP, backups, point-in-time recovery, import and export, and the
Data API.
