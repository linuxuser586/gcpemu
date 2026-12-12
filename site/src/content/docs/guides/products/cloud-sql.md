---
title: Cloud SQL emulator
description: groundfog emulates Cloud SQL for PostgreSQL over real PostgreSQL 14–18 containers, with the connectors, IAM database authentication, backups and point-in-time recovery.
---

groundfog's `sql` Service emulates Cloud SQL for PostgreSQL: the `sqladmin` v1beta4 and v1 APIs
over real PostgreSQL 14–18 containers. It is a Runtime Service, so it needs a
[container runtime](/guides/running/container-runtime/).

## What works

- `sqladmin` v1beta4/v1 over real PostgreSQL 14–18 containers
- The connector port (3307), for the Cloud SQL Auth Proxy v2 and the Cloud SQL connectors; IAM
  database authentication
- Authorized networks and private IP
- Backups, including the backups API, final backups on delete, and backups retained after it
- Point-in-time clone from archived WAL, kept to `transactionLogRetentionDays` on the database clock
  (`groundfog time advance` does not age the WAL archive or move the Recovery window)
- Import and export, and `executeSql` (the Data API)

| Fidelity | Behaviour |
| --- | --- |
| Real | PostgreSQL |
| Faithful | Admin API, connectors, IAM auth, flags |
| Recorded | Tier/CPU/RAM, HA failover, maintenance, Query Insights |

[Fidelity](/concepts/fidelity/) explains the levels. Cloud SQL for MySQL and SQL Server, and
AlloyDB, are out of scope.

## Connecting

Host clients reach each instance with a public IP on loopback: its port is `GROUNDFOG_SQL_<INSTANCE>`
in `groundfog env` (from 54320 up). On a VM runtime and on macOS see
[Container runtime](/guides/running/container-runtime/#loopback-addresses-on-a-vm-runtime). From
another machine, use `--sql-bind` ([Serve the LAN](/guides/networking/lan/#cloud-sql---sql-bind)).
The Auth Proxy with a static token needs a universe setting
([gcloud and the client libraries](/guides/networking/gcloud-and-client-libraries/#the-cloud-sql-auth-proxy)).

Next: [use Cloud SQL in tests](/guides/jobs/cloud-sql/).
