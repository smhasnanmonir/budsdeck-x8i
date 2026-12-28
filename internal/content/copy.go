// Package content holds every user-facing string in one place, keyed by the
// protocol and profile values it describes. Screens read copy from here and
// content tests check that every supported option has complete copy.
package content

import "strings"

const (
	AppName      = "BudsDeck"
	Tagline      = "Earbuds companion"
	Version      = "0.1.0"
	DeviceName   = "HONOR CHOICE Earbuds X8i"
	ModelLabel   = "VLN-ME00"
	ProfileBadge = "X8i profile · AXRM"
)

// NavItem is one entry of the sidebar.
type NavItem struct {
	ID       string
	Label    string
	Caption  string
	Shortcut string
}

// Nav lists the four main screens in sidebar order.
var Nav = []NavItem{
	{ID: "home", Label: "Home", Caption: "Battery, noise control and spatial audio", Shortcut: "1"},
	{ID: "find", Label: "Find earbuds", Caption: "Ring each earbud nearby", Shortcut: "2"},
	{ID: "shortcuts", Label: "Shortcuts", Caption: "Taps and press-and-hold", Shortcut: "3"},
	{ID: "settings", Label: "Settings", Caption: "Sound modes and connections", Shortcut: "4"},
}

// Sidebar copy.
const (
	SidebarSync       = "Sync now"
	SidebarSyncBusy   = "Syncing…"
	SidebarSwitch     = "Change device"
	SidebarConnected  = "Connected"
	SidebarDemo       = "Demo preview"
	SidebarLinkDown   = "Reconnecting…"
	SidebarIdle       = "Not connected"
	SidebarSyncHint   = "Read every setting from the earbuds again"
	SidebarSwitchHint = "Disconnect and choose another device"
)

// Top bar copy.
const (
	StatusConnected    = "Connected"
	StatusDemo         = "Demo mode"
	StatusConnecting   = "Connecting…"
	StatusReconnecting = "Reconnecting…"
	StatusOffline      = "Not connected"
	SyncTooltip        = "Sync from earbuds (Ctrl+R)"
)

// Page titles and subtitles.
const (
	HomeTitle         = "Home"
	HomeSubtitle      = "Everything connected, at a glance."
	FindTitle         = "Find earbuds"
	FindSubtitle      = "Ring your earbuds to help you find them when they're nearby."
	ShortcutsTitle    = "Shortcuts"
	ShortcutsSubtitle = "Choose what your taps and press-and-hold do."
	SettingsTitle     = "Settings"
	SettingsSubtitle  = "Fine-tune sound and latency. Some modes can't be combined."
)

// Home copy.
const (
	HomeHeroSummary    = "Noise control, sound modes, shortcuts and Find — calmly in one place."
	HomeFindAction     = "Find earbuds"
	HomeSettingsAction = "Sound settings"
	HomeBatteryTitle   = "Battery"

	HomeBatteryUnreported   = "Not reporting"
	HomeBatteryHint         = "A dash means the earbud is in the case or not reporting a level."
	BatteryLeft             = "Left earbud"
	BatteryRight            = "Right earbud"
	BatteryCase             = "Charging case"
	HomeNoiseTitle          = "Noise control"
	HomeNoiseSubtitle       = "Choose how much of the world you let in."
	HomeNoiseDepth          = "ANC depth"
	HomeNoiseDepthSub       = "Fine-tune how strongly noise cancelling works."
	HomeNoiseDepthOff       = "Available when Noise cancelling is on."
	HomeSpatialTitle        = "Spatial audio"
	HomeSpatialSub          = "Surround yourself with a wider, more immersive soundstage."
	HomeSpatialOn           = "On"
	HomeSpatialOff          = "Off"
	HomeSpatialConflict     = "Spatial audio can't be combined with Adaptive ANC or Dynamic bass."
	HomeSpatialBlocked      = "Turn off %s in Settings to use spatial audio."
	HomeSpatialOpenSettings = "Open Settings"
	HomeNoiseConfirmed      = "Noise control confirmed by earbuds"
	HomeDepthConfirmed      = "ANC depth confirmed by earbuds"
	HomeSpatialConfirmed    = "Spatial audio confirmed by earbuds"
	HomeLinkTitle           = "Connection details"
	HomeLinkModel           = "Model"
	HomeLinkProfile         = "Profile"
	HomeLinkTransport       = "Transport"
	HomeLinkTransportValue  = "Bluetooth Classic · SPP"
	HomeLinkLastSync        = "Last confirmed"
	HomeLinkDemoTransport   = "Built-in simulator"
	HomeLinkJustNow         = "Just now"
)

