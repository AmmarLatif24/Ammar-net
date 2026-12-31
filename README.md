# Ammar-net 1.8.1 for Windows x64

# Installaion Guide:

1. Download the Program
2. Extract the Folder
3. Password = ammar-pwd
4. go To the Windows Folder and Run Ammar-net-Setup-x64
5. If face an error just click the file Check-Defender
6. You are Good to go.

Note:

1. After installation whenever you turn-on you System if it not work automatically just double-click the file Check-Startup
2. Just need atleast Two Network Adaptor to turn it on \[if you only have 1 it will auto turn off]
3. You can also manage it how you want to use it from Right bottom by click the app icon in \[show hidden app]
4. You can Enable the Game Mode when you do gaming for best Speed
5. While using browser it will do load-balancing and will auto chose your best internet speed or you can set Mannulay by changing Interface Metrix
6. If you are using the same Network on Ethernet and Wifi it will bost your adaptor to give you stable speed both Upload and Download
7. More Internet Adaptor More Speed you will Get As Reference check screen shoot as i am using 3 Adaptors



## Windows Security

Leave Microsoft Defender and SmartScreen enabled. If Windows blocks a file, stop and check Windows Security > Virus \& threat protection > Protection history. Do not restore a quarantined file or add an exclusion. Check-Defender.cmd is an optional local read-only check for matching Defender records. No results do not establish safety. If SmartScreen shows a reputation warning, note its exact wording and publisher. The installer and app are unsigned. SHA256SUMS.txt identifies these build files for troubleshooting and does not certify trust.

## Install and start automatically

Quit the previous tray app. Extract the ZIP, open windows/Ammar-net-Setup-x64.exe and leave Start at Sign-In and launch now checked. The installer is unsigned. Use the same administrator account that you sign in with. If you enter a different administrator's credentials, the task will belong to that account. Domain policy may restrict scheduled tasks.

Use your everyday app password for setup and again when authorizing Start at Sign-In. The optional CMD and PowerShell installers also show this password dialog. Do not pass a password on the command line. Setup replaces the Ammar-net sign-in task and asks Windows to run it immediately. At subsequent sign-ins Windows waits 15 seconds before starting the tray. Allow about a minute for the desktop and connections to be ready. Look in the hidden icons next to the clock. There is no main window. Merging starts automatically when the requirements below are met. Pausing automatic start lasts for the current session.

To turn off future launches, uncheck Start at Sign-In in the tray. Skipping the setup option leaves any existing task unchanged. The optional CMD and PowerShell installers use the default checked option. To repair registration, rerun setup with that option selected.

## Check after restarting

Before opening the desktop shortcut, run Check-Startup.cmd from the extracted folder. Check the tray process, task state, last launch time, merging status and adapters. If the task details are inaccessible, run the check as administrator. The diagnostic only reads local information. Keep account names and IP addresses private when sharing results.

## Automatic fallback

On Windows, the tray and the run command leave routing to Windows until two adapters pass IPv4 Internet checks, including one Ethernet adapter. This also applies at the scheduled resume time and on manual start. Wi-Fi alone and Ethernet alone both use normal Windows networking. Keep the tray running. The virtual adapter may disappear while paused.

When a link disappears, the app stops capturing as soon as the next check detects that the requirements are no longer met. Adapter scans normally run every three seconds. ISP failures with a connected cable can take longer to detect. Active transfers may need to reconnect. The app cannot repair a failed ISP or a Windows default route pointing to a dead gateway.

When both connections pass checks for three seconds, merging starts automatically outside quiet hours unless manually paused. Auto-Pause is always on. Choose Pause Automatic Start to stay paused while waiting. Choose Start Merging to allow automatic starts again.

To test outside quiet hours, open a site on Wi-Fi alone, then Ethernet alone. Connect both and check the tray for merging. Disconnect one and open a fresh site after the next scan. No quit or relaunch should be needed.

## Password and controls

The everyday password is for installation, manual launch, pause, resume, settings and Quit. An in-place upgrade keeps any changed everyday password. The separate change-only password opens Change Password and cannot authorize ordinary controls. Right-click the tray icon, select Change Password, enter the change-only password, and enter the new everyday password twice. Use a unique password between 8 and 128 characters. Do not use the change-only password as your everyday password.

