# 018. Support monochrome panels and refresh on change

Product requirements accepted 2026-12-11 for one update covering the manager,
setup tool and ESP32 firmware. The implementation and its qualification boundaries are recorded below.

## One firmware for the ESP32 Driver Board Rev3

Keep multi-panel support in the same update as the smaller manager image and
refresh-on-change policy. The release target is **every black-and-white
Waveshare SPI panel model and revision compatible with the ESP32 Driver Board
Rev3**, in one firmware image. During setup the operator selects the model and
revision from the panel label. The receiver uses the corresponding driver and
reports its resolution and supported refresh modes to the manager. The panel's
timing limits apply on the receiver.

On 2026-12-11 the board's published support table listed 11 monochrome entries
at 1.54, 2.13, 2.66, 2.7, 2.9, 3.7, 4.2, 4.26, 5.83, 7.5 and 13.3 inches (K).
That table groups panel revisions together. The board demo list also names
variants such as the 2.13-inch (D) and 2.9-inch (D). Use both lists and the
individual panel manuals to identify each compatible revision, its driver,
its refresh modes and the evidence for those modes. [Board support table](https://www.waveshare.com/e-paper-esp32-driver-board.htm)
and [board demo list](https://docs.waveshare.net/E-Paper_ESP32_Driver_Board/).

Profiles can share driver code where Waveshare documents compatible behavior.
For example, Waveshare documents the 2.13-inch V4 as compatible with the V3
program and provides a separate V4 fast-refresh example. The current profile
implements the full waveform. The 27-profile ESP32 application occupies
941,280 bytes of the 4,063,232-byte [application partition](../firmware/esp32/partitions.csv).
[2.13-inch manual](https://www.waveshare.com/wiki/2.13inch_e-Paper_HAT_Manual).

Waveshare demonstrates that a single board program can select among drivers
at runtime. In its `Loader_esp32wf` example, `srvr.h` reads the selected model.
The loader calls its initialization and display routines through the driver
table in `epd.h`. Entries include the monochrome **2.13-inch V3**, **2.9-inch V2** and
**7.5-inch V2**. These are examples of documented compatibility. The model
selector also contains colour variants outside this update's scope.
[Waveshare board guide](https://docs.waveshare.net/E-Paper_ESP32_Driver_Board/Arduino/)
and [example source archive](https://files.waveshare.com/upload/5/50/E-Paper_ESP32_Driver_Board_Code.7z)
(reviewed 2026-12-11, SHA-256 `d4764983b1e8b1ef8e219d6de0aea3be85c54409e768b0e6f5026e044b48a1f9`).

Changing models can also require a different setting on the board's physical
display selector. Setup guidance must match both the Rev3 board and the exact
panel. The A/B labels in the English board guide differ from those in the
Rev3 schematic and the current Chinese instructions. [English board guide](https://www.waveshare.com/wiki/E-Paper_ESP32_Driver_Board),
[Rev3 schematic](https://files.waveshare.com/wiki/E-Paper-ESP32-Driver-Board/E-Paper_ESP32_Driver_Board_V3.pdf)
and [Waveshare selector table](https://docs.waveshare.net/E-Paper_ESP32_Driver_Board/Instructions-For-Use/).

The [profile matrix](../docs/monochrome-profiles.md) maps setup choices to exact
drivers, compatible revisions, manufacturer references and hardware evidence.
The operator can change the stored profile over USB using setup option 3.
Only the original 7.5 V2 has project evidence of visible output on Rev3.

## Idle display and connection recovery

With a healthy connection and identical dashboard pixels, the display must
stay still indefinitely, including the timestamp in the bottom corner. A
repeated submission or a day passing must not cause a physical refresh.
When content changes, begin updating as soon as the panel is ready and its
profile allows. A profile may require a full cycle when applying a real change
after a series of partial updates. The chosen idle policy departs from the
[7.5-inch manual’s recommendation to refresh at least daily](https://www.waveshare.com/wiki/7.5inch_e-Paper_HAT_Manual).

An authenticated check of the manager connection must leave the panel idle.
When the receiver determines that the connection has failed, it can indicate
the outage locally, preferably in the bottom status area. Repeated reconnect
attempts during the same outage leave the display still. On reconnection,
reconcile the full current dashboard once. Redraw it if the pixels differ or
the last physical result is unknown. If the dashboard still matches, clear
the connection indicator using the mode supported by the panel. Changing the
indicator must not advance the time of the last confirmed dashboard update.
After a dashboard has been displayed, a full-refresh-only panel redraws the
last dashboard once with an offline label. The receiver therefore needs the
last confirmed pixels as well as its content identity. Before the first
dashboard, the [setup diagnostic card](017-device-status-and-revocation.md)
can still show connection progress.

The manager image carries the firmware and verified release checksums. It
downloads each platform's generic USB kit on first use and reuses its verified
cache offline. The receiver retains the dashboard and its confirmed protocol
identity in RAM. Restarting the board loses that evidence and requires a full
baseline. The retained bitmap costs 48,000 bytes for 800×480 and 81,600 bytes
for 960×680, separate from Wi-Fi and TLS memory.

The former default was ten minutes. The reported five-minute flashes in HomeLab
have no independent deployment trace. The new default disables periodic
refresh; see the [refresh contract](../docs/screen-maintenance.md).
