# Animation temperature refresh

The LINK Hub driver renders animation frames incrementally, using a telemetry
sample refreshed on the ordinary one-second LCD cadence. A long GIF no longer
holds the same readings until its entire loop completes. Source sensor polling
(e.g. the cooler's own temperature updates) remains unchanged.

Frame order and delay continue independently, including the last frame's delay;
updating readings does not restart the animation. Frames own their composition
buffers so live text never changes a cached background. CPU/GPU sensor getters
are rate-limited to the sampling cadence, not called for every animation frame.

The existing batch renderer remains available for other device drivers; this
incremental playback integration currently applies to LINK Hub animation mode.
No route, LCD setting, sensor assignment, font, color or layout change is needed.

Tests use distinct backgrounds, a real bundled font, changed sensor values,
frame wrap and a fake clock over an eight-second loop. They verify overlay
refresh, phase/timing preservation, cache immutability, bounded sampling and
legacy batch equivalence. Hardware playback/refresh remains a separate check.

## Real-time frame pacing

LINK Hub Animation and Image playback share one frame scheduler
(`src/devices/lsh/lcd_pacing.go`). Each frame is due at a fixed point on a
continuing schedule measured from a monotonic clock. Render and USB transfer
time therefore come out of a frame's display time instead of being added to it,
and GIFs play at their authored speed.

- **Panel rate cap.** The TITAN RX LCD panel is specified at 30 FPS, so frames
  are never started more than once every 1/30 s. A GIF authored faster than
  that, or a transfer slower than the GIF, plays in real time by showing the
  frame current at each send and skipping the rest, rather than slowing down.
- **Zero delays.** A frame delay of 0 means "as fast as the display allows":
  every such frame is shown, one per panel frame.
- **No seams.** Playback continues across the one-second LCD tick and the GIF
  loop point, so loops shorter than one second no longer pause. A changed
  background or timing restarts the schedule; leaving the mode stops it.

Fake-clock tests cover authored speed under transfer cost (including the
160 × 50 ms Midnight Aurora loop), the 30 FPS cap with real-time skipping,
transfer slower than the GIF, short-loop seams, mixed and final-frame delays,
zero delays, and stop handling. The actual per-frame USB transfer time on
hardware is still to be measured.
