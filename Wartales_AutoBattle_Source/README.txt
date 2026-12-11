WARTALES - TACTICAL AUTO-BATTLE
V1.0 PUBLIC BETA CANDIDATE | Windows x64

DESCRIPTION
Use Wartales' native AI to automate battles, including infantry and cavalry.
The launcher modifies a verified local copy of hlboot.dat. No full game binary,
trainer, runtime injection, network download, or separate dependency is included.

INSTALL
1. Extract the release ZIP (or run the standalone EXE). Close Wartales.
2. Open Wartales_AutoBattle_Launcher.exe. Steam detection may find your install.
   Otherwise click Browse and select the folder containing hlboot.dat.
3. Click Check version. The launcher accepts only the exact original game binary
   used to develop V0.7 or recognized earlier auto-battle builds with a verified
   original backup. A SHA-256 check protects against unknown versions/mods.
4. Select options and click Install / update. The launcher creates and verifies
   hlboot.dat.autobattle-original beside the game file. Never delete this backup.
5. Click Launch Wartales (opens the registered Steam installation) or launch
   from Steam. Manual combat is the default for every new game session.
6. Before entering battle, press F8 to toggle, F9 for manual, or F10 for auto.
   In-game notifications report the selected mode. Changes apply to future
   battles only. They do not switch an active battle's controller.

OPTIONS
Friendly-fire damage immunity (on by default): uses the V0.5 shared damage
protection for same-side player-affiliated units. Turn off to restore original
friendly-fire damage processing. Friendly-fire relationship protection stays on
in all variants. Separate status effects, knockback, and environmental damage
may still occur. AI continues trying to avoid friendly fire regardless.

Autonomous summoned reinforcements (off by default, experimental): allows the
AI to summon Sir Bircelak and attempts to automate player-owned reinforcements.
The standard mode prevents AI use of the summon. In manual mode, normal control
of spawned units should be restored. This option needs further gameplay tests.

OTHER FEATURES
V0.7 AI-control logic, dismount prevention, allied tactical reasoning,
friendly-fire avoidance and relationship protections remain installed in both
manual and auto modes. Manual mode restores direct control, not every vanilla
rule. To return entirely to vanilla, use Restore original.

UNINSTALL / RESTORE
Close Wartales and click Restore original. The original checksum is verified
before and after restoration. Backup is retained. To remove the launcher, delete
the EXE. No saves are edited. You can also use Steam Verify integrity of game
files to restore the current official game build.

COMPATIBILITY
Supports the exact original hlboot.dat provided during the V0.7 development
session, not every copy of Wartales or every DLC/update. The original SHA-256 is
listed below. It will refuse unknown game builds, other mods that change
hlboot.dat, and mismatched backups. If a patch updates the game, do not rename
an older backup over the new version. Wait for a compatible launcher update.
Other mods changing hlboot.dat are not supported. Compatibility with data.cdb
mods, multiplayer, non-Steam editions and scripted encounters is not verified.
Use single-player and a backed-up save while testing. The launcher does not
modify any save files, but in-game battle consequences can persist in saves.

TEST STATUS
All four option combinations reconstructed from the original file and verified
against their expected SHA-256. All four passed complete HashLink structural
parsing (62,548 functions). Installer tests passed on Linux using copies of the
actual game file: install, all option combinations, repeated install, restore,
backup integrity, legacy upgrade, and rejection of unknown files or missing
backups. The Windows x64 GUI executable was cross-compiled successfully but
has not been run on Windows in this environment. The revised default-manual
logic and optional friendly-fire variant have not yet been tested in-game.
This is a beta candidate, not a fully validated public release. The EXE is
unsigned; Windows may display an unknown-publisher warning. Source is provided
for review and independent compilation. Do not disable security software.

CREDITS / DISCLOSURE
Concept, gameplay requirements and iterative in-game testing: mod creator. Wartales and its game code belong to their respective owners.
Not affiliated with Shiro Games or Nexus Mods. Review current platform rules
and game terms before publishing. The package includes only patch instructions
and installer code, not the full game binary.

BUILD FROM SOURCE
Requires Go 1.23 or newer. From the source directory, in PowerShell:
  $env:GOOS='windows'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'
  go build -trimpath -ldflags '-s -w -H=windowsgui' -o Wartales_AutoBattle_Launcher.exe .
The embedded patches.json contains the supported original hash, four patch
variants and recognized development-build hashes. No network dependencies.
To run core tests on Linux with your own clean file and previous V0.7 file:
  WARTALES_ORIGINAL=/path/to/clean/hlboot.dat WARTALES_LEGACY=/path/to/v07/hlboot.dat go test -v

SUPPORTED ORIGINAL SHA-256:
6316fe3d03b938dd75b8e05f235862bc198ee9dba030806143f1eb6073a4a7be
