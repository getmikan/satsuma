package org.getmikan.satsuma.core.model

/** Fixed facts of the module layout and the IPC transport shared with satsumad. */
object SatsumaContract {
    const val API_VERSION = 1
    const val APP_PACKAGE = "org.getmikan.satsuma"
    const val MODULE_ID = "satsuma"

    const val ROOT_DIR = "/data/adb/satsuma"
    const val SATSUMAD = "$ROOT_DIR/bin/satsumad"

    /** Run through su; prints one JSON AuthGrant line. */
    const val AUTH_ISSUE_COMMAND = "$SATSUMAD auth-issue $APP_PACKAGE"

    /** Exit codes of satsumad auth-issue. */
    const val AUTH_EXIT_OK = 0
    const val AUTH_EXIT_ERROR = 1
    const val AUTH_EXIT_USAGE = 2
    const val AUTH_EXIT_DAEMON_DOWN = 3
    const val AUTH_EXIT_NOT_INSTALLED = 4

    const val LOOPBACK_HOST = "127.0.0.1"

    /** Below 1024 like every Satsuma listener: no app can bind it and pose as the daemon. */
    const val DEFAULT_APP_PORT = 956
    const val RPC_PATH = "/rpc"
    const val EVENTS_PATH = "/events"

    const val CITRUS_CONTROLLER_ADDR = "127.0.0.1:957"

    /**
     * The first port an app may bind. A grant or controller port at or above it is refused:
     * only root can listen below it, so a port there cannot belong to an impostor app.
     */
    const val PRIVILEGED_PORT_LIMIT = 1024

    /** Android uid layout: uid = userId * PER_USER_RANGE + appId. */
    const val PER_USER_RANGE = 100_000
    const val APP_UID_START = 10_000

    fun uid(userId: Int, appId: Int): Long = userId.toLong() * PER_USER_RANGE + appId
}
