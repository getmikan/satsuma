package org.getmikan.satsuma.feature.settings

/** A list typed as text (one entry per line or separated by commas), checked entry by entry. */
data class ListInput(val values: List<String>, val invalid: List<String>, val tooMany: Boolean) {
    val valid: Boolean get() = invalid.isEmpty() && !tooMany

    companion object {
        private val SEPARATORS = Regex("[\\s,]+")

        fun parse(text: String, pattern: Regex, max: Int, maxLength: Int = Int.MAX_VALUE): ListInput {
            val values = text.split(SEPARATORS).filter(String::isNotEmpty).distinct()
            val invalid = values.filterNot { it.length <= maxLength && pattern.matches(it) }
            return ListInput(values, invalid, tooMany = values.size > max)
        }
    }
}