// Find screen copy.
const (
	FindRingLeft         = "Ring Left earbud"
	FindRingRight        = "Ring Right earbud"
	FindStop             = "Stop ringing"
	FindStarting         = "Starting ring…"
	FindStopping         = "Stopping ring…"
	FindRinging          = "Ringing"
	FindIdle             = "Not ringing"
	FindLeftLabel        = "Left earbud"
	FindRightLabel       = "Right earbud"
	FindRingingToast     = "Earbuds confirmed the ring"
	FindStoppedToast     = "Ring stopped"
	FindInfoTitle        = "Works nearby only"
	FindInfoBody         = "Find earbuds rings over Bluetooth, so it only works while your earbuds are connected and within range. It is not a GPS tracker, and ringing may stop on its own after a short while."
	FindBothNote         = "Both earbuds are ringing. Stop each one when you find it."
	FindDisabledHint     = "Reconnect the earbuds to start ringing."
	FindIllustrationNote = "Each earbud rings on its own, so you can find one without waking the other."
)

// Shortcuts copy.
const (
	ShortcutsTabTap               = "Tap"
	ShortcutsTabHold              = "Press and hold"
	ShortcutsDuringCall           = "DURING A CALL"
	ShortcutsNotOnCall            = "While not on a call"
	ShortcutsFixedBadge           = "Fixed by firmware"
	ShortcutsTapCallWhen          = "Tap twice during a call"
	ShortcutsTapCallWhat          = "Answer / End a call"
	ShortcutsHoldCallWhen         = "Press for 2s during an incoming call"
	ShortcutsHoldCallWhat         = "Reject a call"
	ShortcutsCallNote             = "Call controls are built into the earbuds firmware and can't be changed here."
	ShortcutsEditNote             = "Changes are sent to your earbuds and read back. The value updates only after the earbuds confirm it."
	ShortcutsHoldGroupTitle       = "Press for 2s while not on a call"
	ShortcutsHoldModesTitle       = "Noise control modes"
	ShortcutsHoldModesHint        = "Choose at least two modes. Press and hold cycles through them in order."
	ShortcutsHoldModesBlockedHint = "Keep at least two modes in the cycle."
	ShortcutsTapArtCaption        = "Double-tap or triple-tap the stem"
	ShortcutsHoldArtCaption       = "Press and hold the stem for 2 seconds"
	ShortcutsTapTipTitle          = "Good to know"
	ShortcutsTapTip1              = "Shortcuts apply while you're not on a call."
	ShortcutsTapTip2              = "Double-tap and triple-tap can be set separately for each earbud."
	ShortcutsTapTip3              = "Choose None to ignore a gesture."
	ShortcutsHoldTip1             = "Press and hold cycles through the modes you tick here."
	ShortcutsHoldTip2             = "The second-long press rejects an incoming call on its own."
	ShortcutsHoldTip3             = "Pick None to make press-and-hold do nothing."
	ShortcutsChangeConfirmed      = "Shortcut confirmed by earbuds"
	ShortcutsHoldConfirmed        = "Press-and-hold setting confirmed by earbuds"
	ShortcutsCycleConfirmed       = "Noise control cycle confirmed by earbuds"
	ShortcutsLeft                 = "Left"
	ShortcutsRight                = "Right"
	ShortcutsTapTwice             = "Tap twice while not on a call"
	ShortcutsTapThree             = "Tap three times while not on a call"
	ShortcutsHoldRow              = "Press for 2s while not on a call"
	ShortcutsHoldModesRow         = "Noise control modes"
	ShortcutsSubTapTwice          = "Double-tap"
	ShortcutsSubTapThree          = "Triple-tap"
)

