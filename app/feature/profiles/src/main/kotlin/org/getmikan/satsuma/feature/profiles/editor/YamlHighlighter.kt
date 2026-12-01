package org.getmikan.satsuma.feature.profiles.editor

/**
 * A line-based YAML highlighter for profiles: keys, quoted strings and comments. It is not a parser;
 * it only has to look right for the block-style YAML Clash profiles are written in.
 */
object YamlHighlighter {
    private val KEY = Regex("^(\\s*(?:-\\s+)?)([A-Za-z0-9_.\\-/]+|\"[^\"]*\"|'[^']*')\\s*:(?=\\s|$)")
    private val QUOTED = Regex("\"(?:[^\"\\\\]|\\\\.)*\"|'(?:[^']|'')*'")

    fun spans(text: String): List<HighlightSpan> {
        val spans = mutableListOf<HighlightSpan>()
        var lineStart = 0
        while (lineStart <= text.length) {
            val lineEnd = text.indexOf('\n', lineStart).let { if (it < 0) text.length else it }
            line(text.substring(lineStart, lineEnd), lineStart, spans)
            lineStart = lineEnd + 1
        }
        return spans
    }

    private fun line(line: String, offset: Int, spans: MutableList<HighlightSpan>) {
        val commentAt = commentStart(line)
        val code = if (commentAt < 0) line else line.substring(0, commentAt)
        val key = KEY.find(code)
        key?.groups?.get(2)?.range?.let { spans += HighlightSpan(offset + it.first, offset + it.last + 1, HighlightKind.KEY) }
        val valueFrom = key?.range?.last?.plus(1) ?: 0
        QUOTED.findAll(code, valueFrom).forEach { spans += HighlightSpan(offset + it.range.first, offset + it.range.last + 1, HighlightKind.STRING) }
        if (commentAt >= 0) spans += HighlightSpan(offset + commentAt, offset + line.length, HighlightKind.COMMENT)
    }

    /** A # starts a comment at the line start or after whitespace, outside quotes. */
    private fun commentStart(line: String): Int {
        var quote: Char? = null
        line.forEachIndexed { index, char ->
            when {
                quote != null -> if (char == quote) quote = null
                char == '"' || char == '\'' -> quote = char
                char == '#' && (index == 0 || line[index - 1].isWhitespace()) -> return index
            }
        }
        return -1
    }
}
