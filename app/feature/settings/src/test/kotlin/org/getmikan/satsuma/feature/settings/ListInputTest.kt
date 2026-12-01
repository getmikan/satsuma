package org.getmikan.satsuma.feature.settings

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue
import org.getmikan.satsuma.core.model.ContractPatterns

class ListInputTest {
    @Test
    fun entriesAreSplitByLinesSpacesAndCommasWithoutDuplicates() {
        val input = ListInput.parse("rmnet*\nwlan1, wlan1  ccmni0", ContractPatterns.INTERFACE_PATTERN, max = 64)

        assertEquals(listOf("rmnet*", "wlan1", "ccmni0"), input.values)
        assertTrue(input.valid)
    }

    @Test
    fun badEntriesAndTooLongListsAreReported() {
        val input = ListInput.parse("ok.example bad_domain! x", ContractPatterns.DOMAIN, max = 2)

        assertEquals(listOf("bad_domain!"), input.invalid)
        assertTrue(input.tooMany)
        assertFalse(input.valid)
    }

    @Test
    fun anEmptyListIsValid() {
        assertTrue(ListInput.parse("  \n ", ContractPatterns.DOMAIN, max = 1).valid)
    }
}
