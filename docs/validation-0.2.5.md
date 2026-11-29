# v0.2.5 Self-Signed Preview Validation

Date: 2026-11-29. Local validation used an Apple Silicon Mac.

- Go tests, race checks and `go vet`, and all 21 Swift tests passed.
- Regression coverage includes LibreOffice-only and mixed app detection,
  matching bundle metadata, Finder URL parsing, native format selection,
  and use of all six bundled office templates.
- Python checks verify OOXML and ODF ZIP structure, manifest and content.
  The Apple Silicon packaged-helper tests cover format creation and rejection
  when the required app is not available.
- The official LibreOffice 26.8.3 macOS image passed SHA-256 verification and
  app signature verification. The packaged helper detected the app registered
  from the temporary mount. Actual Writer, Calc and Impress loaded all six
  formats and wrote valid OpenDocument output in headless mode using a
  disposable profile. The image was unmounted after the test.
- Both architecture packages are checked for nested signatures, certificate
  identity, version, architecture and matching ZIP/DMG payloads. The release
  manifest records the source revision and artifact checksums.

Intel is cross-built and was not run on Intel hardware. LibreOffice GUI, clean
Mac Finder extension activation, and opening/saving in Microsoft Office or WPS
were not tested. The preview is certificate-self-signed and not Apple notarized.

See [scoped security review](security-review-0.2.5.md) for the review boundary.
