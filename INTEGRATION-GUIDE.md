# Proposed host changes

These are lab interfaces and change plans. No upstream files changed.

| Product | Authorized host hook | Required change |
|---|---|---|
| CX Cloud | Billing transition, fax dispatch result, new voicemail | Persist a transition UUID in the host transaction. Dispatch examples/Laravel.php or Cx::signal on a separate queue after commit. Keep SIP, ringing, billing and email independent. |
| Mail Center | Inbox synchronization after a committed new local record, delivery outbox final failure | Supply opaque account and resource identifiers to MailSignal. Use a stable per-occurrence ID for repeatable failures. Recheck tenant and mailbox access on opening. |
| Recorder Studio | Authenticated session service and upload completion | Call recording on the server with verified consent. Keep Android foreground indicators and mandatory local alerts intact. Suppress per-segment events. |

Run tests/adapters.php in a disposable app with the test types explicitly allowed. tests/recorder.mjs exercises consent filtering and duplicate keys against a separate app. Both require an alice device and server environment variables. Mail batching, protected deep links, reconnect and native host integration remain open. B83, V35 and F39 remain open.

MailDigest accepts a host-supplied opaque time bucket. Three identical bucket submissions and a new bucket produced two events in the lab. Pass only committed local identifiers. The host must persist membership of the digest and implement the authenticated resolver. The helper does not log into a mailbox or grant access. The React sample is examples/React.tsx and expects the owning application to obtain a device credential.
