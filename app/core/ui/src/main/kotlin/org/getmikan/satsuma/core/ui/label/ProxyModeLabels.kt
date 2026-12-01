package org.getmikan.satsuma.core.ui.label

import androidx.annotation.StringRes
import org.getmikan.satsuma.core.model.ProxyMode
import org.getmikan.satsuma.core.ui.R

/** Names of the data planes, shared by the dashboard and the settings. */
@StringRes
fun ProxyMode.labelRes(): Int = when (this) {
    ProxyMode.TPROXY -> R.string.mode_tproxy
    ProxyMode.TUN -> R.string.mode_tun
    ProxyMode.REDIRECT -> R.string.mode_redirect
    ProxyMode.MIXED -> R.string.mode_mixed
}
