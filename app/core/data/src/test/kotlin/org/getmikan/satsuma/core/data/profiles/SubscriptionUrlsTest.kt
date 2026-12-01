package org.getmikan.satsuma.core.data.profiles

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class SubscriptionUrlsTest {
    @Test
    fun httpsOrLoopbackOnly() {
        assertTrue(SubscriptionUrls.isValid(" https://panel.example/sub/token "))
        assertTrue(SubscriptionUrls.isValid("http://127.0.0.1:8080/sub"))
        assertFalse(SubscriptionUrls.isValid("http://panel.example/sub/token"), "cleartext would expose the token")
        assertFalse(SubscriptionUrls.isValid("ftp://panel.example/sub"))
        assertFalse(SubscriptionUrls.isValid("panel.example/sub"))
        assertFalse(SubscriptionUrls.isValid(""))
    }

    @Test
    fun onlyTheHostIsShown() {
        assertEquals("panel.example", SubscriptionUrls.hostOf("https://panel.example/sub/secret-token?flag=1"))
        assertEquals("", SubscriptionUrls.hostOf("not a url"))
    }
}
