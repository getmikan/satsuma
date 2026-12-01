package org.getmikan.satsuma.feature.profiles.editor

import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.ui.notice.Notice

data class ProfileEditorUiState(
    /** Null while the content loads. */
    val loaded: Boolean = false,
    val loadError: AppError? = null,
    val name: String = "",
    /** Edits of a subscription profile are replaced by its next update. */
    val subscription: Boolean = false,
    val dirty: Boolean = false,
    val checking: Boolean = false,
    val saving: Boolean = false,
    val check: CheckResult? = null,
    val notice: Notice? = null,
) {
    val nameValid: Boolean get() = name.isNotBlank() && name.length <= MAX_NAME_LENGTH

    companion object {
        const val MAX_NAME_LENGTH = 128
    }
}
