# Security policy

## Reporting a vulnerability

Report vulnerabilities privately through GitHub's
[private vulnerability reporting](https://github.com/groundfog-dev/groundfog/security/advisories/new)
(the **Report a vulnerability** button on the repository's Security tab). It is the only channel:
please don't open a public issue, discussion or pull request for one.

Include the groundfog version (`groundfog version`), your OS and architecture, and the steps that
show the problem.

## What to expect

- We acknowledge a report within **7 days**.
- Fixes are best-effort. groundfog has one maintainer, and we can't promise a fix by a date.
- A fix ships in a new patch release of the latest minor version.
- We disclose through a GitHub Security Advisory, with a CVE from GitHub's CNA where one applies.

## Supported versions

While groundfog is at v0.x with weekly releases, only the **latest minor release** gets security
fixes. Once a new minor version is released, upgrade to it to keep getting them.

## What counts as a vulnerability

groundfog emulates Google Cloud on your own machine. Report it privately when it can harm the
**host**, **real credentials** or a **real cloud**, for example:

- a pod, VM or Cloud Build step escaping onto the host
- groundfog listening beyond the address it is configured to listen on
- misuse of groundfog's CA or of the host's trust store
- leaking real Google credentials, or sending them to Google
- supply-chain problems in groundfog's releases: binaries, images, signatures or checksums

### What doesn't

Emulated IAM is not a security boundary. When IAM in `enforce` mode allows something real IAM
would refuse, that is a fidelity bug: open it as a public
[issue](https://github.com/groundfog-dev/groundfog/issues/new/choose).

**Don't rely on groundfog's IAM to protect anything.** It is there so your code meets the same
permission checks it will meet on Google Cloud, not to keep anyone out.
