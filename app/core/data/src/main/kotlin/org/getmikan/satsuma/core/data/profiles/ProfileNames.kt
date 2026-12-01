package org.getmikan.satsuma.core.data.profiles

import org.getmikan.satsuma.core.model.ContractPatterns

/** Names for new profiles: the user's choice, else the panel's file name, else the host. */
object ProfileNames {
    private val PROFILE_EXTENSIONS = listOf(".yaml", ".yml", ".txt", ".conf")

    fun of(requested: String, fileName: String?, fallback: String): String {
        val candidate = requested.trim().ifEmpty { fileName?.let(::withoutExtension).orEmpty().trim() }.ifEmpty { fallback.trim() }
        return candidate.take(ContractPatterns.MAX_PROFILE_NAME_LENGTH)
    }

    private fun withoutExtension(name: String): String {
        val extension = PROFILE_EXTENSIONS.firstOrNull { name.endsWith(it, ignoreCase = true) } ?: return name
        return name.dropLast(extension.length)
    }
}
