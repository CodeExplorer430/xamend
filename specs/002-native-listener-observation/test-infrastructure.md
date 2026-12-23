# Test infrastructure — spec 002

> Sections 2 to 6 are input for spec 003, `xampp-integration-lab`, which the owner reserved on 2026-12-24. Nothing here is approved for execution.

Status: design only. No workflow file, virtual machine, download or installation exists because of this document. External facts were read on **2026-12-24** and will age; re-read them before use.

## 1. Environments compared
All are free of charge. None needs a payment method, a paid runner or a hosted server.

| Environment | Levels | Strength | Limits |
|---|---|---|---|
| GitHub-hosted Linux, `ubuntu-24.04` | L1 L2 L3 | Disposable; `sudo`, so a root-owned listener is easy; matches the first Linux field target | 4 CPU, 16 GB RAM, 14 GB disk. `ubuntu-latest` now means 26.04, so pin the label |
| GitHub-hosted Windows, `windows-2025` | L1 L2 L3 | Only free real Windows x64 without a lab | **Windows Server 2025, not Windows 11.** Runs as administrator with UAC off, so limited visibility needs a second, standard user |
| GitHub-hosted `windows-11-arm` | L2, later | A real Windows 11 build | ARM64; not equal to the x64 desktop. XAMPP ships x64 only, so L3 there would test emulation |
| GitHub-hosted macOS, `macos-26` (arm64), `macos-26-intel` | L1 now; L2/L3 after the macOS ADR | Both architectures are free | Apple silicon results say nothing about Intel. Runners can be scarce: one job already waited 15 minutes and was cancelled |
| Local Ubuntu 24.04 with QEMU/KVM and libvirt | L2 L3 | Snapshots, isolated network, repeatable, open source | Owner's hardware and time |
| Local Windows 11 virtual machine | L4 | The only planned proof for the desktop | At least 64 GB disk, 4 GB RAM, 2 virtual CPUs, UEFI Secure Boot and TPM 2.0 (`swtpm` provides one), and a supported host CPU. Evaluation lasts 90 days; see below |
| Linux container, optional | L2 | Fast: separate process and network view, root and normal user in one place | Shares the host kernel; not a XAMPP field target |

Standard GitHub-hosted runners are free for public repositories; larger runners are billed even there and must not be used. No environment is assumed to offer a usable desktop: all tests are command-line only, and the XAMPP Control Panel is out of scope.

**Windows 11 evaluation.** Microsoft's Evaluation Center offers Windows 11 Enterprise for 90 days: registration, no product key, sign-in with a Microsoft account, and hourly shutdown once expired. What the terms say about snapshots and cloning was not found. The owner reads the terms shown during setup and decides; an agent does not accept them. Image and evaluation files never enter the repository.

**Recommended mix.** L1 everywhere through the existing `validate.yml`. L2 on hosted Linux and Windows, plus a container for the hidden-owner case. L3 by hand-started workflow on Windows, then Linux. L4 when a lab machine is available. This gives useful evidence without waiting for the lab.

## 2. Distribution catalog
One reviewed file, `testdata/xampp-catalog.json`, created with the L3 task. Fields:

| Field | Rule |
|---|---|
| `id` | Stable, for example `win-x64-8.4.29-zip` |
| `platform`, `arch`, `format` | `windows`/`linux`/`macos`; `x64`/`arm64`; `zip`/`installer-run`/`installer-exe`/`installer-dmg` |
| `bundleVersion`, `revision` | From the file name |
| `url` | `https://downloads.sourceforge.net/project/xampp/…`, the location the official page links to |
| `size`, `sha256` | Expected values; a null digest makes the entry unusable |
| `digestSource` | `official-page`, or `owner-recorded` with date and reviewer |
| `components` | As stated on the official page, marked `stated`; `observed` only after an L3 run |
| `initialization` | Steps needed before first start |
| `status` | `proposed`, `approved`, `blocked`, `withdrawn` |
| `licenceNote` | See §3 |