The scheduled launch and automatic schedule transitions do not require a password. Windows administrators retain control over processes, settings, tasks and removal. A full uninstall clears the saved schedule and everyday password change. Keep the archive private. Both initial passwords are represented by salted PBKDF2 verifiers. The change-only credential is fixed in this build.

## Reopening after Quit

Use the desktop or Start menu shortcut. Approve the Windows elevation request and then enter the everyday app password in the separate Ammar-net prompt. Look in the hidden icons by the clock. During a timed pause the icon is still available and the virtual adapter may be absent. If an earlier instance is closing, the app retries for up to eight seconds. If no tray icon appears, check Check-Startup.cmd and Protection history before considering a reinstall.

## Custom Schedule

Right-click the tray icon and choose Custom Schedule. Enter your password. Times use the Windows local clock and 24-hour HH:MM format. The default pause is 18:00 to 01:00 every day. Earlier resume times mean the following day. For example, a Friday pause from 20:30 to 02:00 continues until Saturday 02:00 even with Saturday unchecked. Each checkbox controls pauses beginning on that day. Stop and resume must differ.

Use Copy Monday times to all days to copy times without changing day checkboxes. Clear Enable weekly schedule to disable all timed pauses. Click Save to apply changes immediately and keep them across restarts. Saving cancels any temporary override.

Ignore Schedule for 1 Hour enables automatic merging for an hour even during a quiet period. It clears a manual pause, but still requires two working connections including Ethernet. Cancel Schedule Override restores normal scheduling. The override ends on restart or manual pause.

The tray stays open. A pause releases routing to Windows, which may use Wi-Fi. The schedule checks the current time at startup and after sleep. A manual pause takes precedence. Active transfers may reconnect when the schedule changes.

## Routing while merging is active

Recognized browser connections, including uploads and downloads, use physical Ethernet. The app checks the TCP and UDP tables, retries late lookups, handles IPv4-mapped sockets and checks parent applications for selected browser helpers. If Windows cannot identify an owner after retries, that traffic uses Ethernet and appears as unresolved. A renamed portable browser that Windows has not registered can still be treated as a desktop application. Where several Ethernet adapters qualify, the healthiest tier is selected first, then lowest interface index. If Ethernet fails, browser traffic may pause until the next health check releases routing to Windows.

IDM, PowerShell and other identified desktop apps use the v1.0.0 scheduler again. It assigns each new connection according to the number of busy connections and each eligible adapter's measured throughput. It treats upload and download bytes together. Either adapter can receive the first connection. The per-program Ethernet preference and 35% boost from v1.6.2 have been removed. Health checks, game mode, phone standby and manual limits still apply.

Each connection stays on one adapter. Multiple parallel desktop uploads can share links if the app opens independent connections and the service accepts multiple public IPs. A single connection, including one carrying many requests, cannot combine speeds. Multiple adapters on the same internet line still share that line's capacity.

## Check your laptop

Wait for Merging before starting a fresh multi-connection download. For an ongoing job, let the current file finish first. Run Diagnostics/Check-Merge.exe during the new transfer. After 12 seconds, compare the PowerShell or downloader rows on both adapters. Windows RX includes traffic outside the tunnel. Tunnel RX counts traffic handled by Ammar-net. The read-only diagnostic runs locally and is unsigned.

During active hours, open a new site and start an IDM download with several segments. Run Check-Routing.cmd and press R after 10 seconds. Compare Down MiB and Up MiB for each program and adapter. Look for chrome.exe on Ethernet and increasing IDMan.exe download totals on Ethernet and Wi-Fi. For uploads, start several files together in a desktop sync app and compare Up MiB on each adapter. Check for a third adapter with three or more parallel connections. The flow column counts successful TCP connections and opened UDP sockets. The counters cover captured traffic only and reset on restart or adapter removal. The local status file stores application names and totals, with no destination URLs in these counters.

Automated tests cover Windows table parsing with sample data, browser helpers, adapter choice, byte accounting, and the schedule. Live Windows installation and ISP performance require a Windows machine. The source is based on Ammar-net 1.7.0 and the upstream net-merge project. See LICENSE and THIRD-PARTY-NOTICES.md.

## Application Screenshots



!\[Ammar-net Screenshot 1](Screenshots/main.png)



!\[Ammar-net Screenshot 2](Screenshots/network.png)



!\[Ammar-net Screenshot 3](Screenshots/speed.png)

## 

## Video Demonstration



\[Watch Ammar-net Working Demo](Demo/ammar-net-demo.mp4)

