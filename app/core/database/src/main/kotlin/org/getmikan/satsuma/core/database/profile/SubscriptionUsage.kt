package org.getmikan.satsuma.core.database.profile

import androidx.room.ColumnInfo
import java.time.Instant

/** subscription-userinfo of the last download: traffic in bytes and the expiry, when the panel sent them. */
data class SubscriptionUsage(
    @ColumnInfo(name = "upload")
    val upload: Long,
    @ColumnInfo(name = "download")
    val download: Long,
    @ColumnInfo(name = "total")
    val total: Long,
    @ColumnInfo(name = "expire_at")
    val expireAt: Instant?,
)
