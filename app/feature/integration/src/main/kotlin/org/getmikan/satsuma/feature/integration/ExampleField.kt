package org.getmikan.satsuma.feature.integration

import androidx.annotation.StringRes

/** One line of an app-specific example: a translated label and either a literal or a translated value. */
internal data class ExampleField(
    @param:StringRes val label: Int,
    val value: String = "",
    @param:StringRes val valueRes: Int? = null,
)
