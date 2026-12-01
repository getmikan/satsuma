package org.getmikan.satsuma.core.datastore

import kotlin.test.Test
import kotlin.test.assertEquals

class AppLanguageTest {
    @Test
    fun theFirstTagDecides() {
        assertEquals(AppLanguage.SYSTEM, AppLanguage.fromTags(""))
        assertEquals(AppLanguage.RUSSIAN, AppLanguage.fromTags("ru"))
        assertEquals(AppLanguage.RUSSIAN, AppLanguage.fromTags("ru-RU,en-US"))
        assertEquals(AppLanguage.ENGLISH, AppLanguage.fromTags("en-GB"))
        assertEquals(AppLanguage.SYSTEM, AppLanguage.fromTags("de-DE"))
    }
}
