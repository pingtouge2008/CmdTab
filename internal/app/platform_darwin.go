package app

import "cmdtab/internal/darwin"

// onMac is set on macOS, whose permissions and key symbols the settings show.
const onMac = true

func accessibilityTrusted() bool { return darwin.AccessibilityTrusted() }

func screenCaptureAllowed() bool { return darwin.ScreenCaptureAllowed() }

func requestScreenCapture() { darwin.RequestScreenCapture() }
