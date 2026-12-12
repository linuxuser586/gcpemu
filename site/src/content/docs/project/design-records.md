---
title: Requirements and design records
description: Where groundfog's requirements (the SRS), its architecture decision records and its domain glossary live.
sidebar:
  order: 2
---

The site explains how to use groundfog. Why it works the way it does is recorded in the
repository, next to the code, and changes in the same pull requests:

- **[The SRS](https://github.com/groundfog-dev/groundfog/blob/main/docs/srs.md)**, the software
  requirements specification: the fourteen Products and their APIs, the functional and
  non-functional requirements (the `FR-*` and `IF-*` IDs that code comments and tests cite), the
  Fidelity of each Service, what is out of scope, and the acceptance criteria and milestones.
- **[The ADRs](https://github.com/groundfog-dev/groundfog/tree/main/docs/adr)**, architecture
  decision records, one decision each, numbered in order (`ADR 0016` is
  `docs/adr/0016-*.md`). A page here that cites an ADR links to it.
- **[CONTEXT.md](https://github.com/groundfog-dev/groundfog/blob/main/CONTEXT.md)**, the glossary
  of the terms the code, the docs and the issues use, such as Instance, Service, Escaped request
  and Fidelity, with the words to avoid. [Concepts](/concepts/instances/) explains the ones users
  meet.

A change in behaviour that the SRS or an ADR decides starts as an issue
([Contributing](/project/contributing/)).
