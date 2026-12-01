import com.android.build.api.dsl.LibraryExtension
import org.gradle.api.tasks.testing.logging.TestExceptionFormat
import org.jetbrains.kotlin.gradle.dsl.JvmTarget
import org.jetbrains.kotlin.gradle.tasks.KotlinCompile

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.android.library) apply false
    alias(libs.plugins.kotlin.jvm) apply false
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
    alias(libs.plugins.ksp) apply false
    alias(libs.plugins.room) apply false
}

val javaVersion = JavaVersion.VERSION_21
val compileSdkVersion = libs.versions.compileSdk.get().toInt()
val minSdkVersion = libs.versions.minSdk.get().toInt()

// javac and AGP's jlink step (JdkImageTransform) run on a pinned Temurin 21:
// GraalVM's jlink needs jdk.internal.vm.ci and JetBrains Runtime has no jlink,
// so the JDK that happens to run Gradle must not decide.
val pinnedJavaCompiler = javaToolchains.compilerFor {
    languageVersion = JavaLanguageVersion.of(21)
    vendor = JvmVendorSpec.ADOPTIUM
}

// Release signing comes from the environment (CI secrets); without it the
// release build is unsigned and only the debug build is installable.
val keystoreFile = providers.environmentVariable("SATSUMA_KEYSTORE_FILE")
val releaseSigned = keystoreFile.isPresent

android {
    namespace = "org.getmikan.satsuma"
    compileSdk = compileSdkVersion

    defaultConfig {
        // satsumad binds the app channel to this package (auth-issue), so
        // build types must not add an applicationId suffix.
        applicationId = "org.getmikan.satsuma"
        minSdk = minSdkVersion
        targetSdk = libs.versions.targetSdk.get().toInt()
        versionCode = providers.gradleProperty("satsuma.versionCode").get().toInt()
        versionName = providers.gradleProperty("satsuma.versionName").get()
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
    }

    signingConfigs {
        if (releaseSigned) {
            create("release") {
                storeFile = file(keystoreFile.get())
                storePassword = providers.environmentVariable("SATSUMA_KEYSTORE_PASSWORD").get()
                keyAlias = providers.environmentVariable("SATSUMA_KEY_ALIAS").get()
                keyPassword = providers.environmentVariable("SATSUMA_KEY_PASSWORD").get()
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            if (releaseSigned) {
                signingConfig = signingConfigs.getByName("release")
            }
        }
    }

    compileOptions {
        sourceCompatibility = javaVersion
        targetCompatibility = javaVersion
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    androidResources {
        generateLocaleConfig = true
    }

    packaging {
        resources.excludes += "/META-INF/{AL2.0,LGPL2.1}"
    }

    testOptions {
        unitTests {
            isIncludeAndroidResources = true
            isReturnDefaultValues = true
        }
    }

    lint {
        abortOnError = true
    }
}

dependencies {
    implementation(projects.core.model)
    implementation(projects.core.common)
    implementation(projects.core.ipc)
    implementation(projects.core.citrus)
    implementation(projects.core.database)
    implementation(projects.core.datastore)
    implementation(projects.core.data)
    implementation(projects.core.ui)
    implementation(projects.feature.dashboard)
    implementation(projects.feature.proxies)
    implementation(projects.feature.profiles)
    implementation(projects.feature.apps)
    implementation(projects.feature.telemetry)
    implementation(projects.feature.settings)
    implementation(projects.feature.automation)
    implementation(projects.feature.integration)

    implementation(platform(libs.compose.bom))
    implementation(libs.bundles.compose)
    implementation(libs.bundles.feature)
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.appcompat)
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.lifecycle.process)
    implementation(libs.androidx.work.runtime)
    implementation(platform(libs.koin.bom))
    implementation(libs.koin.android)
    implementation(libs.koin.androidx.workmanager)
    implementation(libs.kotlinx.serialization.json)
    debugImplementation(libs.compose.ui.tooling)

    testImplementation(libs.bundles.unit.test)
    testImplementation(platform(libs.koin.bom))
    testImplementation(libs.koin.test.junit4)
    testImplementation(libs.robolectric)
    testImplementation(libs.androidx.test.core)
}

// Conventions shared by every module, kept here so module build files only
// declare their namespace and dependencies.
subprojects {
    pluginManager.withPlugin("com.android.library") {
        extensions.configure<LibraryExtension> {
            compileSdk = compileSdkVersion
            defaultConfig {
                minSdk = minSdkVersion
                testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
            }
            compileOptions {
                sourceCompatibility = javaVersion
                targetCompatibility = javaVersion
            }
            testOptions {
                unitTests {
                    isIncludeAndroidResources = true
                    isReturnDefaultValues = true
                }
            }
            lint {
                abortOnError = true
            }
        }
        dependencies {
            add("implementation", platform(libs.koin.bom))
            add("testImplementation", platform(libs.koin.bom))
            add("testImplementation", libs.bundles.unit.test)
        }
    }

    pluginManager.withPlugin("org.jetbrains.kotlin.plugin.compose") {
        extensions.configure<LibraryExtension> {
            buildFeatures {
                compose = true
            }
        }
        dependencies {
            add("implementation", platform(libs.compose.bom))
            add("implementation", libs.bundles.compose)
            add("debugImplementation", libs.compose.ui.tooling)
            add("testImplementation", platform(libs.compose.bom))
        }
    }

    pluginManager.withPlugin("org.jetbrains.kotlin.jvm") {
        extensions.configure<JavaPluginExtension> {
            sourceCompatibility = javaVersion
            targetCompatibility = javaVersion
        }
        dependencies {
            add("implementation", platform(libs.koin.bom))
            add("testImplementation", platform(libs.koin.bom))
            add("testImplementation", libs.bundles.unit.test)
        }
        // JVM modules have no build variants; without this alias `gradlew testDebugUnitTest`
        // (CI and the release gate) would skip them, contract fixtures included.
        tasks.register("testDebugUnitTest") { dependsOn("test") }
    }

    tasks.withType<KotlinCompile>().configureEach {
        compilerOptions {
            jvmTarget.set(JvmTarget.JVM_21)
        }
    }

    tasks.withType<Test>().configureEach {
        testLogging {
            events("failed")
            exceptionFormat = TestExceptionFormat.FULL
        }
    }
}

allprojects {
    tasks.withType<JavaCompile>().configureEach {
        javaCompiler.set(pinnedJavaCompiler)
    }
}

tasks.withType<KotlinCompile>().configureEach {
    compilerOptions {
        jvmTarget.set(JvmTarget.JVM_21)
    }
}
