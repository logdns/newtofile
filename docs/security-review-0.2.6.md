# NewToFile 0.2.6 security review

Review date 2026-12-19. Install v0.2.6 or later to update any v0.2.1–v0.2.5
installation on Apple Silicon or Intel. Existing release tags identify the
original signed bytes.

## Scope and results

The review covers known advisories for the Go toolchain and dependency graph,
macOS security updates, CI actions, and defensive review of Finder URL
handling, helper requests, preferences and distribution checks. It excludes
penetration testing and the internals of third-party office applications.

All five historical tags share the same Go manifests and Swift package
definition. SHA-256 checks against the GitHub asset digests identified the
ten corresponding ZIPs. Their Go executables use Go 1.27.1. Each binary
matched 20 Go standard-library advisories in govulncheck binary mode.
The source scan of v0.2.5 reported seven symbol-level matches.

| Area | Advisory IDs |
| --- | --- |
| JSON handling | [GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038) |
| HTTP and proxy handling | GO-2026-7052, GO-2026-6859, GO-2026-6617, GO-2026-6613, GO-2026-6611, GO-2026-6603 |

The app uses JSON for preferences and the Swift helper. It has no public HTTP
server or proxy feature. Binary matches include linked functions whose
runtime preconditions can be absent. These counts measure advisory matches.

- Go 1.27.5 includes the relevant standard-library patches. govulncheck
  v1.11.0 returned zero findings on the updated source. The Go database
  reported a 2026-12-16 modification date.
- Updated MyGo to v0.11.1, PureGo to v0.11.3, x/image to v0.49.0, x/net to
  v0.65.0 and x/text to v0.45.0. Go Text Typesetting uses v0.3.5.
- OSV also flagged two modules in the new MyGo module graph outside the
  macOS executable. Version-specific replacements select circl v1.6.5
  (GO-2026-4550) and compress v1.21.0 (GO-2026-5841 and GO-2026-6865).
  The follow-up OSV batch query returned zero matches across the 26 resolved
  external modules. Swift Package Manager has no external dependencies.
- Pinned checkout v7.0.1, setup-go v7.1.0 and setup-python v7.1.0 to commit
  hashes. CI verifies modules and checks the source against the Go database.
- Finder requests require an unambiguous kind and destination. The extension
  encodes literal plus signs and semicolons for the Go URL parser. Requests
  prefill the form and require user confirmation. Preference reads and helper
  input each have a 64 KiB limit.

## macOS coverage

Apple's December security releases include Golden Gate 27.3, Tahoe 26.7.4
and Sequoia 15.8.4. Relevant system components include AppKit
(CVE-2026-145386), Foundation (CVE-2026-132308), CoreServices
(CVE-2026-132484) and LaunchServices (CVE-2026-132370) on Golden Gate.
The build Mac reported 27.3 (26C62) with no available Software Update items.
Install Apple's applicable updates on each Mac through System Settings.
The app deployment target remains macOS 13. Apple supplies system patches
independently of the app download.

Sources include [Go release history](https://go.dev/doc/devel/release#go1.27.5),
the [Go vulnerability database](https://vuln.go.dev/), [OSV](https://osv.dev/),
[Apple security releases](https://support.apple.com/en-us/100100), and
[macOS 27.3 security content](https://support.apple.com/en-us/150143).
