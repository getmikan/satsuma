package org.getmikan.satsuma.core.citrus.model

/** Minimum level of the /logs stream. */
enum class CitrusLogLevel(val wireName: String) {
    DEBUG("debug"),
    INFO("info"),
    WARNING("warning"),
    ERROR("error"),
}
