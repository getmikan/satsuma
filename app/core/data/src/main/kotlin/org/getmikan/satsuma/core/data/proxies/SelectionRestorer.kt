package org.getmikan.satsuma.core.data.proxies

import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.filter
import kotlinx.coroutines.flow.filterIsInstance
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.merge
import kotlinx.serialization.json.jsonPrimitive
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.model.event.DaemonEvent

/** Restores the node choices of the active profile whenever the core (re)loads it. */
class SelectionRestorer(
    private val daemon: DaemonRepository,
    private val proxies: ProxiesRepository,
    private val logger: Logger,
) {
    /** Runs until cancelled; the app runs it while it is in the foreground. */
    suspend fun run() {
        val coreStarted = daemon.status
            .filterNotNull()
            .map { CoreRun(it.activeProfile?.id, it.citrus.pid, it.citrus.ready) }
            .distinctUntilChanged()
            .filter { it.ready && it.profileId != null }
        val configReloaded = daemon.events
            .filterIsInstance<DaemonEvent.Citrus>()
            .filter { it.event.type == CONFIG_RELOAD && it.event.data?.get(STATUS)?.jsonPrimitive?.content == STATUS_OK }
        merge(coreStarted.map { }, configReloaded.map { }).collectLatest {
            attempt(onFailure = { error -> logger.warn(TAG, "restoring node choices failed: ${error.javaClass.simpleName}") }) {
                proxies.restoreSelections()
            }
        }
    }

    private data class CoreRun(val profileId: String?, val pid: Int, val ready: Boolean)

    private companion object {
        const val TAG = "SelectionRestorer"
        const val CONFIG_RELOAD = "config.reload"
        const val STATUS = "status"
        const val STATUS_OK = "ok"
    }
}
