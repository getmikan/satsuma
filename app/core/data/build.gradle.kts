plugins {
    alias(libs.plugins.android.library)
    alias(libs.plugins.kotlin.serialization)
}

android {
    namespace = "org.getmikan.satsuma.core.data"
}

dependencies {
    api(projects.core.model)
    // Screens use the Citrus DTOs (traffic, connections, groups) through the repositories.
    api(projects.core.citrus)
    // App preferences (theme, language, list options) reach the screens through this module.
    api(projects.core.datastore)
    implementation(projects.core.common)
    implementation(projects.core.database)
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.work.runtime)
    implementation(libs.okhttp)
    // Reads a stopped core's groups from the profile YAML (proxies screen).
    implementation(libs.snakeyaml.engine)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.koin.android)
    implementation(libs.koin.androidx.workmanager)
    testImplementation(projects.core.ipc)
    testImplementation(projects.core.testing)
    testImplementation(libs.koin.test.junit4)
    testImplementation(libs.okhttp.mockwebserver)
    testImplementation(libs.room.runtime)
    testImplementation(libs.robolectric)
    testImplementation(libs.androidx.test.core)
    testImplementation(libs.androidx.work.testing)
}
