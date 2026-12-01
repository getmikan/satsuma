package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** A proxy provider of GET /providers/proxies; HTTP and File providers can be updated. */
@Serializable
data class CitrusProvider(
    @SerialName("name")
    val name: String = "",
    @SerialName("vehicleType")
    val vehicleType: String = "",
    @SerialName("proxies")
    val proxies: List<CitrusProxy> = emptyList(),
    @SerialName("subscriptionInfo")
    val subscriptionInfo: ProviderSubscriptionInfo? = null,
) {
    /** The built-in providers of inline groups have nothing to update. */
    val updatable: Boolean get() = vehicleType == VEHICLE_HTTP || vehicleType == VEHICLE_FILE

    private companion object {
        const val VEHICLE_HTTP = "HTTP"
        const val VEHICLE_FILE = "File"
    }
}
