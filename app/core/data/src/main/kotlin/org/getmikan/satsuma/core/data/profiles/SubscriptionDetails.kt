package org.getmikan.satsuma.core.data.profiles

import java.time.Instant
import org.getmikan.satsuma.core.common.error.AppError

/** What the profiles screen shows about a subscription; the URL itself stays in the repository. */
data class SubscriptionDetails(
    val host: String,
    /** 0 when automatic updates are off. */
    val autoUpdateHours: Int,
    val lastSuccessAt: Instant?,
    val lastError: AppError?,
    val quota: TrafficQuota?,
)
