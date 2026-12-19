# v0.2.6 validation

On 2026-12-19 the Apple Silicon build host ran macOS 27.3. Release builds
use Go 1.27.5, Swift 6.4.4 and the macOS 27.3 SDK from Command Line Tools
27.3. The full Xcode 27.0 installation supplied XCTest for unit tests.
The release tool directory contains Python 3.14.11, OpenSSL 4.1.1,
GitHub CLI 2.108.0 and govulncheck 1.11.0.

Local checks passed for 29 Go tests, race detection, vet, 21 Swift tests,
three template checks and four packaged-helper tests. Five MyGo previews
rendered, covering system and forced appearances. The IME test uses the
updated tester's explicit text commit event. Finder link tests cover
ambiguous fields and literal directory punctuation. Size-limit tests cover
both preference loading and the packaged helper.

The release manifest records the exact commit, per-architecture executable
checks, packaging results, public certificate and package digests. See the
[security review](security-review-0.2.6.md) for advisory coverage.

Remaining manual checks include Intel hardware, Finder extension activation
on a clean Mac, and interactive office document editing. The release uses
certificate self-signing. Apple notarization is pending.
