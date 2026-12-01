package org.getmikan.satsuma.core.data

import org.koin.core.qualifier.named

/** Koin qualifier of the process-wide scope that shared streams live in. */
val ApplicationScope = named("application-scope")
