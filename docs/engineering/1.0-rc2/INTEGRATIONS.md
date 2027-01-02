# Integration evidence

## CX Cloud · HOST LAB TESTED

Reviewed the existing adapter, subscription mapping, outbox and RC5 QA script, then ran that script unchanged on the referenced host checkout using PHP 8.4.29, Laravel, a dedicated PostgreSQL database and a live loopback Notify API and worker. See cx.txt for all 17 assertions. The billing sequence exercised threshold, rollback, recovery, a second crossing and exhaustion. The five media types begin at the host outbox. No live media, billing provider or phone transport was tested. Acceptance covers the original host lifecycle criterion. Full inbound fax/voicemail capture and financial reconciliation remain outside that proof.

## Mail Center · HOST LAB TESTED

The original inbox test passed 33 assertions. tests/mail_host.py extends its fixture in a separate temporary file. The host ORM and sync controller processed mocked provider responses in SQLite. The lab collected only created IDs, invoked the Notify PHP adapter after successful sync and retried the same event. One inbox record supplied the ID for the real message route. The owner could open it, another user received 404, and deletion made it unavailable. The extended suite passed 45 assertions (mail.txt). No permanent host listener, real mailbox or live IMAP transport was installed.

## Recorder Studio · ADAPTER TESTED

Compiled the original SegmentTimeline.kt with tests/RecorderTimeline.kt on Kotlin/JVM. ffprobe supplied keyframe flags and timestamps from a 65-second synthetic video. Three deterministic segment IDs and the low-space check passed. The server-side bridge consumed the IDs and synthetic transitions. Twenty posts yielded ten unique entries. Segment spam and missing consent were rejected. No Android service, upload worker, background notification, physical device or live recording was qualified. REC-003 stays open.
