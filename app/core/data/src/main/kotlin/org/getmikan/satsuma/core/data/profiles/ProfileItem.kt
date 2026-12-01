package org.getmikan.satsuma.core.data.profiles

import java.time.Instant

/** A daemon profile with what the app knows about it; [subscription] is null for local profiles. */
data class ProfileItem(
    val id: String,
    val name: String,
    val active: Boolean,
    val updatedAt: Instant,
    val sizeBytes: Long,
    val subscription: SubscriptionDetails?,
)