// Settings copy.
const (
	SettingsSoundSection         = "SOUND MODES"
	SettingsLinkSection          = "CONNECTIVITY"
	SettingsDualTitle            = "Dual connection"
	SettingsDualDesc             = "Keep two devices connected at once and switch between them automatically."
	SettingsDualBlocked          = ""
	SettingsDualConfirmed        = "Dual connection confirmed by earbuds"
	SettingsBlockedHint          = "Turn off %s first."
	SettingsGameHint             = "Game mode turns off by itself when Bluetooth disconnects, so it is re-read after every reconnect."
	SettingsMutexTitle           = "How modes combine"
	SettingsMutexBody            = "Spatial surround sound, Dynamic bass and Adaptive ANC are mutually exclusive: only one can be on. Game mode works alongside any of them."
	SettingsMutexExclusiveTitle  = "ONLY ONE AT A TIME"
	SettingsMutexExclusiveItems  = "Spatial surround sound\nDynamic bass\nAdaptive ANC"
	SettingsMutexCompatibleTitle = "WORKS WITH EVERYTHING"
	SettingsMutexCompatibleItem  = "Game mode"
	SettingsDeviceTitle          = "Device & link"
	SettingsDeviceName           = "Device"
	SettingsDeviceModel          = "Model"
	SettingsDeviceAddress        = "Address"
	SettingsDeviceProfile        = "Profile"
	SettingsDeviceTransport      = "Transport"
	SettingsDeviceSynced         = "Last confirmed"
	SettingsDevicePairing        = "Paired in Windows"
	SettingsSyncNow              = "Sync now"
	SettingsSwitchDevice         = "Change device"
	SettingsDemoNotice           = "Demo mode simulates an X8i. Nothing here touches real Bluetooth hardware."
)

// Switch and mode names used as nouns in hints and summaries.
const (
	SpatialShort     = "Spatial surround sound"
	DynamicBassShort = "Dynamic bass"
	GameModeShort    = "Game mode"
	AdaptiveANCShort = "Adaptive ANC"
)

// Connect screen copy.
const (
	ConnectTitle          = "Connect your earbuds"
	ConnectSubtitle       = "Use the HONOR CHOICE Earbuds X8i paired with Windows. No account, no cloud."
	ConnectPairedSection  = "Paired devices"
	ConnectScan           = "Scan again"
	ConnectScanning       = "Scanning…"
	ConnectConnect        = "Connect"
	ConnectConnecting     = "Connecting…"
	ConnectRecommended    = "Recommended"
	ConnectPairedBadge    = "Paired"
	ConnectConnectedBadge = "Connected now"
	ConnectDemoBadge      = "Built-in"
	ConnectEmptyTitle     = "No paired earbuds found"
	ConnectEmptyBody      = "Pair your X8i in Windows Settings → Bluetooth & devices, make sure it is nearby, then scan again."
	ConnectOtherNote      = "Only the X8i profile is supported. Other paired devices are listed in case you want to try them."
	ConnectDemoTitle      = "Try the demo"
	ConnectDemoBody       = "Open every screen with simulated X8i earbuds. Nothing is sent over Bluetooth."
	ConnectDemoButton     = "Open demo"
	ConnectFootNote       = "BudsDeck talks to the earbuds over Bluetooth Classic SPP (RFCOMM) with a checksummed, read-back-verified protocol. It never sends firmware updates, resets or unpair commands."
	ConnectDeviceTip      = "Make sure HONOR AI Space is closed while BudsDeck is connected; only one app can hold the SPP channel at a time."
	ConnectProgress       = "Reading battery and settings from the earbuds…"
	ConnectHeroAlt        = "HONOR CHOICE Earbuds X8i illustration"
)

