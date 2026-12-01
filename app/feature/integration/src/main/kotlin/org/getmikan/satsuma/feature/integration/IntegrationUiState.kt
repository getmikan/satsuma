package org.getmikan.satsuma.feature.integration

import org.getmikan.satsuma.core.ui.notice.Notice

data class IntegrationUiState(
    val intentApiEnabled: Boolean = false,
    val secret: String? = null,
    val secretVisible: Boolean = false,
    val busy: Boolean = false,
    val notice: Notice? = null,
) {
    // Keeps the secret out of logs and crash reports that print the state.
    override fun toString(): String =
        "IntegrationUiState(intentApiEnabled=$intentApiEnabled, secret=${if (secret == null) "none" else "set"}, " +
            "secretVisible=$secretVisible, busy=$busy, notice=$notice)"
}
