# Local SDK selection

Pin the source commit recorded in docs/engineering/1.0/STATE.md. Use the four environment names shown in .env.example for the endpoint, enable flag, application metadata and token. Authority comes from the token. Load only the required directory.

- PHP 8.1+ requires sdk/php/Notify.php. See examples/send.php.
- TypeScript server runtime imports sdk/typescript/server.js. See examples/send.mjs. Use user.js and dashboard/components/center.js for device access. Pass a device token acquired via a trusted host. No automatic session exchange yet.
- Python installs sdk/python/requirements.txt and imports notify. Go imports sdk/go from this module.
- Copy Kotlin Notify.kt into a private Android module and call subscribe from an IO dispatcher with a device token and HTTPS endpoint. The .NET 8 project builds with dotnet pack. Kotlin was exercised on JVM 21 against local TLS. Android device testing remains pending.

Persist a stable caller key in a host outbox. Retry the same key on ambiguous network failure. A false result must not abort a successful business transaction. Python clients may use sdk/python/outbox.py with a private SQLite file and a distinct scope per app and environment. Call enqueue with a stable key and invoke flush on reconnect. The spool is single-consumer and requires protected storage. Run notifyctl integrate --framework laravel --dry-run to preview local configuration. Use --apply to create, or --undo --apply to remove the unchanged sample.
