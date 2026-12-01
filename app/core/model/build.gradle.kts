plugins {
    alias(libs.plugins.kotlin.jvm)
    alias(libs.plugins.kotlin.serialization)
}

dependencies {
    api(libs.kotlinx.serialization.json)
    api(libs.kotlinx.coroutines.core)
}

// The contract fixtures shared with the Go daemon (proto/satsuma/v1/fixtures).
tasks.test {
    systemProperty("satsuma.proto.dir", rootProject.file("../proto/satsuma/v1").absolutePath)
}
