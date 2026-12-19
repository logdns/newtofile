# Changelog

## 0.2.6 - 2026-12-19

- Security update for v0.2.1 through v0.2.5 on Apple Silicon and Intel.
  Rebuild with Go 1.27.5 and refresh MyGo, PureGo and Go modules.
- Validate Finder link fields, preserve literal plus signs and semicolons in
  folder names, and bound preferences and helper input to 64 KiB each.
- Refresh pinned CI tools and check module integrity and known Go advisories.

## 0.2.5 - 2026-11-29

- Detect LibreOffice and enable DOCX, XLSX and PPTX compatibility formats.
- Add native ODT, ODS and ODP templates for Writer, Calc and Impress in the
  main window and Finder's New File menu.

## 0.2.4 - 2026-11-18

- Detect Microsoft Word, Excel, and PowerPoint in standard Applications folders
  even when macOS has not registered them yet.
- Keep Microsoft Office formats tied to the corresponding app and preserve WPS
  support for all three formats.

## 0.2.3 - 2026-10-17

- Add a native About section with clickable GitHub project and official website links.
- Add regression coverage for both external links and document the project URLs.

## 0.2.2 - 2026-10-14

- Support a dedicated signing keychain and explicit timestamp policy.
- Publish certificate-self-signed App, helper, Finder extension and DMG previews;
  include the public certificate and fingerprint, never the private key.
- Build release bundles into fresh per-release directories to avoid stale files.
- Allow packaged-helper tests to select an extracted release app.
- Add a release verifier for certificate identity, nested signatures, version,
  executable architecture and DMG integrity.
- Preserve the existing v0.2.1 assets and distinguish certificate self-signing from
  ad-hoc signatures and Apple notarization.

## 0.2.1 - 2026-10-14

- Fix mixed appearances and unreadable sidebar text when the app's light/dark
  preference differs from macOS. Native vibrancy remains for system appearance;
  explicit appearance uses an opaque, theme-matched sidebar.
- Add opposite-system appearance regression tests and native renderer previews.
- Unify displayed and bundle versions.
- Isolate arm64 and x86_64 build output and add ZIP/DMG packaging with SHA-256.
- Add MIT license, contributor/security policies, English documentation, release
  instructions, and a bounded security review record.

## 0.2.0 - Unreleased Local Build

- Introduce the MyGo 0.4.8 native Go interface and Swift Finder extension/helper.
- Add text formats, Office/WPS detection, real OOXML templates, collision-safe
  creation, appearance preferences, and local automated tests.