### Official distributions seen
Official page: <https://www.apachefriends.org/download.html>. All five current bundles state Apache 2.4.72, so the PHP version barely matters for this feature. SHA-256 values below are copied from that page and were **not** checked against any file. Every entry is `proposed`.

| Bundle | Platform | File | SHA-256 stated on the page |
|---|---|---|---|
| 8.2.37 | Windows x64 | `xampp-windows-x64-8.2.37-0-VC16-installer.exe` | `18e034c6a7127252d8a52c39fb361e01c52a61d8f25c5532e590d6f7ebeb1464` |
| 8.3.38 | Windows x64 | `xampp-windows-x64-8.3.38-0-VC16-installer.exe` | `981ff8d6685ad8a2d0c3e6ca3f592fee5641a40fdf48456abc27e5d19116df5e` |
| 8.4.29 | Windows x64 | `xampp-windows-x64-8.4.29-0-VS17-installer.exe` | `19ed34792c2c1bddf60089c238e81503df644f646cbc184d91f21f9459360332` |
| 8.5.14 | Windows x64 | `xampp-windows-x64-8.5.14-0-VS17-installer.exe` | `b247aa7c33562fd53b68654524cfda814fa6ec8f3bca1b96f8e830117058d1e4` |
| 8.6.1 | Windows x64 | `xampp-windows-x64-8.6.1-0-VS18-installer.exe` | `0e42a4194b0f797e2851fef3c40cf6a7495635a03b86f25cc6d1175183c5d9c5` |
| 8.2.37 | Linux x64 | `xampp-linux-x64-8.2.37-0-installer.run` | `2eaaabbed8105b8eb0b5245f4cf221563cdf2780d3a87d79d82ea794088b9d21` |
| 8.3.38 | Linux x64 | `xampp-linux-x64-8.3.38-0-installer.run` | `17a521cc7900c4ceac335927592ec82f1591e3ed105180316348d09722bed806` |
| 8.4.29 | Linux x64 | `xampp-linux-x64-8.4.29-0-installer.run` | `9ea46d6cdcfa067f04baa06812d5bc04c3297403daf0715faaca53f536f68880` |
| 8.5.14 | Linux x64 | `xampp-linux-x64-8.5.14-0-installer.run` | `3759f2c28c0ab2093ff0badfd42ddd55eb8a22bfc7afd4969851c818f4933054` |
| 8.6.1 | Linux x64 | `xampp-linux-x64-8.6.1-0-installer.run` | `b8ee4eab0d9a49d753b7f3498588ef0f6cacd41c3ce23dc9ccf9730cdded4e88` |
| 8.2.37 | macOS arm64 | `xampp-osx-arm64-8.2.37-0-installer.dmg` | `fba91cb6dfe00d08592d22d7b485f40f1c413178f19e9360006988b05c446994` |
| 8.3.38 | macOS arm64 | `xampp-osx-arm64-8.3.38-0-installer.dmg` | `88f0f724e6e1a2f92b2f3903ec4ea6efecf8bd93b0b413c02d229d363afbc207` |
| 8.4.29 | macOS arm64 | `xampp-osx-arm64-8.4.29-0-installer.dmg` | `f907b90326e2bffc2483432b4c0e68ee248abee6b438fee2dfb54bf889fbe88c` |
| 8.5.14 | macOS arm64 | `xampp-osx-arm64-8.5.14-0-installer.dmg` | `a15ba37e0a5935ddfb1b958c05a9bb6c5d94e1aeefad9c32a97ee31eb30592e9` |
| 8.6.1 | macOS arm64 | `xampp-osx-arm64-8.6.1-0-installer.dmg` | `3f792e16b43b998f2bc5da0a810d46d7f5a4adfa6f4fe91b46089552d0342bd3` |

**Windows portable ZIP, the first candidate:** `xampp-portable-windows-x64-8.4.29-0-VS17.zip`, 260 016 023 bytes, in the project's SourceForge folder. The official page does not list it, and only an MD5 was found (`e791d672565d653cd8b0d4a384568bff`, from the SourceForge feed). SHA-256: **PENDING**. MD5 is not good enough to trust a file. Ways forward:
1. The owner approves one supervised download, checks size and MD5, and records the SHA-256 as `owner-recorded`. A digest calculated here only fixes the identity of that file: it detects later changes. It does not show that the vendor produced the file, so the entry must say `owner-recorded`, never `verified by vendor`.
2. Use the `.exe` installer, whose SHA-256 is on the official page, at the cost of running a vendor installer as administrator.
3. Ask Apache Friends to publish SHA-256 for the portable files.

