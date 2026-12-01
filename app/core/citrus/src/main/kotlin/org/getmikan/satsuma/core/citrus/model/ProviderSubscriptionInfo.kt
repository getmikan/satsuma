package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** subscription-userinfo of an HTTP provider; the controller writes these keys capitalized. */
@Serializable
data class ProviderSubscriptionInfo(
    @SerialName("Upload")
    val upload: Long = 0L,
    @SerialName("Download")
    val download: Long = 0L,
    @SerialName("Total")
    val total: Long = 0L,
    @SerialName("Expire")
    val expire: Long = 0L,
)
