package org.getmikan.satsuma.feature.profiles.editor

import kotlin.test.Test
import kotlin.test.assertEquals

class YamlHighlighterTest {
    private fun kinds(text: String) = YamlHighlighter.spans(text).map { text.substring(it.start, it.end) to it.kind }

    @Test
    fun keysValuesAndComments() {
        assertEquals(
            listOf("mixed-port" to HighlightKind.KEY, "# local only" to HighlightKind.COMMENT),
            kinds("mixed-port: 7890 # local only"),
        )
    }

    @Test
    fun listItemsAndQuotedStrings() {
        val text = "proxies:\n  - name: 'NL #1'\n    server: \"nl.example\""

        assertEquals(
            listOf(
                "proxies" to HighlightKind.KEY,
                "name" to HighlightKind.KEY,
                "'NL #1'" to HighlightKind.STRING,
                "server" to HighlightKind.KEY,
                "\"nl.example\"" to HighlightKind.STRING,
            ),
            kinds(text),
        )
    }

    @Test
    fun aHashInsideAWordOrQuotesIsNoComment() {
        assertEquals(listOf("url" to HighlightKind.KEY), kinds("url: https://a.example/#frag"))
        assertEquals(listOf("# whole line" to HighlightKind.COMMENT), kinds("# whole line"))
    }

    @Test
    fun rulesWithoutKeysAreLeftAlone() {
        assertEquals(emptyList(), kinds("  - DOMAIN-SUFFIX,example.org,DIRECT"))
    }

    @Test
    fun offsetsCountEveryLine() {
        val spans = YamlHighlighter.spans("a: 1\n\nb: 2")

        assertEquals(listOf(0 to 1, 6 to 7), spans.map { it.start to it.end })
    }
}
