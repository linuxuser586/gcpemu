---
title: Windows
description: Run groundfog natively on Windows with Docker Desktop or Podman machine, and load groundfog env in PowerShell.
sidebar:
  order: 10
---

Download `groundfog-windows-amd64.exe` or `groundfog-windows-arm64.exe` from a
[release](https://github.com/groundfog-dev/groundfog/releases), check it against `SHA256SUMS`
(`certutil -hashfile groundfog-windows-amd64.exe SHA256`), and rename it to `groundfog.exe` somewhere
on `PATH`. No installer, zip or administrator rights are needed.

`groundfog.exe` runs every Service natively, Cloud SQL, GKE, Cloud NAT and Cloud Build included,
with Docker Desktop or Podman machine in Linux-containers mode as its container runtime
(ADR 0015). As on macOS, that runtime is a VM runtime: the emulator reaches its containers
through the VM relay, and you never install or enter a WSL2 distribution yourself. Without a
runtime, or with one serving Windows containers, the default Service list skips the Runtime
Services and logs why. Host mode is Linux-only and fails at start.

Windows has no privileged ports, so a forwarding rule binds its own port directly. A port in one
of Windows' excluded port ranges, which Hyper-V, WSL and others reserve, can't be bound at all: a
forwarding rule on one fails, pointing at `netsh int ipv4 show excludedportrange protocol=tcp`,
and `groundfog doctor` lists the ports that fall in a range.

Running the Linux binary inside a WSL2 distribution also works: to the emulator, that is Linux.

State lives under `%LOCALAPPDATA%\groundfog\<instance>` unless `XDG_STATE_HOME` or `--data-dir`
says otherwise. Windows doesn't enforce file modes such as 0600, so the per-user ACL on that
directory protects the CA key and the admin token.

`groundfog env` prints bash by default, so from Git Bash run `eval "$(groundfog env)"`. From
PowerShell, ask for PowerShell syntax (`pwsh` works too):

```powershell
groundfog env --shell powershell | Out-String | Invoke-Expression
```

Windows PowerShell 5.1 reads a program's output in the console's OEM code page, so if a path
such as your profile folder has non-ASCII characters, run
`[Console]::OutputEncoding = [Text.Encoding]::UTF8` first. PowerShell 7 already reads UTF-8.

The [container image](/guides/running/container-image/) runs on Windows hosts too, in
Linux-containers mode.
