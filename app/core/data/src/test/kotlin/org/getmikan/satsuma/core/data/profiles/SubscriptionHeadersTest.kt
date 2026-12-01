package org.getmikan.satsuma.core.data.profiles

import java.time.Instant
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull

class SubscriptionHeadersTest {

    @Test
    fun userInfoWithEveryField() {
        val quota = SubscriptionHeaders.quota("upload=455727941; download=6174315083; total=1073741824000; expire=1671815872")

        assertEquals(TrafficQuota(455_727_941, 6_174_315_083, 1_073_741_824_000, Instant.ofEpochSecond(1_671_815_872)), quota)
        assertEquals(6_630_043_024, quota?.used)
    }

    @Test
    fun userInfoIsLenientAboutSpacingCaseAndDecimals() {
        val quota = SubscriptionHeaders.quota(" Upload = 1.5E3 ;DOWNLOAD=20;total=100; expire=0; extra=abc")

        assertEquals(TrafficQuota(1_500, 20, 100, null), quota, "expire=0 means no expiry")
    }

    @Test
    fun userInfoWithoutTrafficIsIgnored() {
        assertNull(SubscriptionHeaders.quota(null))
        assertNull(SubscriptionHeaders.quota(""))
        assertNull(SubscriptionHeaders.quota("expire=1671815872"))
        assertNull(SubscriptionHeaders.quota("garbage"))
    }

    @Test
    fun negativeNumbersBecomeZero() {
        assertEquals(TrafficQuota(0, 5, 0, null), SubscriptionHeaders.quota("upload=-3; download=5"))
    }

    @Test
    fun updateIntervalIsHoursWithinBounds() {
        assertEquals(24, SubscriptionHeaders.updateIntervalHours("24"))
        assertEquals(12, SubscriptionHeaders.updateIntervalHours(" 12 "))
        assertNull(SubscriptionHeaders.updateIntervalHours("0"))
        assertNull(SubscriptionHeaders.updateIntervalHours("100000"))
        assertNull(SubscriptionHeaders.updateIntervalHours("daily"))
        assertNull(SubscriptionHeaders.updateIntervalHours(null))
    }

    @Test
    fun fileNamePrefersTheExtendedForm() {
        assertEquals("Мой профиль.yaml", SubscriptionHeaders.fileName("attachment; filename=\"fallback.yaml\"; filename*=UTF-8''%D0%9C%D0%BE%D0%B9%20%D0%BF%D1%80%D0%BE%D1%84%D0%B8%D0%BB%D1%8C.yaml"))
        assertEquals("a+b.yaml", SubscriptionHeaders.fileName("attachment; filename*=utf-8''a+b.yaml"))
    }

    @Test
    fun fileNameFromThePlainFormWithoutPath() {
        assertEquals("sub.yaml", SubscriptionHeaders.fileName("attachment; filename=\"sub.yaml\""))
        assertEquals("sub", SubscriptionHeaders.fileName("inline; filename=../../etc/sub"))
        assertNull(SubscriptionHeaders.fileName("attachment"))
        assertNull(SubscriptionHeaders.fileName(null))
        assertNull(SubscriptionHeaders.fileName("attachment; filename*=UTF-8''%ZZ"))
    }
}
