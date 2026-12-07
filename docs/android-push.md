# Android push notifications (FCM)

The Flutter app in `mobile/` can receive the notifications the server already
sends to browsers (campaign recap published, session reminders) through
Firebase Cloud Messaging. This is the operator guide: creating the Firebase
project, configuring the server, and verifying delivery.

The app ships **without** `google-services.json`. It fetches the public Firebase
options from the server after sign-in and initialises Firebase at runtime, so the
same APK works against any deployment and no Google Services Gradle plugin is
applied. Web Push (VAPID) and Android push are independent channels; a user with
both gets both.

## 1. Create the Firebase project

1. Open the [Firebase console](https://console.firebase.google.com/) and create
   (or reuse) a project. Its **project ID** (for example `dnd-prod`) is one of
   the values the server needs.
2. Add an **Android app** whose package name is `xyz.vandijke.dnd` — it must match
   `applicationId` in `mobile/android/app/build.gradle.kts`. A mismatch makes FCM
   reject tokens with `INVALID_ARGUMENT` or the app silently never receives
   messages.
3. Note the values under **Project settings → General → Your apps** (the same
   ones `google-services.json` would contain):
   - **API key** (`AIza…`)
   - **Application ID** (`1:1234567890:android:abc123`)
   - **Sender ID** (the numeric project number)
   - **Project ID**
4. Under **Project settings → Service accounts**, click *Generate new private
   key* and download the JSON. This is the credential the Go server uses to call
   the FCM HTTP v1 API; treat it as a secret and never commit it.

No `google-services.json` is downloaded or added to the repository.

## 2. Configure the server

In the admin panel, open the **Integrations** tab, section **Firebase Cloud
Messaging (Android App)**:

1. Paste the **service account JSON** downloaded in step 1.4. It is validated on
   save and stored with the repo's existing `crypto` package; when
   `AI_ENCRYPTION_KEY` is set the value is AES-GCM encrypted at rest, otherwise
   it is stored as-is (the same trade-off as the AI endpoint API keys, and the
   warning is logged at startup).
2. Fill in **Firebase Project ID**, **Service Account Email** (pre-filled from
   the JSON when possible), **Messaging Sender ID**, **Firebase API Key** and
   **Firebase App ID**.
3. Tick **Enable Android push (FCM)** and save. Enabling is refused unless the
   service account and all four client fields are present.
4. Click **Test FCM**. It sends to the calling admin's own registered Android
   devices and reports how many were delivered — register a device first.

The service account is only ever reported back as "stored"; the JSON body is
never returned by the API.

## 3. Install the app and allow notifications

Build and install the APK (`flutter build apk`, or run from `mobile/`). On first
sign-in the app:

1. calls `GET /api/push/config` and receives the Firebase client options (or
   `enabled: false`, in which case push stays off with no error shown);
2. initialises Firebase from those options;
3. asks for the Android 13+ notification permission;
4. registers its FCM token with `POST /api/push/devices`;
5. refreshes the registration whenever Firebase rotates the token.

Signing out calls `DELETE /api/push/devices` for the current token, so a
signed-out phone stops receiving that account's notifications.

## 4. What gets sent

Server-side sends use the FCM HTTP v1 API with the stored service account. They
share the payloads the WebSocket/Web Push path already uses:

- campaign recap published;
- session and event reminders from the scheduler.

A message is delivered to a user's Android devices when the user is a member of
the campaign, has at least one registered device, and has not muted that
campaign. Tokens FCM reports as unregistered are deleted on the spot.

No real credentials belong in this repository: the admin fields are the only
place they live, and the service account is write-only over the API.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| Test FCM says 0 devices | The admin has no registered device: sign in on the phone first. |
| `INVALID_ARGUMENT` / `UNREGISTERED` in server logs | The APK's `applicationId` differs from the Firebase Android app, or the token was issued for another project. |
| No notification while the app is open | Expected on Android: foreground messages are shown in-app, not in the tray. |
| Delivery fails with `fcm: parse service account` | The pasted JSON is malformed; re-download the key. |
