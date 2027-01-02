import com.nexvary.notify.Notify
import kotlinx.coroutines.runBlocking
fun main() = runBlocking {
    val client = Notify("https://127.0.0.1:8082", System.getenv("DEVICE_TOKEN"))
    check(client.session().success)
    check(client.subscribeAsync("mail.received").success)
    check(client.subscriptions().body.contains("mail.received"))
    check(client.inbox().success && client.unread().success && client.preferences().success)
    check(client.unsubscribe("mail.received").success)
    check(client.logoutAll().success)
    check(client.session().status == 401)
    println("PASS Kotlin JVM TLS session, preferences, inbox, subscriptions and logout")
}
