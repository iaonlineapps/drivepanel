# What's new in DrivePanel (web and server)

<!-- Newest version on top. Same versions and order as NOVEDADES.md (Spanish). -->

## 1.0.35

- **More realistic disk estimate:** backups that are cleaned up automatically no longer count when working out how many days are left, because each new one replaces an old one.

## 1.0.34

- **Keep only the latest backups:** if a folder gets a dated backup every night, DrivePanel can keep just the latest ones (for example, 7) and delete the old ones by itself, so they don't fill the disk. It's in the folder's menu (⋮), under “Clean up old backups”. Unless you turn it on, nothing is deleted.
- **Fixed on mobile:** selecting something made the page wider and some dialogs were cut off.

## 1.0.33

- **The activity panel opens instantly**, even with hundreds of thousands of files. Every time you opened it, the server used to go through the whole disk, which could take over half a minute. Now it shows the latest count and updates it by itself.
- **Largest folders:** the panel tells you which folders take up the space. Click one to open it.
- **When the disk will be full:** administrators see how much comes in per day and how many days are left at that rate.
- The storage figures in the menu and in Users no longer make you wait either.

## 1.0.32

- **See any image:** WebP, AVIF, HEIC (iPhone), TIFF, SVG, JPEG XL, Photoshop PSD, icons and RAW camera photos now show a preview and open full size. Some of them used to show just an icon.
- **The file name doesn't matter:** many images downloaded from the internet say .webp but are something else inside, or have no extension. DrivePanel looks at the content and shows them anyway.
- **PDFs show their first page** in the grid, so you can recognise them without opening them.
- **PDFs open in DrivePanel's own viewer** (zoom, print, write and sign) instead of the browser's, which stayed blank on some devices. The same goes for Word, Excel and other documents.

## 1.0.31

- **Even faster downloads away from home:** the browser was squeezing all connections into a single one, and over 5G a single connection is slow. Large files now download over 8 truly separate connections, to get close to your line's maximum.
- If one gets cut off or hangs, it is repeated by itself from where it was.

## 1.0.30

- **Fixed:** fast downloads could get stuck after the first pieces (for example at 1 %). Now, if a connection hangs for more than 15 seconds, it is cut and repeated from where it was.
- The file is saved in order, from start to end, and the panel shows how many connections are downloading at once.

## 1.0.29

- **Much faster downloads away from home:** in Chrome and Edge, large files are downloaded over several connections at once, to make better use of 5G, 4G or Wi-Fi. It asks where to save it first.
- **If the connection drops, it carries on by itself** from where it was, without starting the file again. You can follow it in the downloads panel, with the speed and time left.
- When downloading folders as they are, large files also use several connections.

## 1.0.28

- **No more blank page when opening:** while the server answers you see the logo with “Loading…”. If it takes long it says so, and if there's no connection or the server is restarting you get a notice with a **Try again** button.
- **Opens faster:** signing in no longer waits to add up the space your files use (with many photos it could take quite a few seconds). That number is worked out separately.

## 1.0.27

- **Sort and group files:** new button at the top right, next to grid and list. Sort by name, newest, oldest, recently uploaded or size.
- Group by day (Today, Yesterday…), by month, by year or by type (photos, videos, documents…), showing how many are in each group.
- It works in My Drive, Recent, Shared, Trash and in searches, and it is remembered for next time.

## 1.0.26

- **Windows program 1.0.6, much faster:** if the PC is on the same network as your server (Raspberry Pi, mini PC…), it finds it by itself and uploads directly over the home network, at your network's full speed. Away from home it goes back to uploading over the internet on its own.
- Over the internet it uploads 3 files at once to make better use of the line.
- The program window shows how it is uploading: ⚡ home network or 🌐 internet.

## 1.0.25

- **Windows program 1.0.5:** the program window shows progress like the web: percentage, speed graph, time left and how much has been uploaded.
- If you open a folder that is not in your account (for example, with another user signed in), it now explains why instead of just showing an error.

## 1.0.24

- **Faster sync from the browser:** whatever you put in the folder is uploaded within seconds. Large files upload once they finish copying.
- At the top, next to "Refresh the page", an indicator always shows the status: Synced, Uploading, Copying or "Press to sync".
- If Chrome removes the folder permission after a while in the background, one click in DrivePanel resumes it. Choose "Allow on every visit" so it stops asking.

## 1.0.23

- **Sync from the browser:** you can now see what is uploading in the same panel as normal uploads, with percentage, speed and graph.

## 1.0.22

- **Sync folders without installing anything:** in "Sync folders", with Chrome or Edge on the computer, press "Choose a folder on this computer". Anything new or changed uploads by itself while DrivePanel is open (minimised is fine). No program, so the antivirus has nothing to block.
- The Windows program stays as an option for anyone who wants uploads with the browser closed. Version 1.0.4 now carries its name, version and publisher inside, so antivirus programs mistake it less often.

## 1.0.21

- **Windows program 1.0.3:** the installer now closes the previous version by itself even if it is still open, so the "Error opening file for writing" message no longer appears.

