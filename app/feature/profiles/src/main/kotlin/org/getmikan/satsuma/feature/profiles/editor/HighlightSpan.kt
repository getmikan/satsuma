package org.getmikan.satsuma.feature.profiles.editor

/** [range] of the text, end exclusive, painted as [kind]. */
data class HighlightSpan(val start: Int, val end: Int, val kind: HighlightKind)
