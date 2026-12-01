package org.getmikan.satsuma.core.ui.component

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.ui.R

/** Tag of the loading skeleton, for UI tests. */
const val SKELETON_TAG = "skeleton"

/** One placeholder block. */
@Composable
fun SkeletonBlock(height: Dp, modifier: Modifier = Modifier) {
    Column(modifier.fillMaxWidth().height(height).clip(RoundedCornerShape(16.dp)).shimmer()) {}
}

/** Placeholder rows shaped like the list that is loading. */
@Composable
fun SkeletonList(modifier: Modifier = Modifier, rows: Int = 6, rowHeight: Dp = 72.dp) {
    val loading = stringResource(R.string.state_loading)
    Column(
        modifier = modifier
            .padding(16.dp)
            .testTag(SKELETON_TAG)
            .semantics { contentDescription = loading },
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        repeat(rows) { SkeletonBlock(rowHeight) }
    }
}
