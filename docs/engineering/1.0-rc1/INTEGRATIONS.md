# Integration scope

|Product|Highest level in this run|Open|
|---|---|---|
|CX Cloud|ADAPTER TESTED|Host outbox transaction, billing and media lifecycle|
|Mail Center|ADAPTER TESTED|Host synchronization, resolver and mailbox permissions|
|Recorder Studio|ADAPTER TESTED|Native session, background and upload lifecycle|

Only Notify-side adapters ran. Keep the CX recipient opaque, validate the single response UUID and leave retries to the host. Reauthorize navigation after login. Do not forward message contents, media or private links.
