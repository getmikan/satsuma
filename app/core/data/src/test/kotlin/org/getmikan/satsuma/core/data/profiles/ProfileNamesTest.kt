package org.getmikan.satsuma.core.data.profiles

import kotlin.test.Test
import kotlin.test.assertEquals

class ProfileNamesTest {
    @Test
    fun theUserChoiceThenTheFileNameThenTheHost() {
        assertEquals("Home", ProfileNames.of("  Home ", "sub.yaml", "panel.example"))
        assertEquals("sub", ProfileNames.of("", "sub.yaml", "panel.example"))
        assertEquals("panel.example", ProfileNames.of(" ", null, "panel.example"))
        assertEquals(128, ProfileNames.of("x".repeat(300), null, "h").length)
    }
}