## 1.0.20
- **Settings fixed:** when opening Settings, the browser filled the search box at the top with a
  saved username (for example «admin») and took you out of Settings. That no longer happens.

## 1.0.19
- **DrivePanel for Windows with a normal installer:** you now download an installer
  («DrivePanel-Windows-Instalador.exe») that puts it on the PC, creates the shortcuts and can be
  removed from Windows Settings → Apps. The program no longer uses PowerShell or copies itself,
  which is what made some antivirus programs (like Bitdefender) mistake it for a virus.

## 1.0.18
- **Sync folders (like MEGA):** in the menu (your photo or «Actions») → «Sync folders». Choose
  folders on your PC, tablet or phone and everything you add or change in them is uploaded to
  DrivePanel automatically. If you delete something, it goes to the DrivePanel trash.
- **On the PC:** new **DrivePanel for Windows** program, downloaded from that same window. It stays
  as an icon next to the clock and starts with Windows.
- **On a tablet or phone:** with the Android app 1.6.10 or newer.
- **Your devices:** that window shows each PC, tablet or phone by name with the folders it syncs.
  Each one saves into its own folder (for example «PC / Living room / Documents»).
- **«Reload the page» button:** at the top, next to the theme button (↻), and first in «Actions».
  If the web or the app gets stuck on an old version, it reloads with the latest from the server.
- **Settings:** changing an admin setting no longer jumps to the top of the page.

## 1.0.17
- **Sync PC folders (like MEGA):** new **DrivePanel for Windows** program. Download it from the
  menu (your photo or the lightning bolt) → «Sync PC folders», choose folders on your computer and
  everything you add or change in them is uploaded to DrivePanel automatically. If you delete
  something on the PC, it goes to the DrivePanel trash. It stays as an icon next to the clock and
  starts with Windows.

## 1.0.16
- **New footer:** in the sidebar, under the version, you now see «Non-profit project, free and ad-free · App made with the help of artificial intelligence (AI) · © 2026 IA Online Apps · Personal, non-commercial use».

## 1.0.15
- **Forgot your username or password?** Every account now has a **recovery code**. It's shown
  once when the account is created (if your account already existed, the next time you sign in).
  You can copy it, send it to yourself on WhatsApp, Telegram or email, or download it as a file.
- If you forget your username or password, tap «Forgot your username or password?» on the sign-in
  screen, enter the code and a new password, and you'll also see your username.
- If you lose it, get a new one from your photo menu → «Recovery code».
- The administrator can still set a new password for anyone.

## 1.0.14
- **What's new notice:** after DrivePanel is updated, the first time you sign in a window shows you
  what has changed. You can read it again any time from your photo menu → "What's new", or by
  tapping the version at the bottom of the side menu.

## 1.0.13
- **Quick account switching:** tap your photo at the top right to see the other accounts signed in
  on this device; tap one to switch to it without typing the password. "Add another account" signs
  in to a new one (that time with its password). When you sign out, the sign-in screen offers the
  remembered accounts, and the ✕ removes one from the device.

## 1.0.12
- **Web shortcut different from the app:** if you install DrivePanel from the browser it is called
  "DrivePanel Web" and has a green globe icon, so you don't mix it up with the app.
- Downloading a folder as it is works in Chrome and Edge even when you open it with `http://` and the IP.

## 1.0.11
- **More documents:** open and edit `.xls`, `.ods` and `.odt` too; and view `.doc`, `.rtf`, `.pptx`,
  `.odp` and Access databases.
- **Search in the folder:** search inside the folder you have open, and "Search everywhere" looks in
  your whole drive.
- **Download folders without .zip:** choose "As it is, with its subfolders" and the files are
  downloaded one by one with their folders.
- After an update, the browser and the app always load the new version of the web.

## 1.0.10
- **Documents inside DrivePanel:** view and edit PDF (and sign them), Word and Excel without
  downloading them. From "Actions" you can create a new Word document or spreadsheet.

## 1.0.9
- **Spanish or English:** choose the language in Settings or on the sign-in screen. The first time
  it uses the browser's language. The Android app follows the same language.

## 1.0.8
- **Disk full warning:** when the disk is filling up a warning appears at the top of the web (and on
  the phone with the app). The percentages are chosen in Settings, and it can also warn you on Telegram.

## 1.0.7
- **Photos:** choose which folders they come from, view them by date or by album, and they load
  little by little so it stays fast even with thousands.

## 1.0.6
- **Watch videos and listen to music without downloading them.** Videos resume where you left off.

## 1.0.5
- **Share on WhatsApp and Telegram** the link to a file or folder, with its preview.

## 1.0.4
- Your photo menu has an entry to go to **Settings**.

## 1.0.3
- **General settings:** machine profile (Raspberry Pi or PC) and panel colour.
- **Upload graph** like the Windows 11 one, with live speed.
- On the phone, when you open a shared link you can choose "Open in the DrivePanel app" or
  "Download here".

## 1.0.2
- When you sign in, the **Activity panel** opens. If you prefer My Drive, change it in your photo
  menu → "Home screen".
