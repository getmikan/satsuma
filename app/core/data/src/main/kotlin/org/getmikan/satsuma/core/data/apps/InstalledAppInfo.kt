package org.getmikan.satsuma.core.data.apps

import android.content.Context
import android.content.pm.ApplicationInfo
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.os.Build
import android.util.LruCache
import androidx.core.graphics.drawable.toBitmap
import java.util.concurrent.ConcurrentHashMap
import kotlinx.coroutines.withContext
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers

/**
 * Labels and icons from PackageManager (QUERY_ALL_PACKAGES). Packages installed only in another
 * user are still on the device, so MATCH_UNINSTALLED_PACKAGES finds them; icons of other users
 * carry the system badge (work profile briefcase).
 */
class InstalledAppInfo(
    context: Context,
    private val userProfiles: UserProfiles,
    private val dispatchers: AppDispatchers,
) {
    private val packageManager = context.packageManager
    private val labels = ConcurrentHashMap<String, String>()
    private val icons = LruCache<String, Bitmap>(MAX_CACHED_ICONS)

    /** Blocking; call from an I/O dispatcher. Falls back to the package name for unknown packages. */
    fun label(packageName: String): String = labels.getOrPut(packageName) {
        applicationInfo(packageName)?.loadLabel(packageManager)?.toString() ?: packageName
    }

    suspend fun icon(packageName: String, userId: Int, sizePx: Int): Bitmap? = withContext(dispatchers.io) {
        val key = "$userId/$packageName/$sizePx"
        icons.get(key) ?: loadIcon(packageName, userId, sizePx)?.also { icons.put(key, it) }
    }

    private fun loadIcon(packageName: String, userId: Int, sizePx: Int): Bitmap? {
        val info = applicationInfo(packageName) ?: return null
        val icon = packageManager.getApplicationIcon(info)
        val shown = if (userId == userProfiles.ownUserId) icon else packageManager.getUserBadgedIcon(icon, userProfiles.handleOf(userId))
        return shown.toBitmap(sizePx, sizePx)
    }

    // A package removed between the daemon listing it and this lookup is a normal race, not an error.
    private fun applicationInfo(packageName: String): ApplicationInfo? = try {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            packageManager.getApplicationInfo(packageName, PackageManager.ApplicationInfoFlags.of(LOOKUP_FLAGS.toLong()))
        } else {
            @Suppress("DEPRECATION")
            packageManager.getApplicationInfo(packageName, LOOKUP_FLAGS)
        }
    } catch (e: PackageManager.NameNotFoundException) {
        null
    }

    private companion object {
        const val LOOKUP_FLAGS = PackageManager.MATCH_UNINSTALLED_PACKAGES
        const val MAX_CACHED_ICONS = 256
    }
}
