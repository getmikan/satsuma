package org.getmikan.satsuma.core.ui.label

import org.getmikan.satsuma.core.ui.component.StatusTone

private const val FAST_MS = 300
private const val SLOW_MS = 800

/** How a proxy delay reads: fast, usable, slow, or failed (null). */
fun delayTone(delayMs: Int?): StatusTone = when {
    delayMs == null -> StatusTone.NEGATIVE
    delayMs < FAST_MS -> StatusTone.POSITIVE
    delayMs < SLOW_MS -> StatusTone.NEUTRAL
    else -> StatusTone.WARNING
}
