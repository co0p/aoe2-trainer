# Platform-specific Installation Paths

The installer can auto-detect your game and profile paths. If auto-detection fails, use the `-game` and `-user` flags to provide them manually.

## macOS

**Game install path:**
```
~/Library/Application Support/Steam/steamapps/common/AoE2DE/AgeOfEmpires2Data
```

**Profile path** (replace `<steam-id>` with your numeric Steam ID):
```
~/Library/Application Support/Feral Interactive/Age Of Empires II/VFS/User/Games/Age of Empires 2 DE/<steam-id>
```

**Example:**
```sh
./aoe2-trainer install \
  -game "$HOME/Library/Application Support/Steam/steamapps/common/AoE2DE/AgeOfEmpires2Data" \
  -user "$HOME/Library/Application Support/Feral Interactive/Age Of Empires II/VFS/User/Games/Age of Empires 2 DE/76561198062944622"
```

## Windows

**Game install path** (typical location):
```
C:\Program Files (x86)\Steam\steamapps\common\AoE2DE\AgeOfEmpires2Data
```

**Profile path** (replace `<steam-id>` with your numeric Steam ID):
```
%APPDATA%\Feral Interactive\Age Of Empires II\VFS\User\Games\Age of Empires 2 DE\<steam-id>
```

Expand `%APPDATA%` to `C:\Users\<username>\AppData\Roaming`.

**Example:**
```cmd
aoe2-trainer.exe install ^
  -game "C:\Program Files (x86)\Steam\steamapps\common\AoE2DE\AgeOfEmpires2Data" ^
  -user "C:\Users\<username>\AppData\Roaming\Feral Interactive\Age Of Empires II\VFS\User\Games\Age of Empires 2 DE\76561198062944622"
```

## Linux

**Game install path** (typical location):
```
~/.steam/debian-installation/steamapps/common/AoE2DE/AgeOfEmpires2Data
```

Or check your Steam library location if you use a custom path.

**Profile path** (replace `<steam-id>` with your numeric Steam ID):
```
~/.local/share/feral-interactive/Age Of Empires II/VFS/User/Games/Age of Empires 2 DE/<steam-id>
```

**Example:**
```sh
./aoe2-trainer install \
  -game ~/.steam/debian-installation/steamapps/common/AoE2DE/AgeOfEmpires2Data \
  -user ~/.local/share/feral-interactive/Age Of Empires II/VFS/User/Games/Age of Empires 2 DE/76561198062944622
```

## Finding Your Steam ID

Your Steam ID appears in the profile folder name. Look at the folder path:
- **macOS/Linux:** `~/Library/Application Support/Feral Interactive/Age Of Empires II/VFS/User/Games/Age of Empires 2 DE/`
- **Windows:** `%APPDATA%\Feral Interactive\Age Of Empires II\VFS\User\Games\Age of Empires 2 DE\`

The numeric folder inside is your Steam ID (usually 17 digits starting with `765611980`).

Alternatively, visit [steamid.io](https://steamid.io) and search for your username.
