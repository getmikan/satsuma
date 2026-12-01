package org.getmikan.satsuma.core.data.profiles

import java.time.Instant

/** Traffic in bytes and the expiry a panel reports in subscription-userinfo. */
data class TrafficQuota(
    val upload: Long,
    val download: Long,
    /** 0 when the panel sets no limit. */
    val total: Long,
    val expireAt: Instant?,
) {
    val used: Long get() = upload + download
}
