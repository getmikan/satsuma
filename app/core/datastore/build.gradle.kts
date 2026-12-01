plugins {
    alias(libs.plugins.android.library)
    alias(libs.plugins.kotlin.serialization)
}

android {
    namespace = "org.getmikan.satsuma.core.datastore"
}

dependencies {
    implementation(projects.core.model)
    implementation(libs.datastore.preferences)
    implementation(libs.androidx.appcompat)
    implementation(libs.koin.android)
    implementation(libs.kotlinx.serialization.json)
    testImplementation(projects.core.testing)
    testImplementation(libs.robolectric)
    testImplementation(libs.androidx.test.core)
}
