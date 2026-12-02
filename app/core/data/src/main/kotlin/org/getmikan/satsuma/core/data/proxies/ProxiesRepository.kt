package org.getmikan.satsuma.core.data.proxies

import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.mapNotNull
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import org.getmikan.satsuma.core.citrus.CitrusApiClient
import org.getmikan.satsuma.core.citrus.model.ChainHealth
import org.getmikan.satsuma.core.citrus.model.CitrusMode
import org.getmikan.satsuma.core.citrus.model.CitrusStreamEvent
import org.getmikan.satsuma.core.citrus.model.GroupKind
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.database.profile.ProfileDao
import org.getmikan.satsuma.core.database.profile.ProfileEntity
import org.getmikan.satsuma.core.database.profile.ProfileSource
import org.getmikan.satsuma.core.database.selection.SelectedNodeDao
import org.getmikan.satsuma.core.database.selection.SelectedNodeEntity
import org.getmikan.satsuma.core.model.ProfileRef
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi

/**
 * Groups, nodes and delays of the running core, or of the active profile while the core is
 * stopped; node choices are kept per profile in Room.
 */
class ProxiesRepository(
    private val citrus: CitrusApiClient,
    private val api: SatsumaDaemonApi,
    private val daemon: DaemonRepository,
    private val profileDao: ProfileDao,
    private val selections: SelectedNodeDao,
    private val dispatchers: AppDispatchers,
    private val logger: Logger,
) {
    private val eventJson = Json { ignoreUnknownKeys = true }

    suspend fun overview(): ProxyOverview {
        val proxies = citrus.proxies()
        val mode = citrus.config().mode
        return ProxyOverview(mode, ProxyGroups.ordered(proxies, mode))
    }

    /**
     * The groups of [profile] as its YAML lists them, with the nodes remembered for it: what the
     * screen shows while the core is stopped. Null when the profile cannot be read as YAML.
     */
    suspend fun profileOverview(profile: ProfileRef): ProxyOverview? {
        val content = api.profile(profile.id).content
        val chosen = selections.forProfile(profile.id).associate { it.groupName to it.nodeName }
        return withContext(dispatchers.default) { ProfileGroups.read(content, chosen) }
    }

    /** Picks [node] in [group] and remembers it for the active profile. */
    suspend fun select(group: String, node: String) {
        citrus.selectProxy(group, node)
        remember(group, node)
    }

    /** Remembers [node] in [group] for the active profile; the core takes it when it starts (restoreSelections). */
    suspend fun remember(group: String, node: String) {
        val profile = activeProfile() ?: return
        profileDao.insertMissing(listOf(ProfileEntity(id = profile.id, name = profile.name, source = ProfileSource.LOCAL)))
        selections.upsert(SelectedNodeEntity(profileId = profile.id, groupName = group, nodeName = node))
    }

    /** Delays of every member that answered within the test timeout. */
    suspend fun testGroup(group: ProxyGroup): Map<String, Int> = citrus.groupDelay(group.name, group.testUrl)

    suspend fun providers(): List<ProviderSummary> = citrus.proxyProviders().values
        .filter { it.updatable }
        .sortedBy { it.name }
        .map { ProviderSummary(it.name, it.vehicleType, it.proxies.size, it.subscriptionInfo) }

    suspend fun updateProvider(name: String) = citrus.updateProxyProvider(name)

    suspend fun healthCheckProvider(name: String) = citrus.healthCheckProxyProvider(name)

    suspend fun setMode(mode: CitrusMode) = citrus.setMode(mode)

    /** chain.health events of the core; unreadable ones are skipped. */
    fun chainHealth(): Flow<ChainHealth> = citrus.events(setOf(CitrusStreamEvent.CHAIN_HEALTH)).mapNotNull(::chainHealthOf)

    /**
     * Puts back the nodes chosen for the active profile after the core reloaded it. The controller
     * has no batch call, so only groups whose choice differs get a PUT.
     */
    suspend fun restoreSelections() {
        val profile = activeProfile() ?: return
        val wanted = selections.forProfile(profile.id)
        if (wanted.isEmpty()) return
        val proxies = citrus.proxies()
        val changes = wanted.filter { selection ->
            val group = proxies[selection.groupName]
            group != null && group.groupKind == GroupKind.SELECTOR && group.now != selection.nodeName && selection.nodeName in group.all
        }
        changes.forEach { citrus.selectProxy(it.groupName, it.nodeName) }
        if (changes.isNotEmpty()) logger.info(TAG, "restored ${changes.size} node choices")
    }

    private suspend fun activeProfile(): ProfileRef? = (daemon.status.value ?: api.status()).activeProfile

    private fun chainHealthOf(event: CitrusStreamEvent): ChainHealth? {
        val data = event.data ?: return null
        return try {
            eventJson.decodeFromJsonElement(ChainHealth.serializer(), data)
        } catch (e: IllegalArgumentException) {
            logger.warn(TAG, "skipped a malformed chain.health event: ${e.javaClass.simpleName}")
            null
        }
    }

    private companion object {
        const val TAG = "ProxiesRepository"
    }
}
