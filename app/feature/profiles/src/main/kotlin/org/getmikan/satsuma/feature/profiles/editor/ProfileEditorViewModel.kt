package org.getmikan.satsuma.feature.profiles.editor

import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.TextFieldValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.data.profiles.ProfileRepository
import org.getmikan.satsuma.core.ui.notice.Notice
import org.getmikan.satsuma.feature.profiles.R

/**
 * Edits one profile; nothing is saved before citrus -t accepts it. An empty [initialProfileId]
 * creates a local profile on the first save. The text lives here so it survives rotation.
 */
class ProfileEditorViewModel(
    initialProfileId: String,
    private val repository: ProfileRepository,
) : ViewModel() {
    private var profileId = initialProfileId
    private var savedContent = ""

    private val mutableState = MutableStateFlow(ProfileEditorUiState())
    val state: StateFlow<ProfileEditorUiState> = mutableState.asStateFlow()

    private val mutableText = MutableStateFlow(TextFieldValue(""))
    val text: StateFlow<TextFieldValue> = mutableText.asStateFlow()

    init {
        load()
    }

    fun load() {
        if (profileId.isEmpty()) {
            mutableState.update { it.copy(loaded = true) }
            return
        }
        mutableState.update { it.copy(loadError = null) }
        viewModelScope.launch {
            val content = attempt(onFailure = { error -> mutableState.update { it.copy(loadError = error) } }) {
                repository.content(profileId)
            } ?: return@launch
            val subscription = repository.isSubscription(profileId)
            savedContent = content.content
            mutableText.value = TextFieldValue(content.content)
            mutableState.update { it.copy(loaded = true, name = content.info.name, subscription = subscription, dirty = false) }
        }
    }

    fun onTextChange(value: TextFieldValue) {
        mutableText.value = value
        mutableState.update { it.copy(dirty = value.text != savedContent, check = null) }
    }

    /** Moves the selection, for example onto a search hit; the content does not change. */
    fun select(start: Int, end: Int) {
        val length = mutableText.value.text.length
        mutableText.update { it.copy(selection = TextRange(start.coerceIn(0, length), end.coerceIn(0, length))) }
    }

    fun onNameChange(name: String) {
        mutableState.update { it.copy(name = name.take(ProfileEditorUiState.MAX_NAME_LENGTH), dirty = true) }
    }

    fun check() {
        if (busy()) return
        mutableState.update { it.copy(checking = true) }
        viewModelScope.launch {
            validate()
            mutableState.update { it.copy(checking = false) }
        }
    }

    /** Validates first and saves only what citrus -t accepted. */
    fun save() {
        if (busy() || !mutableState.value.nameValid) return
        mutableState.update { it.copy(saving = true) }
        viewModelScope.launch {
            val content = mutableText.value.text
            if (validate()?.ok == true) store(content)
            mutableState.update { it.copy(saving = false) }
        }
    }

    fun onNoticeShown() = mutableState.update { it.copy(notice = null) }

    private suspend fun validate(): CheckResult? {
        val content = mutableText.value.text
        val result = attempt(::fail) { repository.validate(content) } ?: return null
        val check = CheckResult(result.ok, result.output, result.durationMs)
        mutableState.update { it.copy(check = check) }
        return check
    }

    private suspend fun store(content: String) {
        val info = attempt(::fail) { repository.save(profileId, mutableState.value.name.trim(), content) } ?: return
        profileId = info.id
        savedContent = content
        mutableState.update { it.copy(name = info.name, dirty = mutableText.value.text != content, notice = Notice.Done(R.string.editor_saved)) }
    }

    private fun busy(): Boolean = mutableState.value.let { it.checking || it.saving || !it.loaded }

    private fun fail(error: AppError) {
        mutableState.update { state ->
            val output = (error as? AppError.ConfigInvalid)?.output
            state.copy(notice = Notice.Failure(error), check = output?.let { CheckResult(false, it, 0) } ?: state.check)
        }
    }
}
