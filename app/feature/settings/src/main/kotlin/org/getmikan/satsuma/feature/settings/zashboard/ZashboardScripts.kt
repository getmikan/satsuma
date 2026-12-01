package org.getmikan.satsuma.feature.settings.zashboard

import kotlinx.serialization.json.JsonPrimitive

/**
 * Scripts run in the zashboard page. zashboard keeps its backends in localStorage
 * ("setup/api-list", a JSON array, and "setup/active-uuid"); the app writes the Citrus backend
 * there instead of passing the secret in the URL, and blanks its password again on leaving; the
 * screen also clears the WebView storage. Values are JSON string literals, so no input can break
 * out of the script.
 */
object ZashboardScripts {
    const val READY = "ready"
    const val RELOADING = "reloading"
    const val UNREADABLE = "unreadable"

    fun connect(target: ZashboardTarget): String = CONNECT
        .replace(HOST, literal(target.host))
        .replace(PORT, literal(target.port.toString()))
        .replace(SECRET, literal(target.secret))

    fun forget(target: ZashboardTarget): String = FORGET
        .replace(HOST, literal(target.host))
        .replace(PORT, literal(target.port.toString()))

    private fun literal(value: String): String = JsonPrimitive(value).toString()

    private const val HOST = "__HOST__"
    private const val PORT = "__PORT__"
    private const val SECRET = "__SECRET__"

    private val CONNECT = """
        (function (host, port, secret) {
          var KEY = 'setup/api-list', ACTIVE = 'setup/active-uuid';
          var raw = localStorage.getItem(KEY), list;
          try { list = raw ? JSON.parse(raw) : []; } catch (e) { return '$UNREADABLE'; }
          var entry = list.find(function (b) { return b.host === host && String(b.port) === port; });
          if (entry && entry.password === secret && localStorage.getItem(ACTIVE) === entry.uuid) return '$READY';
          if (!entry) {
            entry = { type: 'clash', protocol: 'http', host: host, port: port, secondaryPath: '', password: '',
              uuid: crypto.randomUUID(), label: 'Satsuma', disableUpgradeCore: true };
            list.push(entry);
          }
          entry.password = secret;
          localStorage.setItem(KEY, JSON.stringify(list));
          localStorage.setItem(ACTIVE, entry.uuid);
          location.reload();
          return '$RELOADING';
        })($HOST, $PORT, $SECRET)
    """.trimIndent()

    private val FORGET = """
        (function (host, port) {
          var KEY = 'setup/api-list', raw = localStorage.getItem(KEY), list;
          if (!raw) return '$READY';
          try { list = JSON.parse(raw); } catch (e) { return '$UNREADABLE'; }
          list.forEach(function (b) { if (b.host === host && String(b.port) === port) b.password = ''; });
          localStorage.setItem(KEY, JSON.stringify(list));
          return '$READY';
        })($HOST, $PORT)
    """.trimIndent()
}
