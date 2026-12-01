plugins {
    alias(libs.plugins.kotlin.jvm)
    alias(libs.plugins.kotlin.serialization)
}

dependencies {
    implementation(projects.core.model)
    api(libs.kotlinx.coroutines.core)
    implementation(libs.okhttp)
    implementation(libs.koin.core)
}
