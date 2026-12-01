package org.getmikan.satsuma.core.ui.component

import androidx.annotation.StringRes
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.R

/** Title and hint of a connection state the user has to act on. */
internal class ConnectionProblemText(@param:StringRes val title: Int, @param:StringRes val body: Int) {
    companion object {
        fun of(state: DaemonConnectionState): ConnectionProblemText = when (state) {
            DaemonConnectionState.NoRoot -> ConnectionProblemText(R.string.connection_no_root_title, R.string.connection_no_root_body)
            DaemonConnectionState.ModuleMissing ->
                ConnectionProblemText(R.string.connection_module_missing_title, R.string.connection_module_missing_body)
            DaemonConnectionState.DaemonNotRunning ->
                ConnectionProblemText(R.string.connection_daemon_down_title, R.string.connection_daemon_down_body)
            else -> ConnectionProblemText(R.string.connection_failed_title, R.string.connection_failed_body)
        }
    }
}
