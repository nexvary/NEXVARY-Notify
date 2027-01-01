# Transaction and failure boundaries

A tenant partition is the unique organization, product and environment tuple. Device credentials belong to one member in that partition. Sender credentials inherit the application's allowed event types and may target registered members of that application. Admin credentials have overview access only. Operators provision accounts out of band.

One Go module runs in three modes. The API validates opaque identifiers and commits events and channel jobs atomically. Workers claim due rows using SKIP LOCKED with a 20 s lease, then lock the job and evaluate current membership, subscription, expiry, mute and active-device policy. A worker runs eight loops. Provider calls hold a job lock and have short timeouts. The in-app acceptance timestamp and job update commit together. A crash between external acceptance and commit can redeliver. Failed jobs remain queryable. Use notifyctl replay UUID CHANNEL only after reviewing failure and expiry.

Delivery order is due time. Priority is passed to ntfy only. Muted jobs defer 30 seconds. Device acknowledgment and user read timestamps are independent, aggregated per user event. The inbox is fetched on demand. SSE reports counts every two seconds for 30 seconds. Clients should reconnect with authorization. No Redis dependency.
