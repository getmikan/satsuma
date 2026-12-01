package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class PackageList(
    @SerialName("packages")
    val packages: List<InstalledPackage> = emptyList(),
)
