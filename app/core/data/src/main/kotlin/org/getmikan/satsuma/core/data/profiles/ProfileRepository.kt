package org.getmikan.satsuma.core.data.profiles

import java.time.Clock
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.withContext
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.error.UserFacingException
import org.getmikan.satsuma.core.data.error.toAppError
import org.getmikan.satsuma.core.database.overrides.ProfileOverrideDao
import org.getmikan.satsuma.core.database.overrides.ProfileOverrideEntity
import org.getmikan.satsuma.core.database.profile.ProfileDao
import org.getmikan.satsuma.core.database.profile.ProfileEntity
import org.getmikan.satsuma.core.database.profile.ProfileSource
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.ProfileContent
import org.getmikan.satsuma.core.model.ProfileInfo
import org.getmikan.satsuma.core.model.ValidationResult
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.model.event.DaemonEvent

/**
 * Profiles live in satsumad (content, validation with citrus -t); the app keeps where they come
 * from, subscription state and the user's rule overrides in Room.
 */
class ProfileRepository(
    private val api: SatsumaDaemonApi,
    private val daemon: DaemonRepository,
    private val profileDao: ProfileDao,
    private val overrideDao: ProfileOverrideDao,
    private val downloader: SubscriptionDownloader,
    private val clock: Clock,
    private val dispatchers: AppDispatchers,
) {
    /** Every daemon profile; emits again on profiles.changed and whenever the app's own data changes. */
    fun profiles(): Flow<List<ProfileItem>> = combine(daemonProfiles(), profileDao.observeAll()) { infos, rows ->
        val byId = rows.associateBy { it.id }
        infos.map { ProfileRows.item(it, byId[it.id]) }
    }

    /** Downloads [url] and creates a profile; [autoUpdateHours] null takes the panel's interval. */
    suspend fun addSubscription(url: String, name: String, autoUpdateHours: Int?): ProfileInfo {
        val target = requireNotNull(SubscriptionUrls.parse(url)) { "not an http(s) URL" }
        val downloaded = downloader.download(target, coreVersion())
        val content = prepared(downloaded.content, rules = emptyList())
        val info = api.putProfile("", ProfileNames.of(name, downloaded.fileName, target.host), content)
        val now = clock.instant()
        val row = ProfileEntity(
            id = info.id,
            name = info.name,
            source = ProfileSource.SUBSCRIPTION,
            subscriptionUrl = target.toString(),
            autoUpdateHours = (autoUpdateHours ?: downloaded.updateIntervalHours ?: DEFAULT_AUTO_UPDATE_HOURS).coerceIn(AUTO_UPDATE_RANGE),
            lastAttemptAt = now,
            lastSuccessAt = now,
            usage = ProfileRows.usage(downloaded.quota),
        )
        profileDao.upsert(row)
        return info
    }

    suspend fun importLocal(name: String, content: String): ProfileInfo {
        requireFits(content)
        val info = api.putProfile("", name, content)
        profileDao.upsert(ProfileEntity(id = info.id, name = info.name, source = ProfileSource.LOCAL))
        return info
    }

    /** Downloads the subscription again; the outcome is recorded either way. */
    suspend fun updateSubscription(id: String) {
        val row = requireNotNull(profileDao.get(id)) { "unknown profile $id" }
        update(row)
    }

    /** The background sweep: updates every subscription whose interval has passed. Stops when the daemon is unavailable. */
    suspend fun updateDueSubscriptions() {
        for (row in profileDao.dueForUpdate(clock.instant())) {
            try {
                update(row)
            } catch (e: Exception) {
                val error = e.toAppError() ?: throw e
                if (error is AppError.Unavailable) return
            }
        }
    }

    suspend fun activate(id: String): DaemonStatus = api.activateProfile(id)

    suspend fun delete(id: String) {
        api.deleteProfile(id)
        profileDao.delete(id)
    }

    suspend fun content(id: String): ProfileContent = api.profile(id)

    /** Whether the content of [id] is downloaded (and so replaced by the next update). */
    suspend fun isSubscription(id: String): Boolean = profileDao.get(id)?.source == ProfileSource.SUBSCRIPTION

    /** Saves edited content; citrus -t failures arrive as CONFIG_INVALID with its output. */
    suspend fun save(id: String, name: String, content: String): ProfileInfo {
        requireFits(content)
        val info = api.putProfile(id, name, content)
        profileDao.insertMissing(listOf(ProfileEntity(id = info.id, name = info.name, source = ProfileSource.LOCAL)))
        profileDao.rename(info.id, info.name)
        return info
    }

    suspend fun validate(content: String): ValidationResult {
        requireFits(content)
        return api.validateProfile(content)
    }

    suspend fun setAutoUpdateHours(id: String, hours: Int) {
        require(hours in AUTO_UPDATE_RANGE) { "auto update hours must be in $AUTO_UPDATE_RANGE" }
        profileDao.setAutoUpdateHours(id, hours)
    }

    fun overrides(id: String): Flow<List<String>> = overrideDao.observe(id).map { it?.prependRules.orEmpty() }

    /** Stores the user's rules and puts them into the current content at once. */
    suspend fun setOverrides(id: String, rules: List<String>) {
        require(rules.all(RulesOverride::isValidRule)) { "invalid rule" }
        val current = api.profile(id)
        api.putProfile(id, current.info.name, prepared(current.content, rules))
        profileDao.insertMissing(listOf(ProfileEntity(id = id, name = current.info.name, source = ProfileSource.LOCAL)))
        overrideDao.upsert(ProfileOverrideEntity(profileId = id, prependRules = rules))
    }

    /**
     * Downloads and replaces the content of [row]. The daemon refuses a profile deleted elsewhere
     * with -32030 instead of creating it again; its row (and its overrides) are forgotten then.
     */
    private suspend fun update(row: ProfileEntity) {
        val url = requireNotNull(row.subscriptionUrl?.let(SubscriptionUrls::parse)) { "profile ${row.id} has no subscription" }
        try {
            val downloaded = downloader.download(url, coreVersion())
            val rules = overrideDao.get(row.id)?.prependRules.orEmpty()
            api.putProfile(row.id, row.name, prepared(downloaded.content, rules))
            val quota = downloaded.quota
            profileDao.recordSuccess(row.id, clock.instant(), quota?.upload, quota?.download, quota?.total, quota?.expireAt)
        } catch (e: Exception) {
            when (val error = e.toAppError() ?: throw e) {
                AppError.NotFound -> profileDao.delete(row.id)
                is AppError.Unavailable -> Unit
                else -> record(row.id, error)
            }
            throw e
        }
    }

    private suspend fun record(id: String, error: AppError) {
        val (failure, detail) = ProfileRows.failure(error)
        profileDao.recordFailure(id, clock.instant(), failure, detail)
    }

    private fun daemonProfiles(): Flow<List<ProfileInfo>> =
        daemon.live({ api.profiles() }) { (it as? DaemonEvent.ProfilesChanged)?.profiles }

    private suspend fun coreVersion(): String = (daemon.status.value ?: api.status()).citrus.version

    /** [content] with the user's [rules] in front, within the daemon's size limit. */
    private suspend fun prepared(content: String, rules: List<String>): String = withContext(dispatchers.default) {
        val updated = RulesOverride.apply(content, rules) ?: throw UserFacingException(AppError.OverridesUnsupported)
        requireFits(updated)
        updated
    }

    // Measuring up to 8 MiB is CPU work; callers may be on the main thread.
    private suspend fun requireFits(content: String) = withContext(dispatchers.default) {
        if (content.toByteArray(Charsets.UTF_8).size > ContractPatterns.MAX_PROFILE_BYTES) {
            throw UserFacingException(AppError.ProfileTooLarge)
        }
    }

    companion object {
        const val MAX_AUTO_UPDATE_HOURS = 24 * 30
        val AUTO_UPDATE_RANGE = 0..MAX_AUTO_UPDATE_HOURS
        private const val DEFAULT_AUTO_UPDATE_HOURS = 24
    }
}