// Banner and toast copy.
const (
	BannerDismiss           = "Dismiss"
	BannerReconnecting      = "Connection lost"
	BannerReconnectingBody  = "Trying to reach the earbuds again. Controls are paused until they answer."
	BannerReconnected       = "Reconnected"
	BannerReconnectedBody   = "State was read again from the earbuds, including Game mode."
	BannerChooseDevice      = "Change device"
	BannerConflictTitle     = "That combination isn't allowed"
	BannerRejectedTitle     = "The earbuds didn't accept that change"
	BannerNotConfirmedTitle = "Not confirmed"
	BannerNotConfirmedBody  = "The earbuds haven't reported the new value yet, so the screen still shows what they last confirmed."
	BannerSyncTitle         = "Couldn't read the earbuds"
	BannerSyncBody          = "They may be out of range, or another app is using the connection."
	BannerConnectTitle      = "Couldn't connect"
	BannerConnectConflict   = "The earbuds may be connected to another app. Close HONOR AI Space and try again."
	ConnectUnsupportedTitle = "Live Bluetooth is unavailable on this system"
	ConnectUnsupportedBody  = "Use the built-in X8i demo to explore every screen without hardware, or run BudsDeck on Windows 10 or 11."
	ConnectDemoReady        = "Demo earbuds connected"
	ConnectDemoReadyBody    = "Every control is simulated inside the app."
	ConnectLiveReady        = "Earbuds connected"
	ConnectLiveReadyBody    = "Battery and settings were read from the device."
	SyncToastTitle          = "Synced from earbuds"
	SyncToastBody           = "Battery and every setting were read again."
	ReconnectedToastTitle   = "Reconnected"
	ReconnectedToastBody    = "State was read again from the earbuds."
)

// Extra connect-screen labels.
const (
	ConnectBrandNote     = "No account · No cloud · Works offline"
	ConnectPairedCaption = "Earbuds already paired with Windows."
	ConnectScanningLine  = "Scanning paired devices…"

	ConnectRowPairedMeta = "Paired in Windows"
	ConnectTryBadge      = "Other device"
	ConnectButtonLabel   = "Connect"

	ShortcutsCyclePrefix = "Cycle: "
	ConnectShowOthers    = "Show other paired devices"
	ConnectHideOthers    = "Hide other paired devices"
	ConnectNoX8iTitle    = "No X8i found"
	ConnectNoX8iBody     = "BudsDeck is built for the HONOR CHOICE Earbuds X8i. If you want to try another paired device, show the other devices below."
	ShortcutsConfirming  = "Confirming…"
	HomeBatteryLabel     = "BATTERY"
	BannerDismissLabel   = "Dismiss notification"
	ChangeTooltipPrefix  = "Change "
	ConnectToPrefix      = "Connect to "
	StopRingingPrefix    = "Stop ringing "
)

// DisplayName keeps a device name's " · suffix" together when the name wraps,
// so a narrow card breaks it as "X8i · Demo" rather than leaving a lone dot at
// the end of a line.
func DisplayName(name string) string {
	return strings.ReplaceAll(name, " · ", "\u00A0·\u00A0")
}

// ConnectToLabel is the accessible name of a device's Connect button.
func ConnectToLabel(name string) string { return ConnectToPrefix + name }

// StopRingingLabel is the accessible name of a stop-ringing button.
func StopRingingLabel(side string) string { return StopRingingPrefix + side }

// Confidence labels shown in confirmation toasts and connection details.
const (
	ConfirmedByEarbuds = "Confirmed by earbuds"
	DemoConfirmed      = "Simulated confirmation"
	ReconnectHint      = "Keep the earbuds nearby and HONOR AI Space closed."
)