Recommended: 1, with 3 in parallel.

**Not current:** the last macOS file seen without an `arm64` label is 8.2.4, so today's bundles do not cover Intel Macs. The vendor FAQ still describes a macOS VM edition; it stays a separate legacy row.

## 3. Acquisition policy
- Only catalog entries with status `approved` and a digest. No URL, version or command typed in by a person at run time.
- HTTPS only. Redirects only to `*.sourceforge.net`. Header-only requests on 2026-12-24 were redirected there and reported the expected file sizes; a browser-like user agent got 403. No file was downloaded.
- Download limits: 300 MB, 10 minutes, two attempts. Compare size, then SHA-256, **before** unpacking or running. A mismatch deletes the file and ends as BLOCKED.
- Unpacking: refuse absolute names, `..`, links and more than 2 GB or 100 000 entries.
- **No redistribution.** Apache Friends says the compilation is under the GPL and that each contained product has its own licence. Nothing is committed, mirrored, cached with `actions/cache`, or uploaded as an artifact. Every run downloads again, so runs are few and started by hand.
- XAMPP names are trademarks of their owner; test names must not suggest endorsement.

## 4. `integration-xampp.yml` (proposed text, not a workflow file)
`validate.yml` stays as it is. GitHub offers the manual run button only once the file is on `main`, so adding it is a reviewed decision of its own.

```yaml
name: integration-xampp
on:
  workflow_dispatch:
    inputs:
      distribution:
        type: choice
        options: [win-x64-8.4.29-zip]     # catalog ids only
permissions:
  contents: read
concurrency:
  group: integration-xampp
  cancel-in-progress: false
jobs:
  windows:
    if: github.ref == 'refs/heads/main'
    runs-on: windows-2025
    timeout-minutes: 30
    env:
      GOTOOLCHAIN: local
    steps:
      # checkout and setup-go: same pinned commits as validate.yml,
      # persist-credentials: false, cache: false
      # 1 build xamend and the harness from this commit
      # 2 harness provision  --id "$DISTRIBUTION"    exit 20 = BLOCKED
      # 3 harness verify-lab                          loopback only, ports free
      # 4 harness run --level L3                      exit 1 = FAIL
      # 5 harness summary                             if: always()
      # 6 harness clean                               if: always()
```

| Topic | Rule |
|---|---|
| Trigger | By hand, from `main` only, by someone with write access. Never `pull_request`, `pull_request_target`, `schedule` or `push` |
| Input | Reaches scripts as an environment variable, never pasted into a command; the harness looks it up in the catalog again |
| Secrets | None; token is read-only |
| Network | The download step only. Services listen on loopback; the harness rewrites `Listen` in **its own copy** before any start and checks the result with the system tool |
| Data | Synthetic only. No database is started: B1 needs Apache alone |
| Files | Everything under one folder in `RUNNER_TEMP`, plus the vendor's fixed path where an installer allows no other |
| Rights | The harness provisions; Xamend runs as a separate standard user wherever the image allows one |
| Time limits | Download 10 min, unpack or install 10 min, each scenario 60 s, job 30 min |
| Evidence | Job log and summary: distribution id, digest result, image version, per-scenario status, sanitized output. No vendor file, configuration text or log is uploaded |
| Cleanup | A `finally` path in the harness and an `if: always()` step. If the machine is killed, the hosted machine is discarded |
| Self-hosted runner | Never connected to this public repository. Lab results are produced by hand and reported as text |

Outcomes stay distinct: **BLOCKED** (download, digest, installer or environment), **FAIL** (Xamend was wrong), **SKIPPED** (not applicable), **NOT VERIFIED** (not run). A job that is only BLOCKED ends as failed with that word in its summary, so it cannot be read as a pass.

