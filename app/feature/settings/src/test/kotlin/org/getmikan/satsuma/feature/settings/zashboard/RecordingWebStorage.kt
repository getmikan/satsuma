package org.getmikan.satsuma.feature.settings.zashboard

import android.webkit.WebStorage
import org.robolectric.annotation.Implementation
import org.robolectric.annotation.Implements
import org.robolectric.shadows.ShadowWebStorage

/** Records the WebStorage calls the app makes; Robolectric's own WebStorage does nothing with them. */
@Implements(WebStorage::class)
class RecordingWebStorage : ShadowWebStorage() {
    @Implementation
    fun deleteAllData() {
        calls += DELETE_ALL_DATA
        onDeleteAllData()
    }

    @Implementation
    fun deleteOrigin(origin: String) {
        calls += "$DELETE_ORIGIN $origin"
    }

    companion object {
        const val DELETE_ALL_DATA = "deleteAllData"
        const val DELETE_ORIGIN = "deleteOrigin"

        val calls = mutableListOf<String>()

        /** Runs inside deleteAllData, to see what the screen had done by then. */
        var onDeleteAllData: () -> Unit = {}

        fun reset() {
            calls.clear()
            onDeleteAllData = {}
        }
    }
}
