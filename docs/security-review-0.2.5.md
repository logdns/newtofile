# v0.2.5 Scoped Security Review

Date: 2026-11-29. This is a source-only review of the LibreOffice detection,
OpenDocument formats, and their path through Finder, the UI, and the file
helper. It is not a full application, dependency, or release-service audit.

No vulnerability was confirmed in the reviewed changes.

- `OfficeAvailability.swift` uses the fixed `org.libreoffice.script` identifier
  and standard bundle name. A matching identifier only enables formats;
  detection does not execute LibreOffice or treat its metadata as proof of
  publisher identity.
- New Finder URL types are exact allowlist entries. As before, incoming URLs
  prefill the visible form and do not write files. The helper rechecks format
  availability and uses the existing name, directory and collision controls.
  Neither the app's sandbox configuration nor the file-opening policy changed.
- The OpenDocument generator writes only fixed ZIP entries, static XML, and
  the format MIME type. It includes no macros, external references, user
  input, or imported content. The helper copies the bundled template bytes;
  it does not extract the ZIP into a user directory.

Separate engineering tests cover detection, helper behavior and LibreOffice
document compatibility; they are not runtime security or sandbox evidence.
Clean-machine Finder activation, third-party document-parser security and
Intel runtime behavior are outside this review.
