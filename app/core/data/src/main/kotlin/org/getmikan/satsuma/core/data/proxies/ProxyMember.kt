package org.getmikan.satsuma.core.data.proxies

/** A member of a group: a proxy or a nested group; [delay] is null when untested or failed. */
data class ProxyMember(
    val name: String,
    val type: String,
    val delay: Int?,
    val isGroup: Boolean,
)
