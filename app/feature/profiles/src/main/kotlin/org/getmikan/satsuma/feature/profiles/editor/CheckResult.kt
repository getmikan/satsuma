package org.getmikan.satsuma.feature.profiles.editor

/** Outcome of citrus -t on the editor content. */
data class CheckResult(val ok: Boolean, val output: String, val durationMs: Long)
