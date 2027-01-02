# Third-party software

Go runtime and github.com/lib/pq notices are in legal/. PostgreSQL and build images are referenced by digest in compose.yaml and Dockerfile. Their upstream notices apply. Python requests, Playwright, bcrypt and SMTP test tools are separately installed dependencies.

ntfy v2.41.0 by Philipp C. Heckel and contributors is used as a separate process under the Apache 2.0 option of its Apache 2.0 / GPLv2 licensing. No ntfy binary or source is redistributed. The linux_amd64 archive SHA-256 verified against the GitHub release asset was 6ae74a3d33d939d02c771c13804b4dbced9120803c48663f0c2c3b0f837a53c6. See https://github.com/binwiederhier/ntfy/tree/v2.41.0 for license and bundled asset notices. legal/ntfy-modules.txt records linked Go modules. Review of each transitive license is incomplete.

The optional private Design build uses an authorized local checkout at the revision in design-build.sh. It selects theme variables and UI CSS via a Go build overlay. Private files and fonts are excluded from distribution. Public builds use an independent fallback.

The local Web Push adapter uses SherClockHolmes/webpush-go v1.4.0, golang-jwt/jwt/v5 v5.3.1 and golang.org/x/crypto v0.45.0. Their licenses are included in legal/. No private keys or browser subscriptions are distributed.
