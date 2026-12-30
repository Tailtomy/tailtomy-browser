package main

// Passed to both the pinned Linux image and the WSL Selkies process.
// File transfers are a direction list, not a lockable boolean.
func streamPolicy() []string {
	return []string{
		"SELKIES_FILE_TRANSFERS=none",
		"SELKIES_FILE_DIALOGS=false|locked",
		"SELKIES_COMMAND_ENABLED=false|locked",
		"SELKIES_ENABLE_CLIPBOARD=false|locked",
		"SELKIES_MICROPHONE_ENABLED=false|locked",
		"SELKIES_WEBCAM_ENABLED=false|locked",
		"SELKIES_GAMEPAD_ENABLED=false|locked",
		"SELKIES_PRINTING_ENABLED=false|locked",
		"SELKIES_ENABLE_SHARED=false|locked",
		"SELKIES_ENABLE_PLAYER2=false|locked",
		"SELKIES_ENABLE_PLAYER3=false|locked",
		"SELKIES_ENABLE_PLAYER4=false|locked",
	}
}
