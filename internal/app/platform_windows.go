package app

// onMac is set on macOS, whose permissions and key symbols the settings show.
const onMac = false

// Windows asks no permission to hook the keyboard or picture windows.
func accessibilityTrusted() bool { return true }

func screenCaptureAllowed() bool { return true }

func requestScreenCapture() {}
