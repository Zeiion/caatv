plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

dependencies {
    testImplementation("junit:junit:4.13.2")
}

val licenseAssetsDir = layout.buildDirectory.dir("generated/licenseAssets")
val prepareLicenseAssets by tasks.registering(Sync::class) {
    from(rootProject.file("../../LICENSE")) {
        rename { "CAATV-GPL-3.0.txt" }
    }
    from(rootProject.file("../../licenses/CAATV-MIT-legacy.txt"))
    from(rootProject.file("../../licenses/android"))
    into(licenseAssetsDir.map { it.dir("licenses") })
}
tasks.named("preBuild") {
    dependsOn(prepareLicenseAssets)
}

android {
    namespace = "com.zeiion.caatv.mobile"
    compileSdk = 35
    sourceSets["main"].assets.srcDir(licenseAssetsDir)

    defaultConfig {
        applicationId = "com.zeiion.caatv.mobile"
        minSdk = 26
        targetSdk = 35
        versionCode = 5
        versionName = "0.2.3"
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions {
        jvmTarget = "17"
    }
}
