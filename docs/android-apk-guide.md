# Android APK Build & Staff Distribution Guide

The Vikram Towers Android app (`mobile/`) is built with React Native + Expo and talks to the same HTTPS REST API as the web application. For single-hotel staff use, you can distribute the APK directly without paying Google Play developer registration fees.

## 1. Point the App to Your Deployed HTTPS API

Never embed secrets in the mobile bundle. Only set the public API base URL:

```bash
export EXPO_PUBLIC_API_BASE_URL=https://hotel.example.com/api/v1
```

## 2. Option A — Build APK with Expo EAS (Free Tier, Recommended)

1. Install EAS CLI and log in with a free Expo account:
   ```bash
   cd mobile
   npm install -g eas-cli
   eas login
   ```
2. Configure an APK preview profile in `mobile/eas.json`:
   ```json
   {
     "build": {
       "preview": {
         "android": {
           "buildType": "apk"
         },
         "env": {
           "EXPO_PUBLIC_API_BASE_URL": "https://hotel.example.com/api/v1"
         }
       }
     }
   }
   ```
3. Trigger the Android APK build:
   ```bash
   eas build -p android --profile preview
   ```
4. Download the generated `.apk` from the Expo dashboard link.

## 3. Option B — Local Android Build (Zero External Services)

Requires Android Studio + JDK 17 + Android SDK installed locally:

```bash
cd mobile
EXPO_PUBLIC_API_BASE_URL=https://hotel.example.com/api/v1 npx expo prebuild --platform android
cd android && ./gradlew assembleRelease
```

The APK will be generated at `mobile/android/app/build/outputs/apk/release/app-release.apk`.

## 4. Installing on Staff Android Devices

1. Transfer the `.apk` securely to authorized staff devices.
2. Enable **"Install unknown apps"** for the file manager/browser on the device and install.
3. Open **Vikram Towers**, verify the green **API Online** status, and sign in with each staff member's individual credentials (tokens are stored in Android Keystore via `expo-secure-store`).
