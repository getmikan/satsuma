package org.getmikan.satsuma.core.datastore

/** The app language: the system one, or Russian or English chosen in the app. */
enum class AppLanguage(val tag: String?) {
    SYSTEM(null),
    RUSSIAN("ru"),
    ENGLISH("en"),
    ;

    companion object {
        /** The language of the first per-app locale tag; anything else follows the system. */
        fun fromTags(tags: String): AppLanguage {
            val first = tags.substringBefore(',').substringBefore('-').trim().lowercase()
            return entries.firstOrNull { it.tag == first } ?: SYSTEM
        }
    }
}
