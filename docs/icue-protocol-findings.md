# How iCUE talks to Corsair devices

Findings from watching iCUE 5.52.93 control real devices over USB, collected so
that OpenLinkHub can offer the same features. Work is tracked in
[#34](https://github.com/kodiakdirus/OpenLinkHub/issues/34).

**Devices covered so far:** K100 AIR and Scimitar RGB Elite Wireless over
SLIPSTREAM (lighting, settings and stored profiles), the iCUE LINK System Hub (cooling,
lighting, brightness, Time Warp, stored settings and Device Enumeration), the TITAN LCD
screen, the VOID ELITE Wireless headset, and firmware updates of the Scimitar and the hub.

**How to read this**

- **Confirmed:** the setting was seen changing in iCUE when the command was sent,
  or the value matches one known from elsewhere.
- **Inferred:** fits the traffic, but nothing proves it yet.
- **Unknown:** seen, meaning not known.

Nothing here has been tested by sending it from OpenLinkHub, unless OpenLinkHub
already used it. The sources are iCUE's normal USB traffic, its window, its logs, the
files it downloads, and which servers it contacts. iCUE itself was not decompiled and
its encrypted connections were not opened. Raw recordings are not published, because they can contain typed
input and Corsair's firmware.

Numbers are little-endian unless stated. Bytes are hexadecimal.

## Commands

iCUE's log calls the protocol "bragi". A report starts with the target, then the
command. Behind a SLIPSTREAM receiver the target was `08` for the receiver itself,
`0a` for the Scimitar and `0b` for the K100 AIR. On the cable both used `08`.

| Command | Meaning |
|---|---|
| `01 <property u16> <value>` | set property |
| `02 <property u16>` | get property |
| `05 01 <handle>` | close file |
| `06 <handle> <length u32> <data>` | write |
| `07 <handle> <data>` | continue the write |
| `08`, `09` | read, get size |
| `0a 01`, `0a 02` | start and cancel the Scimitar's surface calibration |
| `0b <file u16>` | create file |
| `0c <file u16>` | delete file |
| `0d <handle> <file u16>` | open file |
| `12` | ping |
| `15` | commit |
| `16` | finish a firmware image |

Reply status: `00` ok, `01` invalid argument, `03` invalid state, `05` property not
supported.

Devices also report on their own. `<device> 01 <property u16> <value>` announces a
changed property, such as the battery. `<device> 02 <bitmap>` shows which keys or
buttons are down; on the K100 AIR the bit number is the key's USB HID code. Here the
Scimitar is `02` and the K100 AIR `03`.

**A second `06` on the same open file adds to the first.** iCUE never put more than
512 bytes in one `06` when writing lighting or profiles.

## Properties

| Property | Meaning | Values | Status |
|---|---|---|---|
| `0x01` | polling rate on the cable | 1 to 7: 125, 250, 500, 1000, 2000, 4000, 8000 Hz; the Scimitar stops at 4 | confirmed |
| `0x02` | brightness | tenths of a percent, 0 to 1000 | confirmed |
| `0x03` | control mode | 1 hardware, 2 software, 3 bootloader, 6 software on the K100 AIR | confirmed |
| `0x06` | lift height | 2 low, 3 medium, 4 high, 6 calibrated | confirmed |
| `0x07` | angle snapping | 0, 1 | confirmed |
| `0x0b` | Power Saving Mode | 0, 1 | confirmed |
| `0x0d` | sleep on or off | 0, 1 | confirmed |
| `0x0e` | sleep time | milliseconds | confirmed |
| `0x0f` | battery | tenths of a percent | confirmed |
| `0x11`, `0x12` | USB vendor and product id | | confirmed |
| `0x13`, `0x14`, `0x15` | application, bootloader and wireless firmware version | | confirmed |
| `0x20` | current DPI | | confirmed |
| `0x37` | sent along with the sleep time | stayed 900000 when sleep was set to 10 minutes | unknown |
| `0x3e` | read before iCUE saves an onboard profile, probably free storage in bytes | 7852032, later 7847936; sometimes 0 | inferred |
| `0x45` | Windows lock | 0, 1 | confirmed |
| `0x4a` | what Windows lock blocks, added together | 1 Windows key, 2 Alt+Tab, 4 Alt+F4, 8 Shift+Tab | confirmed |
| `0x4f`, `0x50`, `0x51` | current DPI stage of onboard profile 1, 2, 3 | always 4 (stage 5) | inferred |
| `0x62`, `0x63`, `0xb1` | K100 AIR profile, brightness and lock status colours, set together | 1 off, 2 on | confirmed as a group |
| `0x6e` | selected onboard profile, counted from 0 | 0, 1, 2 | confirmed |
| `0x78` | K100 AIR PlayStation Mode | 0 off, 4 on | confirmed |
| `0xb0` | Button Response Optimization | 0, 1 | confirmed |
| `0xc4` | K100 AIR automatic brightness | 0, 1 | confirmed |
| `0xc5` | K100 AIR, brightness was changed by hand while automatic brightness is on | 0, 1 | inferred |
| `0xc9` | set to 0 by iCUE just before a new polling rate on the Scimitar | 0 | unknown |
| `0xd7` | Motion Sense Power Saving | 0, 1 | confirmed |

## Scimitar RGB Elite Wireless

### Compared with the `scimitarW` driver

| Feature | iCUE | OpenLinkHub |
|---|---|---|
| Lift height, angle snapping, DPI, button map, light layout | as above and below | matches |
| Motion Sense Power Saving | `0xd7` | missing |
| Power Saving Mode | `0x0b` | missing |
| Sleep off | `0x0d` = 0 | always sends 1, as `cmdOpenSleepWriteEndpoint`; only the time can change |
| Sleep time | `0x0e` | sends it to `0x0e` and also to `0x37` |
| Brightness | sets `0x02` on the mouse | dims the colours in software |
| Device Memory Mode | see below | missing |

Button Response Optimization matches the `scimitarWU` driver.

### Buttons: file `0x0002`

17 bytes: 5 core buttons, then side buttons 1 to 12. `01` means the mouse acts by
itself, `00` means the software handles the press. Assigning a keyboard key, a
macro or a media key all just set `00`; iCUE does the rest on the computer.

### Colours

12 bytes per frame at about 25 frames a second: four reds, four greens, four blues.
The lights are, in order, logo, side buttons, DPI light and profile light.

### Device Memory Mode

Turning it on did not change the control mode, and iCUE kept sending colour frames.
While iCUE runs, it imitates the stored profile.

File `0x000f` (14 bytes) lists the stored profiles:
`13 00 | 05 00 | up to five file numbers`. Each profile is a set of files:

| Starts with | Content | Status |
|---|---|---|
| `1e f1` | the profile: file numbers of its parts, name length u16, name | confirmed |
| `3d d4` | property list: count u16, then property u16 and value u32 each | confirmed |
| `af 0b` | the 17-byte button map | confirmed |
| `69 6c` | lighting layer list, as on the K100 AIR | confirmed |
| `4f ad`, `02 a4` | one effect each: Color Pulse, Rainbow | confirmed |
| `0b b1 02` | unpacked size u32 **big-endian**, then zlib XML: iCUE's own copy | confirmed |
| `0b b1 01` | points to the XML file | inferred |
| `3d ac` | button assignments: which button runs which action file | inferred, same layout as the K100 AIR's `2d 00` |
| `6e 07` | one action, 10 bytes; the mouse's two are type `04`, meaning unknown | partly understood |

Properties seen in the `3d d4` list, besides lift height and angle snapping:

| Property | Meaning |
|---|---|
| `0x18` to `0x1c` | DPI of stages 1 to 5 |
| `0x1d` | sniper DPI |
| `0x1f` | which stages are on, bit 0 = stage 1 (inferred: only stage 5 was on); the top bit was also set, unknown |
| `0x2f` to `0x33` | colours of stages 1 to 5, as B G R |
| `0x34` | sniper colour, as B G R |
| `0x49` | profile light colour, as B G R |
| `0x08` | unknown, was 0 |

Mouse effects end with a light count and the light numbers:
`4f ad 02 03 00 00 00 01 01` is Color Pulse with random colours on one light,
number 1 (side). `02 a4 00 03 00 00 00 01 00` is Rainbow on light 0 (logo).
The byte `03` is the speed; which slider step it stands for is not settled.

iCUE saves a change by deleting the profile's files, writing new ones, and writing
the profile list last. The XML is iCUE's private format and OpenLinkHub should not
copy it. Whether a profile works without it is untested.

## K100 AIR lighting over SLIPSTREAM

### Layers: file `0x0013`

`69 6c | count u16 | count x (08 00 | program file u16)`

The first entry is the top layer. iCUE creates one file per effect (`0x6d69`
upward) and writes one program into each. Four layers worked at once. Every program
has its own key list, so layers can also cover separate zones. OpenLinkHub writes
the same list with a single entry.

### Effects

`effect (2) | mode | speed | direction | 00 | colour count | colours | key count | keys`

Mode is `01` for chosen and `02` for random colours. Speed is `03` slow, `04`
medium, `05` fast. A colour is `opacity B G R`, with `ff` fully solid and `80` about
half. Rain on F1 to F4, for example:
`7e a0 01 04 01 00 02 ff 00 ff 00 ff ff ff ff 04 3d 3b 3c 3a`

| iCUE name | Code | Default bytes after the code | In `k100airW` |
|---|---|---|---|
| Watercolor | `22 00` | `03 04 00 00 01 ff ff ff ff` | yes |
| Color Pulse | `4f ad` | `02 04 00 00 00` | yes |
| Color Shift | `fa a5` | `02 04 00 00 00` | yes |
| Color Wave | `ff 7b` | `02 04 04 00 00` | yes |
| Rain | `7e a0` | `02 04 01 00 00` | yes |
| Rainbow Wave | `4c b9` | `00 04 04 00 00` | yes |
| Spiral Rainbow | `87 ab` | `00 04 06 00 00` | yes |
| Type Lighting | `a2 09` | `02 04 00 00 00` | yes |
| Visor | `c0 90` | `02 04 04 00 00` | yes |
| Static Color | `7e 20` | `01 00 00 00 01`, colour | yes |
| Gradient | `f4 eb` | table | yes, see below |
| Ripple | `ae 0a` | table | **no** |
| Solid | `87 00` | table | **no** |
| Wave | `ea 1f` | table | **no** |

iCUE offers no direction for Visor and always sends `04`. Whether the keyboard
accepts another direction is unknown.

### Table effects

A header, then an entry count (128), then the entries as `opacity B G R`, then the
key count and keys. Field widths are inferred.

| Effect | Header before the entry count |
|---|---|
| Gradient | `f4 eb 01`, time u16, `00 00 00` |
| Solid | `87 00 01`, time u16, `00 00 00` |
| Ripple | `ae 0a 01`, time u16, field u16 (`0x28`), field u16 (`0x64`, `0x28`), `00 00 00` |
| Wave | `ea 1f 01`, time u16, field u16 (`0x28`, `0x2bc`), field u16 (`0x64`, `0x0a`), `00 00 00 00 00` |

Time is in tenths of a second. The other fields still need names.

### The dark step in OpenLinkHub's gradient

With 128 entries and 117 keys the program is 9 + 512 + 1 + 117 = 639 bytes. iCUE
sends it as two writes of 512 and 127 bytes, splitting inside entry 126.

OpenLinkHub used to fit 125 whole entries in its first write. The remainder of entry 126 was
zero padding plus the `04` that started the second write, which made
`00 00 00 04`: almost black.

**Fix:** the driver now builds the whole program first, then splits it into writes of at
most 512 bytes, each with its own length. A test compares the result with iCUE's recorded
writes. It has not been tested on a keyboard yet. The earlier 523-byte table that left the
keyboard dark (#32) was sent as a single write over 512 bytes, which probably explains it.

## On the cable

Both devices were connected by cable and every setting below was changed in iCUE.

- **Control mode:** the K100 AIR used software mode 2, not 6 as over wireless.
- **Polling rate:** after a change the device disconnects, comes back in about 1 to 2 seconds
  and has to be set up again from the start.
- **K100 AIR lighting:** iCUE sends finished colours, about 25 frames a second, to file `0x22`.
  A frame is 413 bytes: `12 00`, then three bytes for each of 137 lights. The effect programs
  used over wireless were not used. `k100airWU` works the same way.
- **K100 AIR status lights:** file `0x2e`, 42 bytes: `2b 00`, then eight times
  `light, red, green, blue, on`. The last byte is `ff` to replace the colour of the frame and
  `00` to leave it. Windows lock changes light `72` from white to red and `02` to white.
  `k100airWU` does not use this file.
- **Disable:** sets the key to `38` in the key map, like any other assignment. The software then
  ignores the press.
- **Automatic brightness:** on is `0xc4` = 1. Off is `0xc4` = 0 and `0xc5` = 0. `k100airWU` does the
  same. iCUE also sets `0xc5` = 1 right after a manual brightness change, which the driver does not.
- **Stored profiles:** both devices accepted every delete and save. iCUE deletes all files of the
  profile and creates them again on each save. The K100 AIR had refused deletes over wireless.
- **DPI button:** iCUE receives the press and sets the next value with `0x20`.
- **Back to wireless:** after unplugging, iCUE sets the device up again through the receiver.
  The polling rate, lift height and other properties read back over wireless were those set on
  the cable.

### Surface calibration on the Scimitar

1. Send `0a 01`.
2. The mouse reports `03 01 <progress u16>` in tenths of a percent, in steps of 5 %, while it is
   moved in a spiral. Here it took 81 seconds.
3. `03 03 e8 03` means finished.
4. iCUE sets the DPI again and reads the lift height, which is now 6, calibrated.

The mouse does the whole calibration itself. The Scimitar drivers offer "Calibrated" as a lift
height but never send `0a 01`.

**Cancelling:** iCUE starts the calibration when its icon is grabbed. Letting go early shows
"Calibration process was interrupted" and sends `0a 02`, then the DPI again. The mouse accepts
`0a 02` but keeps counting: `03 01` reports went on for at least 40 seconds, up to 80 %, while it
was used normally. iCUE ignores them. The recording ended there, so it is not known whether the
mouse finishes the calibration by itself. Software should ignore progress it did not ask for and
read the lift height again afterwards.

## K100 AIR settings and keys

### Compared with the `k100airW` driver

| Feature | iCUE | OpenLinkHub |
|---|---|---|
| Brightness, sleep time, Windows lock and its options | as in the property table | matches |
| Sleep off | `0x0d` = 0 | always sends 1; only the time can change |
| Status colours on or off | `0x62`, `0x63`, `0xb1` | missing |
| PlayStation Mode | `0x78` | missing |
| Device Memory Mode | see below | missing |

The wireless polling rate was fixed at 1000 Hz in iCUE.

### Key map: file `0x0002`

135 bytes, one per key, in order of USB HID code (Scroll Lock is number 71). `39` is a
normal key, `38` a key the software handles, `31` a key assigned together with Ctrl.
Remapping to a letter, a macro and a media key all set `38`. Some special keys use
`01` or `3f`.

### Device Memory Mode

The layout matches the Scimitar's: the profile list in `0x000f`, a `1e f1` profile file,
the `3d d4` property list, the `69 6c` layer list, the same effect programs as above, and
iCUE's own XML. The K100 AIR holds three profiles. The rest is:

| Starts with | Content |
|---|---|
| `af 0b` | the 135-byte key map; `3b` normal, `3a` remapped |
| `2d 00 00 00` | assignments, 8 bytes each: key, `01 00 00`, action file u16, 2 unknown bytes |
| `6e 07` | one action |

Example, Scroll Lock types A: assignment `47 01 00 00 6b 6d 61 00`, and file `0x6d6b` holds
`6e 07 01 00 00 00 00 00 01 04`. `47` is Scroll Lock and `04` is A.

Property list entries, besides `0x4a`: `0x49` profile colour, `0x5c` brightness colour,
`0x5d` lock on colour, `0x5e` lock off colour, all B G R. `0x9e`, `0x9f` and `0xa1` are
unknown.

### Deleting a stored profile can fail over wireless

iCUE tried 11 times over SLIPSTREAM to delete files of a test profile. The keyboard
refused every time with status `03`, invalid state. iCUE still reported "successfully
deleted", but the profile stayed. After the keyboard was connected by cable, the same
delete worked, and the profile list then showed one profile.

The cause is not proven. The Scimitar accepts the same command over wireless, but it runs
in mode 2 and the K100 AIR in mode 6. The file numbers had also been used for wireless
lighting shortly before.

For OpenLinkHub this means:

- Check the reply to every delete, and read the profile list again before reporting success.
- If the keyboard refuses, say so and suggest the cable.
- Saving still worked after a refused delete, by creating and writing the same files again.

### File numbers are shared

Stored profiles and live wireless effects use the same numbers, from `0x6d60` up. iCUE
takes the first free ones. `k100airW` always uses `0x6d65`, and on the tested keyboard the
default stored profile keeps its lighting in `0x6d65`. No damage was seen, but iCUE
may have repaired the file before it was read. Picking a free number would be
safer, and is needed before OpenLinkHub writes stored profiles.

## iCUE LINK System Hub

Recorded on firmware 4.1.656 with a TITAN 360 LCD, three RX RGB fans and three LX RGB
fans. The hub stayed in software mode and refused nothing. No properties changed: every
setting here is a file write.

| File | Data type | Use | In OpenLinkHub |
|---|---|---|---|
| `0x17` | `25 00` | read speeds: count, then `status, rpm u16` per channel | yes |
| `0x18` | `07 00` | set speeds | yes |
| `0x1f` | `0e 00` | brightness per channel | **no** |
| `0x21` | `10 00` | read temperatures: count, then `status, tenths of a degree u16` | yes |
| `0x22` | `12 00` | colours | yes |
| `0x37` | `35 00` | Time Warp | yes |

iCUE also uses file `0x07` at startup, purpose unknown.

### Cooling: file `0x18`

`07 00 | count | (channel, mode, value u16) x count`

| Mode | Value | Seen with |
|---|---|---|
| `00` | percent | all presets and curves |
| `01` | RPM | a Fixed RPM preset |

- **Confirmed:** the presets and curves used here run on the PC. The hub only receives
  percentages. Moving a curve from the coolant sensor to the CPU sensor changed nothing
  else.
- **Fixed RPM, confirmed:** iCUE sent `0d 01 e8 03` (channel 13, 1000 RPM) once, and the hub held
  the speed itself. Switching between percent and RPM makes the fan dip first:

  | Change on one radiator fan | What it did |
  |---|---|
  | 43 % (822 RPM) to 1000 RPM | fell to 587, reached 990 after about 12 seconds, then stayed at 987 to 998 |
  | 1000 to 2000 RPM | rose to 1620 in 3 seconds, then the test ended |
  | 2000 RPM to 43 % | fell to 415, back at 820 after about 14 seconds |

  The other channels stayed in percent in the same message. OpenLinkHub always sends mode `00`
  and one byte of the value. RPM on the pump was not tried.
- **Load Curve:** offers the load of the processor, graphics card, video engine and graphics
  memory. It was edited while no fan used it, and nothing was sent. The load curve presets
  iCUE saves have the same form as its temperature curves, so they probably run on the PC too.
- **Alerts:** opening the page sent nothing. The saved settings only name actions on the PC: all fans
  to maximum, all lights to one colour, run a file, or shut the PC down, each at its own
  temperature. The default alert shuts the PC down when the coolant reaches 70 °C. No alert was
  added or triggered. OpenLinkHub runs all fans and the pump at 100 % above 57 °C but does not shut
  the PC down.
- Every change resends all channels, normally at most once a second.
- The LX fans stop at 0 %. At 9 to 19 % they all ran at about 405 RPM, so that is
  probably their lowest speed.
- **Unknown:** what the hub does with the fans and pump when the PC stops sending.

Percentages seen with the coolant near 37 °C. These are single points on each curve, not
the curves themselves.

| Preset | Radiator fan | Pump |
|---|---|---|
| Quiet | 14 to 16 | not tried |
| Balanced | 37 to 41 | not tried |
| Extreme | 69 to 72 | not tried |
| TITAN 360 LCD Quiet | about 52 | 52 to 53 |
| TITAN 360 LCD Balanced | 59 to 60 | 69 |
| TITAN 360 LCD Extreme | 87 to 90 | 100 |

LX fans told to run at 0 % idle at about 405 rpm for roughly 40 seconds before they stop.
iCUE also sends them 31 % for the first 8 to 15 seconds after it starts.

### Brightness: file `0x1f`

`0e 00 | 13 | level u16 x 19`, in tenths of a percent, one level per channel. iCUE's
single slider writes the same level to all 19.

- **Confirmed:** at each step iCUE also dims the colours it sends to `0x22`. At 66 % the
  brightest value fell from 255 to 168, at 33 % to 84, and at 0 % to 0. OpenLinkHub
  dims in software too.
- **Unknown:** what the hub itself does with `0x1f`. It may only matter for effects the
  hub runs on its own, such as Time Warp or stored lighting.

### Time Warp: file `0x37`

`35 00 | count | (channel, direction, speed, 00) x count`, then command `15 01`. iCUE
sent direction 1 and speed 1 for on, and zeros for off. Its page only has on and off
switches. The names of these bytes come from OpenLinkHub, which already sends this layout
and offers other directions and speeds.

While Time Warp is on, iCUE keeps sending one fixed colour (`1ecfdf`) for those fans.

### Colours: file `0x22`

- Lighting is calculated on the PC, about 12 full frames a second. Layers never reach
  the hub.
- A frame holds three bytes per LED, by ascending channel: 44 for the TITAN (20 for the
  pump head, then 24 for the LCD ring), 8 per RX RGB fan and 18 per LX RGB fan.
- LEDs 16 to 19 of the pump head stayed dark in every frame, even with both rings set to
  one colour.

### Device Memory Mode: files `0x6d60` to `0x6d66`

What the hub uses on its own. iCUE reads these files at startup and rewrites them on
every save, even when only the lighting changed.

| File | Content |
|---|---|
| `0x6d65` | start of the lighting: `69 6c 01 00 00 f2`, then file number `0x6d66` |
| `0x6d66` | the lighting effect, same format as on the K100 AIR, with channels instead of keys |
| `0x6d60` | start of the cooling: `11 00 00 00 00 00`, then `0x6d61`, `0x6d62`, `0x6d63` |
| `0x6d61` | `03 00`, count, one byte per channel: `00` fixed percent, `02` follows a curve, `05` no fan or pump |
| `0x6d62` | `04 00`, count, u16 per channel: the fixed speed in percent |
| `0x6d63` | `05 00`, count, one curve per channel |
| `0x6d64` | Time Warp, same bytes as file `0x37` |

**Curve format:** `sensor | points | (temperature u16, percent u16) x points`, temperature
in tenths of a degree. A channel without a curve is `00 00`. The sensor was always `02`,
the channel of the coolant sensor. The whole file decodes with no bytes left over.

**Changing a curve or speed,** each step matched to the iCUE window:

| Change on a radiator fan | What changed in the files |
|---|---|
| point at 42 °C from 60 to 70 % and back | that one percent value in `0x6d63` |
| the same point from 42 to 45 °C and back | that one temperature value in `0x6d63` |
| preset with a fixed 45 % | mode `02` to `00` in `0x6d61`, and 45 in `0x6d62` |
| back to the curve preset | mode `00` to `02` only |

- **Confirmed:** every save writes `0x6d66`, `0x6d61`, `0x6d62` and `0x6d63` completely, in
  that order, even when only one value changed. Each file is opened (`0d`), asked for its size
  (`09`), written (`06`) and closed (`05`). The hub accepted every step, and no extra
  "save" command was sent.
- Changing a preset changes the curve of every fan that uses it. The hub stores no presets,
  only a copy of the curve per channel.
- In fixed mode the old curve stays in `0x6d63`, and back in curve mode the old fixed speed
  stays in `0x6d62`. So only the mode decides which one counts.
- iCUE works out speeds between two points as a straight line. Whether the hub does the
  same on its own was not measured.
- A new speed is used at once, before it is saved.
- The sensor could not be changed in Device Memory Mode. Fixed RPM was not tried in that mode.

Static red on all seven devices:
`7e 20 09 00 00 00 01 ff 00 00 ff 07 02 0d 0e 0f 10 11 12`

- **Confirmed:** switching Device Memory Mode on in iCUE does not change the hub's control
  mode. iCUE stays in charge and sends the speeds from the stored curves itself.
- **Confirmed by the device's owner:** the hub follows its stored curves when neither iCUE
  nor OpenLinkHub is sending it speeds. The recordings fit this but do not prove it alone.
- OpenLinkHub also sets hardware mode when it stops, so these files decide what the fans
  do then. It neither reads nor writes them.
- The stored curves can only follow the coolant here. A fan set to follow the GPU in iCUE
  therefore behaves differently once iCUE is closed.

### When iCUE quits or crashes

- **Confirmed, normal quit:** iCUE sets hardware mode (`01 03 00 01`), then sends the
  screen `03 1e 01` and `03 1d 00`.
- **Confirmed, crash:** iCUE was ended from Task Manager and all traffic stopped. When it
  came back 50 seconds later, the hub already reported hardware mode, and nothing had
  told it to change. The hub leaves software mode by itself. The exact delay is unknown.
- After both gaps the pump ran at about 2000 RPM and the radiator fans at about 855 RPM,
  with the coolant unchanged at 37 °C.
- The first speed and temperature reading after a gap repeats the last one from before it.
  Software that reconnects should ignore it.

### Device Enumeration

This button in iCUE makes the hub look for its devices again. All confirmed:

1. iCUE sends `1a 01`. The hub accepts it and restarts everything on its chain, including the
   LCD screen, which also reconnects over USB.
2. iCUE sends `12` once a second. The reply status is `01` while the hub is busy and `00` when it
   has finished, after 10 seconds here.
3. iCUE reads the stored settings and the device list (file `0x36`) again, sets Time Warp and
   writes the stored lighting and curves back. Then it asks for a restart of iCUE.

iCUE reads and sets no speeds while the hub is busy. Right afterwards the pump reported 2892 RPM
and the fans up to 1453, which look like power-on speeds. They were back to normal about
3 seconds after iCUE set them again. The coolant stayed between 37.1 and 37.5 °C on an idle PC.
Whether the pump paused during the 10 seconds is unknown.

## AIO LCD screen

Recorded on a TITAN 360 LCD, screen firmware 0.1.0.21. The screen is its own USB device
(product `0c4e`).

**Pictures.** Everything iCUE shows, including clocks, sensors and GIFs, is drawn on the PC
and sent as 480 x 480 JPEG pictures in 1024 byte packets:

`02 05 | xx | last | packet number u16 | length u16 | up to 1016 bytes of JPEG`

- `last` is 1 on the final packet of a picture. `xx` held leftover bytes from earlier
  commands, so it probably does not matter.
- iCUE's frame rate setting goes from 1 to 30. At 30 it sent about 24 to 30 pictures a
  second, up to 97 kB each.
- With Device Memory Mode on, iCUE sends no pictures. Its preview then shows a built-in
  coolant temperature page.

**Settings** are feature reports. Bytes after the listed ones are leftovers.

| Report | Meaning | In OpenLinkHub |
|---|---|---|
| `03 0b <percent>` | brightness, 0 to 100 | yes |
| `03 0c <0 to 3>` | rotation in quarter turns | yes |
| `03 19 <0, 1>` | sent every 27 seconds, probably keeps the picture on. The value was 0 while a stored picture was selected and 1 with the built-in page (inferred) | yes, with 0 |
| `03 1b <0, 1>` | what the screen shows by itself: 0 is the stored picture, 1 is the built-in page | no |
| `03 1c <checksum u32>` | sent after storing a picture | no |
| `03 1e <0, 1>`, `03 1d 00` | sent when iCUE quits, probably back to the built-in page | yes |
| `03 1d 01`, `03 20 00` | sent when iCUE starts, purpose unknown | no |

Because pictures are drawn on the PC, every iCUE screen type can be built without new
commands. iCUE has: Concentric, Single Bar, Fade Fill, Monitor, Image / GIF, Aperture,
Dynamic Bar, Pattern Fill, Dual Bar, Turbo, Blank, Constructor (up to three sensors over a
picture), YouTube Video, Web URL, air quality, Calendar, Clock Face, FPS, and lists that
rotate through several screens.

**Bug in OpenLinkHub:** the last packet is not marked when a picture is an exact multiple of
1016 bytes. See #38 and #43.

These can be read (feature reports):

| Report | Meaning | Status |
|---|---|---|
| `13` | 1 when the screen is ready. After a restart iCUE asks once a second; it took 12 seconds | inferred |
| `05` | firmware version as text, from byte 6 | confirmed |
| `0f` | checksum of the stored picture, 0 when nothing is stored | confirmed |
| `0b` | free storage in bytes. It fell by 131072 after storing a small picture | inferred |

### Storing a picture on the screen

With Device Memory Mode on, iCUE can store one picture or animation, which the screen then
shows without any software. Recorded with a still picture and with a 22 frame animation.

**The file** is a short header followed by ordinary JPEG pictures:

`width u16 | height u16 | 01 | frame count u16 | delay u16 | size of each JPEG u32 ... | JPEGs`

- Width and height are **big-endian**, 480 x 480. Everything else is little-endian.
- The delay is per frame in milliseconds (inferred): 41 for the animation, 995 for the still picture.
- The purpose of the byte `01` is unknown.

**The upload** uses 1024 byte packets on the same endpoint as normal pictures:

`02 06 | file size u32 | block u16 | 01 00 | last packet of block | last block | length u16 | packet number u16 | up to 1008 bytes`

1. Read report `0f`. If the checksum is already the wanted one, skip to step 5.
2. Read report `0b`.
3. Send block 0, which is one packet with four zero bytes. Then send the file in blocks of 131072
   bytes, numbered from 1. Packet numbers start at 0 in every block.
4. After each block the screen reports `01 00 01 00 00 00 <percent>`. iCUE sends two blocks
   at the start and then one more after each report. Right after the last packet it sends
   `03 1c <checksum>`, the CRC-32 (as in zip files) of the JPEGs only, without the header.
5. Send `03 1b 00` to show the stored picture.

The checksum was recalculated and matched for both files. The animation was 1.8 MB and took
1.2 seconds. Choosing the same animation again sent only steps 1 and 5.

Not known: the size limit, and what the screen does with a damaged or interrupted upload.

## VOID ELITE Wireless

Recorded through its own USB receiver (product `0a55`), firmware 0.08. The headset does not
use the protocol above. Commands are short HID reports on interface 3, and the first byte
is the command.

### Commands to the headset

| Bytes | Meaning | Status | In OpenLinkHub |
|---|---|---|---|
| `c8 01` | software mode, sent when the headset connects | confirmed | yes |
| `c9 64`, `c9 66` | ask for status, ask for firmware versions | confirmed | yes |
| `ca 03 <0, 1>` | microphone unmuted, muted | confirmed | missing, it mutes through the sound system |
| `ca 04 <0, 1>` | voice prompts on, off | confirmed | missing |
| `ca 05 <0, 1>` | sidetone on, off | confirmed | yes |
| `ff 0b 00 ff 04 0e 01 05 01 04 00 <level>` | sidetone level, a feature report | confirmed | yes |
| `cb <count> <register, value> ...` | write to the LED chip, up to 9 pairs | confirmed | yes, colours only |
| `ff 08 00 ff 04 00 01 03 70 07 00 c0` | sent when the auto shut-off time is up, a feature report padded with zeros to 64 bytes | recorded once, effect not confirmed | missing |

The sidetone level is a signed number of decibels: 20 x log10(percent / 100), so 100 % is
`00`, 50 % is `fa` and 0 % is `c0`. OpenLinkHub's table agrees to within one step.

iCUE also sets the microphone's mute and volume with the standard USB audio controls,
which Linux already offers through its sound system.

### Messages from the headset

| Bytes | Meaning | Status |
|---|---|---|
| `64 <buttons> <battery> <link> <charge>` | status | confirmed |
| `66 <receiver u16> <headset u16>` | firmware versions, `00 08` is 0.08 | inferred, both were the same |
| `01 01`, `01 02` | volume wheel up, down | confirmed |

- Buttons: `01` is the button that steps through the equalizer presets, `02` is microphone
  mute and `80` is power.
- Battery is in percent. `80` is added while the microphone arm is up, so `64` is 100 % with
  the arm down and `e4` is 100 % with the arm up. A `01 00` message follows each move, and iCUE
  mutes or unmutes the microphone with the USB audio control. Nothing else is sent to the
  headset. OpenLinkHub already handles this.
- Charge is `05` while charging, by iCUE's log. OpenLinkHub uses the same value.
- On its charging cable the headset is also a USB device of its own, product `0a54`, whether it
  is switched on or not. iCUE sent it no commands. Sound and settings still go through the
  receiver. iCUE does not run the auto shut-off timer while the cable is in.
- Link is `b1` when connected, sometimes `a1`, `33` or `34` while there is no headset, and
  `31` for a second while it switches off.
- A mute press only sends the message. iCUE decides, and answers with `ca 03`, the USB audio
  mute and the red microphone light.

### Lighting

The registers and values match a TI LP5523 LED driver chip (inferred from its public data
sheet, the chip was not looked at).

| Registers | Meaning |
|---|---|
| `1c`, `16`, `17` and `1d`, `18`, `19` | red, green, blue of the left and right logo |
| `1e` | red microphone light, iCUE uses `56` for muted |
| `1a` | status light. iCUE flashes it with `2b` about twice a second |
| `2c`, `26`, `27` and `2d`, `28`, `29` | current of the same six logo lights |
| `01`, `00` | mode and start of the chip's three program engines |
| `4c` to `4e`, `4f`, `50` to `6f` | program start addresses, page and memory |

- **Brightness** is set with the six current registers: `af` is 100 %, falling by about `12`
  per 10 % step to `0f` at 10 %. At 0 % iCUE also stops the engines. OpenLinkHub dims the colours
  instead.
- **Colours:** for a static colour iCUE loads a small program into the chip. The values
  of red, green and blue are at `53`, `5f` and `6b` on page 0. OpenLinkHub writes the colour
  registers directly, which is simpler and needs no program.

### Done on the PC

Nothing was sent to the headset for the equalizer, stereo or 7.1 sound, microphone boost,
or for turning auto shut-off on, off or to 5, 10 and 15 minutes.

### Auto shut-off

iCUE counts the time itself. With 5 minutes set, it sent the `ff 08 00 ...` report above once,
five minutes after its log said the countdown was reset, and the log called that moment
"auto shutdown". Sound playing on the PC cancels the countdown.

What the report does is not proven. The headset stayed connected and sent none of its usual
power-off messages, but the headset used for the test has a fault, so it may not have reacted
as a working one would. iCUE's log also calls the timer type "Beep", so the report could be a
warning sound instead. The last byte, `c0`, may be left over from the sidetone report, where
the same value means 0 %.

### To add to OpenLinkHub

- Voice prompts on and off
- Brightness through the LED chip
- The `01` button
- Auto shut-off, once the command is seen working on a headset without a fault. The driver
  stores a sleep time but never uses it

## Firmware updates

Recorded twice, both times with iCUE reinstalling the version already on the device:
the Scimitar over its cable, and the LINK hub.

### Sequence

| Step | Scimitar | LINK hub |
|---|---|---|
| 1. Hardware mode | `01 03 00 01` | `01 03 00 01` |
| 2. Bootloader, then the device reconnects | `01 03 00 03` | `01 03 00 09` (no reply) |
| 3. Open file `0x0003` | `0d 00 03 00` | `0d 00 03 00` |
| 4. Write the image, one reply per packet | `06 00 <length u32>`, then `07 00` | the same |
| 5. Close | `05 01` | `05 01` |
| 6. Finish, then the device restarts | `16 00 01 03 00 01 01 <checksum u32>` | the same |

- The image is sent exactly as it is in the update file, padded with zeros at the end.
- The checksum is CRC-32/MPEG-2 (polynomial `04C11DB7`, start `FFFFFFFF`, no
  reflection, no final XOR) over the image. It matched on both devices.
- The hub's USB packets are 512 bytes normally but **128 bytes in the bootloader**, so
  read the size again after the reconnect.
- iCUE's log calls mode `9` the "secondary bootloader".
- After the restart iCUE asked the hub for its mode once a second, waited about
  5 seconds more, and only then went back to software mode (`01 03 00 02`).

### Cooling during a hub update

| Time | Event |
|---|---|
| 0 s | hardware mode; iCUE stops sending speeds |
| 5.3 s | bootloader |
| 7.1 to 11.7 s | 255,444 bytes written in 2,061 packets |
| 11.9 s | checksum accepted, restart |
| 22.9 s | software mode again |
| 24.3 s | first new speeds sent |

The first new reading, 1.4 seconds after the hub was back in software mode, was 2212 rpm
for the pump and about 420 rpm for the radiator fans, which had been near 915. The fans
took about 11 seconds to recover, and the pump dipped to 1344 rpm on the way. Coolant
stayed between 37.5 and 37.8 °C on an idle PC. What the pump and fans do **while** the
image is being written is unknown, because nothing reports speeds then.

### Update files

- Everything comes from `https://www3.corsair.com/software/CUE_V5/public/fw/`. iCUE itself
  writes two slashes before `fw`; one works too. No sign-in is needed.
- The index is `<key>.json`, and the ZIPs it names are in the same folder. iCUE asks for each
  index with `HEAD` and then `GET`. iCUE 5.52.93 and 5.54.46 use the same addresses.
- iCUE has a key for each device, such as `LINKSYSTEMHUB` or `K100RGBAIRWIRELESS`, and
  downloads one small JSON index per device at every start and on "Check for Updates".

| Device | Key | Newest firmware listed on 2026-12-23 |
|---|---|---|
| LINK System Hub | `LINKSYSTEMHUB` | 4.1.656, second bootloader 1.2.27 |
| AIO LCD (`0c4e`) | `LcdPump_0c4e` | 0.1.0.21 |
| K100 AIR | `K100RGBAIRWIRELESS` | 5.13.81, radio 5.10.34 |
| Scimitar RGB Elite Wireless | `SCIMITARRGBELITEWIRELESS_v1b1c-p1bdb` | 5.6.28 |
| SLIPSTREAM receiver | `SLIPSTREAMWIRELESS_DONGLE_SS` | 5.4.17 |
| VOID ELITE Wireless | `VOIDELITEWireless_v1b1c-p0a55` | 0.08 |

- The keys follow no single pattern, so a driver needs its own table.
- `integrity` is written as `sha512-` and the hash in Base64.
- `provides` gives the versions to compare with what the device reports. That is enough to
  show "an update is available" without downloading or writing any firmware.
- iCUE's own modules come from `.../public/modules/windows/packages/`. `devices.json` there
  lists 382 devices with USB ids, names and types, but no firmware keys.
- An index entry holds `version`, `release-date`, `source` (a ZIP name), `integrity`
  (SHA-512 of the ZIP) and `provides` (the firmware versions inside). It can also have
  `depends-on` and `requires`. The K100 AIR uses these to install its application
  before its radio firmware. The hub's index also has an entry for older iCUE versions.
- The ZIP is downloaded only when the update starts. It holds the `.bin` image and a JSON
  manifest with the USB vendor and product id, the image type, the version, a SHA-512
  of the image and the protocol version.
- The Scimitar's manifest also has an RSASSA-PSS-SHA256 signature. **The hub's has none.**
  The mouse's signature was not sent over USB, so iCUE probably checks it on the PC
  (inferred).
- A hub ZIP can hold one or two images. When the hub was already stuck in its bootloader,
  iCUE installed a second bootloader first and the application after it. With an
  up-to-date bootloader it sent the application only.

After a hub update iCUE says its "autodetection procedure" is complete and asks for a
restart of iCUE. The hub had listed all its devices again before that. Device Enumeration
in the hub's settings may lead to the same message, but has not been recorded.

### Before anyone writes an installer

**Do not build one from this yet.** Unknown: whether a bootloader checks the model or a
signature, how it reports a bad image, and how to recover from an interrupted transfer.
iCUE did recover this hub once from its bootloader, by the same route.

An installer should at least refuse an image unless the vendor and product id, both
SHA-512 values and any signature match, and refuse a hub update while the PC is busy or
the coolant is warm. Corsair's firmware must not be added to this repository.

## Not recorded yet

- Scimitar: whether a cancelled surface calibration still finishes in the mouse
- LINK hub: Setup Wizard, a Load Curve or an Alert in use, and how long the hub waits before
  taking over
- AIO LCD screen: firmware update, reading a stored picture back
- VOID ELITE Wireless: unplugging the charger while it is switched on, pairing, firmware update, and
  auto shut-off on a headset without a fault
