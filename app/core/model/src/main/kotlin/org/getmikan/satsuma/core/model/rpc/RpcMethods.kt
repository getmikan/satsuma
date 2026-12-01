package org.getmikan.satsuma.core.model.rpc

/** JSON-RPC method names of proto/satsuma/v1/ipc_schema.json (x-methods). */
object RpcMethods {
    const val DAEMON_STATUS = "daemon.status"
    const val PROXY_START = "proxy.start"
    const val PROXY_STOP = "proxy.stop"
    const val PROXY_RESTART = "proxy.restart"
    const val SETTINGS_GET = "settings.get"
    const val SETTINGS_UPDATE = "settings.update"
    const val PROFILES_LIST = "profiles.list"
    const val PROFILES_GET = "profiles.get"
    const val PROFILES_PUT = "profiles.put"
    const val PROFILES_DELETE = "profiles.delete"
    const val PROFILES_ACTIVATE = "profiles.activate"
    const val PROFILES_VALIDATE = "profiles.validate"
    const val APPS_LIST = "apps.list"
    const val NETWORK_SNAPSHOT = "network.snapshot"
    const val NETWORK_REPORT = "network.report"
    const val GUARD_STATUS = "guard.status"
    const val DNS_FLUSH = "dns.flush"
    const val CONNECTIONS_CLOSE_ALL = "connections.close_all"
    const val LOGS_TAIL = "logs.tail"
    const val CITRUS_CREDENTIALS = "citrus.credentials"
    const val CORE_UPDATE = "core.update"
    const val SECRETS_SET_AGE_KEY = "secrets.set_age_key"

    /** Admin-only methods (unix socket); the app channel refuses them. */
    const val AUTH_ISSUE = "auth.issue"
    const val AUTH_REVOKE_ALL = "auth.revoke_all"

    val all: List<String> = listOf(
        DAEMON_STATUS, PROXY_START, PROXY_STOP, PROXY_RESTART,
        SETTINGS_GET, SETTINGS_UPDATE,
        PROFILES_LIST, PROFILES_GET, PROFILES_PUT, PROFILES_DELETE, PROFILES_ACTIVATE, PROFILES_VALIDATE,
        APPS_LIST, NETWORK_SNAPSHOT, NETWORK_REPORT, GUARD_STATUS,
        DNS_FLUSH, CONNECTIONS_CLOSE_ALL, LOGS_TAIL, CITRUS_CREDENTIALS,
        CORE_UPDATE, SECRETS_SET_AGE_KEY, AUTH_ISSUE, AUTH_REVOKE_ALL,
    )
}
