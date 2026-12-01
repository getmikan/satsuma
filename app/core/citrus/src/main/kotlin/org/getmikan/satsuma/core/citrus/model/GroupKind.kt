package org.getmikan.satsuma.core.citrus.model

/** Proxy group types of the Citrus controller (CitrusProxy.type). */
enum class GroupKind(val wireName: String, val selectable: Boolean) {
    SELECTOR("Selector", selectable = true),
    URL_TEST("URLTest", selectable = true),
    FALLBACK("Fallback", selectable = true),
    LOAD_BALANCE("LoadBalance", selectable = false),
    CHAIN("Chain", selectable = false),
    ;

    companion object {
        fun of(type: String): GroupKind? = entries.firstOrNull { it.wireName == type }
    }
}
