package org.getmikan.satsuma.feature.profiles

import android.content.ContentResolver
import android.net.Uri
import android.provider.OpenableColumns
import java.io.ByteArrayOutputStream
import java.io.IOException
import java.io.InputStream
import kotlinx.coroutines.withContext
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.data.error.UserFacingException
import org.getmikan.satsuma.core.model.ContractPatterns

/** Reads a file chosen through the Storage Access Framework, at most the daemon's 8 MiB profile limit. */
class ProfileFileReader(
    private val resolver: ContentResolver,
    private val dispatchers: AppDispatchers,
) {
    /** @throws UserFacingException with FileTooLarge or FileUnreadable */
    suspend fun read(uri: Uri): ProfileFile = withContext(dispatchers.io) {
        try {
            val bytes = resolver.openInputStream(uri)?.use(::readCapped) ?: throw UserFacingException(AppError.FileUnreadable)
            ProfileFile(displayName(uri), String(bytes, Charsets.UTF_8).removePrefix(BYTE_ORDER_MARK))
        } catch (e: IOException) {
            throw UserFacingException(AppError.FileUnreadable, e)
        } catch (e: SecurityException) {
            // The picker's grant can be gone by the time the file is read.
            throw UserFacingException(AppError.FileUnreadable, e)
        }
    }

    // InputStream.readNBytes is Java 9 and missing on Android 12, so the copy is done by hand.
    private fun readCapped(stream: InputStream): ByteArray {
        val out = ByteArrayOutputStream()
        val buffer = ByteArray(BUFFER_BYTES)
        while (true) {
            val read = stream.read(buffer)
            if (read < 0) return out.toByteArray()
            out.write(buffer, 0, read)
            if (out.size() > ContractPatterns.MAX_PROFILE_BYTES) throw UserFacingException(AppError.FileTooLarge)
        }
    }

    private fun displayName(uri: Uri): String =
        resolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { cursor ->
            if (cursor.moveToFirst()) cursor.getString(0) else null
        }.orEmpty()

    private companion object {
        const val BUFFER_BYTES = 64 * 1024
        const val BYTE_ORDER_MARK = "\uFEFF"
    }
}
