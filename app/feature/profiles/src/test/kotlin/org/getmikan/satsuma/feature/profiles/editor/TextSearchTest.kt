package org.getmikan.satsuma.feature.profiles.editor

import kotlin.test.Test
import kotlin.test.assertEquals

class TextSearchTest {
    @Test
    fun findsEveryOccurrenceIgnoringCase() {
        assertEquals(listOf(0, 10), TextSearch.find("Proxy: a\n proxy: b", "proxy"))
    }

    @Test
    fun overlappingMatchesAreCountedOnce() {
        assertEquals(listOf(0, 2), TextSearch.find("aaaa", "aa"))
    }

    @Test
    fun blankQueriesFindNothing() {
        assertEquals(emptyList(), TextSearch.find("text", " "))
    }
}