## 5. Feasibility per platform
| Platform | Native test without a desktop? | Why | Open point or blocker |
|---|---|---|---|
| Windows Server, hosted, portable ZIP | **Likely** | Vendor: unpack and start directly from a top-level folder such as `C:\`; `setup_xampp.bat` is only for other locations. Apache can start as a console program | SHA-256 pending. The Visual C++ runtime the bundle needs must be present; unverified |
| Windows, moved ZIP | Likely | `setup_xampp.bat` adjusts the paths | It is an interactive vendor script; avoid by using the top-level folder |
| Windows, `.exe` installer | Possible | The installer is built with InstallBuilder, whose guide documents `--mode unattended` | XAMPP's own support for it is unverified; needs administrator |
| Windows 11 desktop | Manual lab | Same steps in a virtual machine | Lab capacity, evaluation terms |
| Ubuntu 24.04, hosted or local | **Likely** | `.run` installer from the same tool; hosted runners have `sudo`; installs to `/opt/lampp` | Unattended mode unverified for XAMPP; needs root, so disposable machines only |
| macOS arm64, hosted | Uncertain | A disk image with the same installer family, documented only as a double-click | No unattended path documented by the vendor; no provider until its ADR |
| macOS Intel | Blocked for current bundles | Current files are arm64 only | Only old bundles exist |
| macOS VM, legacy XAMPP | Not planned | Separate rows in the matrix | Needs its own spec |

## 6. Local laboratory (owner's machine, later)
Not created now. Rules for when it is: one dedicated virtual machine per system, on an isolated libvirt network, with internet only while provisioning; a clean snapshot before each run if the licence allows it; no shared folders, no owner files, no credentials; results copied out as text. The owner's own XAMPP installation is never a test subject.

## 7. Sources
- GitHub: [hosted runners reference](https://docs.github.com/en/actions/reference/runners/github-hosted-runners), [Actions billing](https://docs.github.com/en/billing/concepts/product-billing/github-actions), [runner images](https://github.com/actions/runner-images), [secure use](https://docs.github.com/en/actions/reference/security/secure-use), [workflow events](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows)
- Apache Friends: [downloads](https://www.apachefriends.org/download.html), FAQs for [Windows](https://www.apachefriends.org/faq_windows.html), [Linux](https://www.apachefriends.org/faq_linux.html), [OS X](https://www.apachefriends.org/faq_osx.html), [licence](https://www.apachefriends.org/about.html); [SourceForge files](https://sourceforge.net/projects/xampp/files/)
- Apache HTTP Server 2.4: [Include and Define](https://httpd.apache.org/docs/2.4/mod/core.html), [Listen](https://httpd.apache.org/docs/2.4/mod/mpm_common.html), [binding](https://httpd.apache.org/docs/2.4/bind.html), [sections](https://httpd.apache.org/docs/2.4/sections.html)
- Microsoft: [Windows 11 requirements](https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements), [evaluation](https://www.microsoft.com/en-us/evalcenter/evaluate-windows-11-enterprise), [GetExtendedTcpTable](https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedtcptable), [process access rights](https://learn.microsoft.com/en-us/windows/win32/procthread/process-security-and-access-rights)
- The evaluation page refused direct automated reading; its terms above come from a search summary of that page. Confirm them in a browser.
- Linux: [proc_pid_exe(5)](https://man7.org/linux/man-pages/man5/proc_pid_exe.5.html), [proc_pid_fd(5)](https://man7.org/linux/man-pages/man5/proc_pid_fd.5.html), [proc_net_tcp](https://www.kernel.org/doc/Documentation/networking/proc_net_tcp.txt)
- Lab: [libvirt domain format, TPM device](https://libvirt.org/formatdomain.html), [QEMU documentation](https://www.qemu.org/docs/master/), [Ubuntu Server: libvirt](https://documentation.ubuntu.com/server/how-to/virtualisation/libvirt/), [InstallBuilder guide](https://releases.installbuilder.com/installbuilder/docs/installbuilder-userguide.html)
