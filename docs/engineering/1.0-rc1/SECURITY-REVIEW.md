# Lab limits

Stop all old workers before migration. Old ntfy jobs with no device fail closed. Provision distinct read-only principals for nx- plus the first 40 hex characters of SHA256(appID + ":" + deviceUUID), deny default access, allow only the publisher to write. Run tests/device_acl.py. Independently remove old broker identities on logout. API logout does not delete the broker account or recall in-flight content. Short-lived issuance, automatic ACL teardown and concurrent revocation remain open.

Run notifyctl purge DAYS periodically under operator supervision. Shared fixed-minute quotas count authenticated calls per org, app, role/member, credential and endpoint family. No production abuse review. Restores revoke all credentials, including admins and senders. Review pending jobs and provision fresh credentials before starting any service. Never expose a restored database directly.
