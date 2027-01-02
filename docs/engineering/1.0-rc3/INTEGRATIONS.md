# Host regression
CX Cloud 4bfbd28347d7f8c024b41cecc2788bf8942aa7fa. Host QA script used a temporary copy with its CLI location and script root adjusted. PostgreSQL isolated Laravel lifecycle suite passed 17 checks including outage recovery, duplicate suppression, tenant boundaries, logout and acknowledgement. See cx.txt.

Mail Center 24c6a7fc58704abfe0a49c7038bfe3f675fb3d03. tests/mail_host.py, PHP 8.4.29, SQLite, mocked Gmail HTTP, actual controller, SDK, API and authorization. 45 assertions passed in mail.txt. Initial tests failed when registration inherited another lab database. Both passed after directing registration and API to the same database. No permanent changes to either host.

Recorder evidence is in RECORDER-ANDROID-LAB.md. No real provider, mailbox, phone call, camera or customer record was used.
