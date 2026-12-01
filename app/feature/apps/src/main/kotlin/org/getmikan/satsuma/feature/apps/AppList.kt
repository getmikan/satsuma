package org.getmikan.satsuma.feature.apps

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Apps
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.apps.UserProfileKind
import org.getmikan.satsuma.core.ui.component.EmptyState
import org.getmikan.satsuma.core.ui.component.ErrorState
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.SkeletonList

/** Search, the system apps switch, a tab header and the apps grouped by Android user. */
@Composable
internal fun AppList(
    state: AppsUiState,
    viewModel: AppsViewModel,
    header: @Composable () -> Unit,
    trailing: @Composable (AppRow) -> Unit,
) {
    when (val sections = state.sections) {
        LoadState.Loading -> SkeletonList()
        is LoadState.Failed -> ErrorState(sections.error, viewModel::reload)
        is LoadState.Ready -> LazyColumn {
            item(key = HEADER_KEY) {
                Column {
                    header()
                    SearchRow(state, viewModel)
                }
            }
            if (sections.value.isEmpty()) item(key = EMPTY_KEY) { NoApps() }
            sections.value.forEach { section ->
                item(key = "user-${section.userId}") { SectionHeader(sectionTitle(section)) }
                items(section.rows, key = { "${it.entry.userId}/${it.entry.packageName}" }) { row ->
                    AppListItem(row, viewModel::icon) { trailing(row) }
                }
            }
        }
    }
}

@Composable
private fun SearchRow(state: AppsUiState, viewModel: AppsViewModel) {
    Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), verticalAlignment = Alignment.CenterVertically) {
        OutlinedTextField(
            value = state.query,
            onValueChange = viewModel::setQuery,
            singleLine = true,
            leadingIcon = { Icon(Icons.Outlined.Search, contentDescription = null) },
            placeholder = { Text(stringResource(R.string.apps_search)) },
            modifier = Modifier.weight(1f),
        )
        FilterChip(
            selected = state.showSystem,
            onClick = { viewModel.setShowSystem(!state.showSystem) },
            label = { Text(stringResource(R.string.apps_show_system)) },
            modifier = Modifier.padding(start = 8.dp),
        )
    }
}

@Composable
private fun NoApps() {
    EmptyState(
        icon = Icons.Outlined.Apps,
        title = stringResource(R.string.apps_empty_title),
        body = stringResource(R.string.apps_empty_body),
        modifier = Modifier.padding(24.dp),
    )
}

@Composable
private fun sectionTitle(section: AppSection): String {
    val count = section.rows.size
    val user = when (section.kind) {
        UserProfileKind.PERSONAL -> stringResource(R.string.apps_user_personal)
        UserProfileKind.PROFILE -> stringResource(R.string.apps_user_profile)
        UserProfileKind.OTHER_USER -> stringResource(R.string.apps_user_other, section.userId)
    }
    return pluralStringResource(R.plurals.apps_section, count, user, count)
}

private const val HEADER_KEY = "header"
private const val EMPTY_KEY = "empty"
