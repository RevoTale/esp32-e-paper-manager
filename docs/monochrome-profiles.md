# Monochrome profiles for the Waveshare ESP32 Driver Board Rev3

The [shared panel catalog](../internal/panelcatalog/catalog.def) records the
stable profile IDs, native frame dimensions, number of EPS2 full-frame passes
and minimum full-refresh intervals. The firmware uses the selected profile for
all display writes. Identify the model and revision on the panel label. Panel
size alone cannot identify the controller, waveform or RAM layout. Vendor
product pages sometimes list dimensions in landscape while the C driver
expects the portrait order.

## Panel and source matrix

All rows have a full-frame implementation. Profile 1 can also advertise the
existing region refresh for the tested 7.5 V2 panel. The remaining rows send
full updates. The [board support table](https://www.waveshare.com/product/e-paper-esp32-driver-board.htm)
and [board demo index](https://docs.waveshare.net/E-Paper_ESP32_Driver_Board/)
establish the principal families. Individual manuals and pinned examples
distinguish the revisions.

| Profile IDs | Panel | Native geometry | Driver source |
|---|---|---|---|
| 2–3 | 1.54 V1, V2 | 200×200 | `EPD_1in54.c`, `EPD_1in54_V2.c` |
| 4–7 | 2.13 V1, V2, V3, V4 | 122×250 | `EPD_2in13.c`, `EPD_2in13_V2.c`, `EPD_2in13_V3.c`, `EPD_2in13_V4.c` |
| 8 | 2.13 D | 104×212 | `EPD_2in13d.c` |
| 9 | 2.66 | 152×296 | `EPD_2in66.c` |
| 10–11 | 2.7 V1, V2 | 176×264 | `EPD_2in7.c`, `EPD_2in7_V2.c` |
| 12–14 | 2.9 V1, V2, V3 | 128×296 | `EPD_2in9.c`, `EPD_2in9_V2.c`, `EPD_2in9_V3.c` |
| 15 | 2.9 D | 128×296 | `EPD_2in9d.c` |
| 25 | 3.52 monochrome | 240×360 | `EPD_3in52.c` and `EPD_3in52_test.c` GC |
| 16 | 3.7 | 280×480 | `EPD_3in7.c` global GC, same black-and-white pixels in both RAM planes |
| 17–18 | 4.2 V1, V2 | 400×300 | Arduino `epd4in2.cpp` full display and `EPD_4in2_V2.c` |
| 19 | 4.26 | 800×480 | `EPD_4in26.c` |
| 20–21 | 5.83 V1, V2 | 600×448, 648×480 | `EPD_5in83.c`, `EPD_5in83_V2.c` |
| 22 | 7.5 V1 | 640×384 | `EPD_7in5.c` |
| 23, 27 | 7.5 V2 and optical 7.5 G V2 before September 2023 | 800×480 | `EPD_7in5_V2_old.c` |
| 1, 26 | Current 7.5 V2 and optical 7.5 G V2 | 800×480 | Pinned 7.5 V2 lifecycle |
| 24 | 13.3 K monochrome | 960×680 | `EPD_13in3k.c` |

Sources use the [pinned Waveshare C driver directory](https://github.com/waveshareteam/e-Paper/tree/d28b3c4cfc78eef1c6cd6e6e3013654e449d2864/RaspberryPi_JetsonNano/c/lib/e-Paper),
[3.52 demo](https://github.com/waveshareteam/e-Paper/blob/d28b3c4cfc78eef1c6cd6e6e3013654e449d2864/RaspberryPi_JetsonNano/c/examples/EPD_3in52_test.c),
[4.2 V1 Arduino full example](https://github.com/waveshareteam/e-Paper/blob/d28b3c4cfc78eef1c6cd6e6e3013654e449d2864/Arduino/epd4in2/epd4in2.cpp),
and the [pinned 7.5 V2 lifecycle](https://github.com/waveshareteam/Pico_ePaper_Code/blob/c9bcd84db5adf5f085353649a8a5c31492bc5fb8/c/lib/e-Paper/EPD_7in5_V2.c).
See the [Waveshare notice](../firmware/esp32/WAVESHARE-NOTICE).

The [3.52 raw-panel page](https://www.waveshare.com/3.52inch-e-paper.htm)
and [7.5 G raw-panel page](https://www.waveshare.com/product/displays/7.5inch-e-paper-g.htm)
also recommend the ESP32 Driver Board. Waveshare lists the old and current
V2 programs in both the [7.5 manual](https://www.waveshare.com/wiki/7.5inch_e-Paper_HAT_Manual)
and [7.5 G manual](https://docs.waveshare.net/7.5inch_e-Paper_G/).
Waveshare documents V3-to-V4 compatibility for [2.13](https://www.waveshare.com/wiki/2.13inch_e-Paper_HAT_Manual)
and V2-to-V3 compatibility for [2.9](https://www.waveshare.com/wiki/2.9inch_e-Paper_Module_Manual).
The receiver uses each revision’s matching C sequence where the vendor supplies
one. The discontinued 880×528 7.5 HD is a different panel. A
[predecessor board schematic](https://files.waveshare.com/upload/8/80/E-Paper_ESP32_Driver_Board_Schematic.pdf)
names it. The current board guide and Rev3 schematic omit it, and its
[reference circuit](https://files.waveshare.com/upload/2/27/7inch_HD_e-Paper_Specification.pdf)
uses a 47 µH inductor whereas Rev3 calls out 10 µH. Its Rev3 electrical
compatibility remains unverified, so setup has no profile for it.

## Selector and qualification

Use the [Rev3 schematic](https://files.waveshare.com/wiki/E-Paper-ESP32-Driver-Board/E-Paper_ESP32_Driver_Board_V3.pdf)
and the [current manufacturer selector instructions](https://docs.waveshare.net/E-Paper_ESP32_Driver_Board/Instructions-For-Use/).
The Rev3 schematic identifies selector A with ON and selector B with OFF.
The guide calls these the 0.47 Ω and 3 Ω settings. The same board schematic
labels its fitted resistors 0.47 Ω and 2.2 Ω, so treat the documentation's
3 Ω wording as the nominal selector name. The older English board guide
assigns families differently. Check the exact panel reference circuit where
the guide groups multiple revisions.

The non-color [3.52 reference circuit](https://files.waveshare.com/wiki/3.52inch%20e-Paper%20HAT/3.52inch%20e-Paper%20V1.1.pdf#page=19),
[4.26 reference circuit](https://files.waveshare.com/wiki/4.26inch-e-Paper-HAT/4.26inch_e-Paper_User_Manual.pdf#page=14)
and [13.3 K datasheet](https://files.waveshare.com/wiki/13.3inch-e-Paper-HAT-%28K%29/13.3-inch-e-Paper-%28K%29-user-manual.pdf)
specify the nominal 3 Ω RESE selection. Keep the board model, panel label and
actual selector position with any hardware test result.

The receiver currently enforces 180 seconds between full updates for all
listed profiles, even for an urgent authenticated request. This matches the
[7.5](https://www.waveshare.com/wiki/7.5inch_e-Paper_HAT_Manual),
[3.52](https://www.waveshare.com/wiki/3.52inch_e-Paper_HAT_Manual),
[4.26](https://www.waveshare.com/wiki/4.26inch_e-Paper_HAT_Manual)
and [13.3 K](https://www.waveshare.com/wiki/13.3inch_e-Paper_HAT_%28K%29_Manual)
minimum interval recommendations. The catalog uses the same conservative
project floor where the exact revision lacks a published number. Waveform
duration is separate. The 7.5 V2 region mode has a 1 s minimum, 5 consecutive
updates and 12,000 packed bytes per plane. These limits come from the project’s tested operating envelope. The receiver shares the budgets
across USB, Wi-Fi and locally initiated display work.

The native tests verify the selected geometry and wire passes, bounded SPI
transactions, pixel conversions, cooldown and fault paths. The biggest RAM
plane is 81,600 bytes on the 13.3 K. The host streams it with 32-bit offsets
while the ESP32 uses 64 bytes of staging scratch to write controller RAM.
Only an exact-board test can qualify visible pixels, border orientation, BUSY
timing and sleep, interrupted refresh, power and lifetime. The project's
[7.5 V2 hardware record](partial-candidate-20261001.md) is the visible evidence
available for this board. The other profiles still require hardware
qualification.
