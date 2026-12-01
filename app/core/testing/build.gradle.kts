plugins {
    alias(libs.plugins.kotlin.jvm)
}

// Test doubles shared by the unit tests of every module; nothing here ships in the app.
dependencies {
    api(projects.core.model)
    api(projects.core.common)
    // InMemoryDataStore is a DataStore<Preferences>: a JVM module gets the JVM variant of the artifact.
    api(libs.datastore.preferences)
    // PortRedirect points the app's OkHttp clients at a MockWebServer.
    api(libs.okhttp)
}
