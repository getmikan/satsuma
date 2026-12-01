package org.getmikan.satsuma.feature.profiles.editor

/** Case-insensitive occurrences of a query, for the editor's find bar. */
object TextSearch {
    /** Start offsets of every occurrence of [query] in [text]; none for a blank query. */
    fun find(text: String, query: String): List<Int> {
        if (query.isBlank()) return emptyList()
        val found = mutableListOf<Int>()
        var from = 0
        while (true) {
            val index = text.indexOf(query, from, ignoreCase = true)
            if (index < 0) return found
            found += index
            from = index + query.length
        }
    }
}
