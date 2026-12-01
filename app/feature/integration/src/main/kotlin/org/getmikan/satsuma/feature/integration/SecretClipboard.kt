package org.getmikan.satsuma.feature.integration

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.os.Build
import android.os.PersistableBundle

/** Copies the Intent API secret marked as sensitive. */
internal object SecretClipboard {
    // ClipDescription.EXTRA_IS_SENSITIVE is API 33; the same key is honoured by keyboards and
    // clipboard previews on older releases, so the literal works on every supported version.
    private const val EXTRA_IS_SENSITIVE = "android.content.extra.IS_SENSITIVE"

    fun copy(context: Context, label: String, secret: String) {
        val clipboard = context.getSystemService(ClipboardManager::class.java) ?: return
        val clip = ClipData.newPlainText(label, secret)
        clip.description.extras = PersistableBundle().apply { putBoolean(EXTRA_IS_SENSITIVE, true) }
        clipboard.setPrimaryClip(clip)
    }

    /** Android 13+ shows its own clipboard confirmation; a second one from the app is noise. */
    fun needsOwnConfirmation(): Boolean = Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU
}
