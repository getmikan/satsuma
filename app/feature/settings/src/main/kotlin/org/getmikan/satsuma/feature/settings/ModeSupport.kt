package org.getmikan.satsuma.feature.settings

import org.getmikan.satsuma.core.model.Capabilities
import org.getmikan.satsuma.core.model.ProxyMode

/** Whether the kernel has what a data plane needs, from the daemon's capability probe. */
object ModeSupport {
    fun supported(mode: ProxyMode, capabilities: Capabilities): Boolean {
        val filter = capabilities.nftables || capabilities.iptablesRestore
        return when (mode) {
            ProxyMode.TPROXY -> (capabilities.nftables && capabilities.nftTproxy) || (capabilities.iptablesRestore && capabilities.xtTproxy)
            ProxyMode.TUN -> capabilities.tunDevice
            ProxyMode.REDIRECT -> filter
            ProxyMode.MIXED -> filter && capabilities.tunDevice
        }
    }
}
