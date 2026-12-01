package org.getmikan.satsuma.core.data.error

import org.getmikan.satsuma.core.common.error.AppError

/** A failure that already knows how to explain itself: a download, a file, a profile layout. */
class UserFacingException(val error: AppError, cause: Throwable? = null) : Exception(error.toString(), cause)
