package org.getmikan.satsuma.core.data.profiles

/** A downloaded subscription; not a data class, so its content (with server addresses and keys) never lands in logs. */
class DownloadedSubscription(
    val content: String,
    val quota: TrafficQuota?,
    val updateIntervalHours: Int?,
    val fileName: String?,
)
