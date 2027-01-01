package com.nexvary.notify

import java.net.HttpURLConnection
import java.net.URI
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.withContext

data class Response(val status: Int, val body: String) {
    val success get() = status in 200..299
}

// One device credential per client. The host replaces the instance on rotation.
class Notify(private val base: String, private val deviceToken: String) {
    private fun identifier(id: String): String {
        require(id.matches(Regex("[A-Za-z0-9._:-]{1,128}")))
        return id
    }

    private fun request(method: String, path: String, body: String? = null): Response {
        val uri = URI(base)
        require(uri.scheme == "https" && uri.host != null && uri.userInfo == null &&
                uri.query == null && uri.fragment == null && uri.path in listOf("", "/"))
        val c = uri.resolve("/api/v1/$path").toURL().openConnection() as HttpURLConnection
        return try {
            c.instanceFollowRedirects = false
            c.connectTimeout = 2000
            c.readTimeout = 3000
            c.requestMethod = method
            c.setRequestProperty("Authorization", "Bearer $deviceToken")
            if (body != null) {
                c.doOutput = true
                c.setRequestProperty("Content-Type", "application/json")
                c.outputStream.use { it.write(body.toByteArray()) }
            }
            val status = c.responseCode
            Response(status, if (status in 200..299) c.inputStream.bufferedReader().use { it.readText() } else "")
        } finally { c.disconnect() }
    }

    // Legacy blocking method for callers already using their own IO dispatcher.
    fun subscribe(type: String): Boolean = runCatching {
        request("POST", "subscriptions", """{"type":"${identifier(type)}"}""").success
    }.getOrDefault(false)

    private suspend fun call(path: String, method: String = "GET", body: String? = null) =
        withContext(Dispatchers.IO) {
            val result = try { request(method, path, body) }
                         catch (_: IOException) { Response(0, "") }
            if (method != "GET" || (result.status != 0 && result.status < 500)) return@withContext result
            delay(400)
            try { request(method, path) } catch (_: IOException) { Response(0, "") }
        }

    suspend fun session() = call("devices")
    suspend fun inbox(offset: Int = 0): Response {
        require(offset >= 0)
        return call("notifications?offset=$offset")
    }
    suspend fun unread() = call("notifications/unread-count")
    suspend fun acknowledge(id: String) = call("notifications/${identifier(id)}/ack", "POST")
    suspend fun read(id: String) = call("notifications/${identifier(id)}/read", "POST")
    suspend fun readAll() = call("notifications/read-all", "POST")
    suspend fun preferences() = call("preferences")
    suspend fun subscriptions() = call("subscriptions")
    suspend fun subscribeAsync(type: String) = call("subscriptions", "POST", """{"type":"${identifier(type)}"}""")
    suspend fun unsubscribe(type: String) = call("subscriptions/${identifier(type)}", "DELETE")
    suspend fun logout(id: String) = call("devices/${java.util.UUID.fromString(id)}", "DELETE")
    suspend fun logoutAll() = call("devices/all", "DELETE")
}
