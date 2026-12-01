package org.getmikan.satsuma.feature.apps

import androidx.compose.material3.Checkbox
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics

/** The split tunneling checkbox, named after the app for screen readers. */
@Composable
internal fun SelectionBox(checked: Boolean, enabled: Boolean, label: String, onCheckedChange: (Boolean) -> Unit) {
    val description = stringResource(R.string.apps_split_app, label)
    Checkbox(
        checked = checked,
        onCheckedChange = onCheckedChange,
        enabled = enabled,
        modifier = Modifier.semantics { contentDescription = description },
    )
}
