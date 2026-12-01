package org.getmikan.satsuma.core.data.apps

import java.text.Collator
import kotlinx.coroutines.withContext
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi

/** Apps of every Android user: the daemon reads packages.list (all users), PackageManager adds labels. */
class AppsRepository(
    private val api: SatsumaDaemonApi,
    private val appInfo: InstalledAppInfo,
    private val userProfiles: UserProfiles,
    private val dispatchers: AppDispatchers,
) {
    suspend fun installedApps(): List<UserApps> {
        val packages = api.installedPackages()
        return withContext(dispatchers.io) {
            val collator = Collator.getInstance()
            packages
                .flatMap { pkg -> pkg.users.map { userId -> AppEntry(pkg.packageName, userId, appInfo.label(pkg.packageName), pkg.system) } }
                .groupBy { it.userId }
                .toSortedMap()
                .map { (userId, apps) -> UserApps(userId, userProfiles.kindOf(userId), apps.sortedWith(compareBy(collator) { it.label })) }
        }
    }
}
