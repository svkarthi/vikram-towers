# Android APK Build & GitHub Releases Distribution Guide

The Vikram Towers Android app (`mobile/`) is built automatically in **GitHub Actions** and published directly to **GitHub Releases** as an installable `.apk` — **₹0 cost**, no Google Play developer fee, and no external build service required.

## 1. Configure the API URL Variable (One-Time)

In your GitHub repository (`https://github.com/svkarthi/vikram-towers`):

1. Go to **Settings -> Secrets and variables -> Actions -> Variables**.
2. Set `VITE_API_BASE_URL` (shared with GitHub Pages) or `EXPO_PUBLIC_API_BASE_URL` to your Oracle Cloud HTTPS API URL:
   ```text
   https://<HOTEL_DOMAIN>/api/v1
   ```
   *(Never store secrets or passwords in `EXPO_PUBLIC_*` variables.)*

## 2. Build & Publish an APK to GitHub Releases

You can trigger [release-android-apk.yml](../.github/workflows/release-android-apk.yml) in either of two ways:

- **Option A — Manual button in GitHub UI:**
  1. Open **Actions -> Build & Release Android APK**.
  2. Click **Run workflow** (optionally enter a tag like `v0.1.0`, or leave blank for `v0.1.<run_number>`).
- **Option B — Push a Git tag:**
  ```bash
  git tag v0.1.0
  git push origin v0.1.0
  ```

Once the workflow finishes, your signed APK (`vikram-towers-<tag>.apk`) and SHA-256 checksum are published under **Releases** in your GitHub repository.

## 3. Installing on Staff Android Devices

1. Open the GitHub Releases page on the staff member's Android phone and download `vikram-towers-<tag>.apk`.
2. Allow **"Install unknown apps"** when prompted by Android and install.
3. Open **Vikram Towers**, confirm the green **API Online** status, and sign in with each staff member's account. Auth tokens are stored in Android Keystore via `expo-secure-store`.
