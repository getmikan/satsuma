package org.getmikan.satsuma.core.data.profiles

/**
 * Puts the user's rules in front of a profile's own rules, between marker comments, so a later
 * call (after a subscription update or an edit) replaces exactly that block. Only block-style
 * rule lists can take it; flow-style lists (`rules: [...]`) cannot.
 */
object RulesOverride {
    const val BEGIN = "# satsuma:overrides:begin"
    const val END = "# satsuma:overrides:end"

    private val RULES_KEY = Regex("^rules:\\s*(#.*)?$")
    private val FLOW_RULES = Regex("^rules:\\s*\\[")
    private val RULE = Regex("^[A-Z][A-Z0-9-]*,\\S.*$")
    private const val DEFAULT_INDENT = "  "
    private const val MAX_RULE_LENGTH = 1024

    /** A rule line as Citrus reads it: `TYPE,payload[,target[,options]]` on one line. */
    fun isValidRule(rule: String): Boolean =
        rule.length <= MAX_RULE_LENGTH && RULE.matches(rule) && rule.none { it == '\n' || it == '\r' }

    /** [content] with [rules] first in its rules list; null when the list is flow-style. */
    fun apply(content: String, rules: List<String>): String? {
        val lines = strip(content).lines()
        if (rules.isEmpty()) return lines.joinToString("\n")
        if (lines.any { FLOW_RULES.containsMatchIn(it) }) return null
        val keyIndex = lines.indexOfFirst { RULES_KEY.matches(it) }
        if (keyIndex < 0) return (lines.dropLastWhile(String::isBlank) + "rules:" + block(rules, DEFAULT_INDENT)).joinToString("\n") + "\n"
        val indent = itemIndent(lines, keyIndex)
        return (lines.take(keyIndex + 1) + block(rules, indent) + lines.drop(keyIndex + 1)).joinToString("\n")
    }

    /** [content] without a block an earlier [apply] put in. */
    fun strip(content: String): String {
        val lines = content.lines()
        val begin = lines.indexOfFirst { it.trim() == BEGIN }
        val end = lines.indexOfFirst { it.trim() == END }
        if (begin < 0 || end < begin) return content
        return (lines.take(begin) + lines.drop(end + 1)).joinToString("\n")
    }

    private fun block(rules: List<String>, indent: String): List<String> =
        listOf(indent + BEGIN) + rules.map { indent + "- " + quoted(it) } + (indent + END)

    // Single quotes keep any rule a plain string: YAML only needs a doubled quote inside.
    private fun quoted(rule: String): String = "'" + rule.replace("'", "''") + "'"

    private fun itemIndent(lines: List<String>, keyIndex: Int): String {
        val firstItem = lines.drop(keyIndex + 1).firstOrNull { it.trimStart().startsWith("-") } ?: return DEFAULT_INDENT
        return firstItem.takeWhile { it == ' ' }
    }
}
