pluginManagement {
    repositories {
        google {
            content {
                includeGroupByRegex("com\\.android.*")
                includeGroupByRegex("com\\.google.*")
                includeGroupByRegex("androidx.*")
                // KSP comes from Maven Central; a Google Maven error must not fail its resolution.
                excludeGroup("com.google.devtools.ksp")
            }
        }
        mavenCentral()
        gradlePluginPortal()
    }
}

// Provisions the Temurin JDK 21 toolchain the build pins (see build.gradle.kts).
plugins {
    id("org.gradle.toolchains.foojay-resolver-convention") version "1.0.0"
}

dependencyResolutionManagement {
    repositoriesMode = RepositoriesMode.FAIL_ON_PROJECT_REPOS
    repositories {
        // Android and AndroidX groups resolve only from Google Maven, so a look-alike
        // artifact published under those groups to Maven Central can never win.
        google {
            content {
                includeGroupByRegex("com\\.android.*")
                includeGroupByRegex("com\\.google.*")
                includeGroupByRegex("androidx.*")
                excludeGroup("com.google.devtools.ksp")
            }
        }
        mavenCentral {
            content {
                excludeGroupByRegex("com\\.android.*")
                excludeGroupByRegex("androidx.*")
            }
        }
    }
}

enableFeaturePreview("TYPESAFE_PROJECT_ACCESSORS")

// The root project is the application module (src/main); core and feature
// modules are its subprojects. Adding or removing a module is a coordinator
// change: this file and the root build.gradle.kts dependencies.
rootProject.name = "satsuma"

include(
    ":core:model",
    ":core:common",
    ":core:ipc",
    ":core:citrus",
    ":core:database",
    ":core:datastore",
    ":core:data",
    ":core:ui",
    ":core:testing",
    ":feature:dashboard",
    ":feature:proxies",
    ":feature:profiles",
    ":feature:apps",
    ":feature:telemetry",
    ":feature:settings",
    ":feature:automation",
    ":feature:integration",
)
