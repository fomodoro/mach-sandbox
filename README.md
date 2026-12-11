# Mạch disposable enforcement sandbox

Public, test-only fixture for VERIFY-016d. Derived from the reviewed Go backend at upstream revision d61d5e6a8c509595b3d7bdc9180ebaee7eb2b5a4. No production data or credentials. Native Go 1.27.4 required. Build and test with `go build -buildvcs=false ./...` and `go test -buildvcs=false ./...`. Architecture policy is a separate upstream checker obligation; the two native gates do not establish full architecture conformance.

The organization owner must independently provision the trusted verifier, dedicated check App, reviewers, separate read and merge actors, protected-input policy and protection before running live enforcement tests. Treat the tests, specs, module file, workflow, policy and gate definitions as protected inputs in that authority configuration. Repository files are not trusted authorization. Do not use the ordinary CI check as trusted evidence. No protection or trusted checks are claimed yet. No automatic merge.

Upstream: https://github.com/phucledien/mach-stack
Deployment protocol: https://github.com/phucledien/mach-stack/blob/feat/p4d2b-check-revocation/docs/github-disposable-proof.md
