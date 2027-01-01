# Device client RC1

Use a short-lived device token delivered by a trusted host. Store it with Android Keystore-backed encryption. Recreate Notify after rotation. Use a lifecycle-owned coroutine for inbox, preferences and session. Only GET retries once. Handle status 0 as offline and 401 as an instruction to clear local state. The SDK has no background service, persistent queue, credential vault or notification channel implementation.

The lab AAR contains a manifest, empty R.txt (no resources) and classes.jar compiled with Kotlin 2.1.21. Supply Kotlin stdlib and kotlinx-coroutines-core 1.8.1 in the consuming project. Only the JVM session test ran.
