package lsh

import (
	"testing"
	"time"
)

// fakeLCDClock advances only when playback waits or a send costs time.
type fakeLCDClock struct {
	now    time.Time
	waited time.Duration
}

func (c *fakeLCDClock) Now() time.Time { return c.now }

func (c *fakeLCDClock) Wait(d time.Duration, stop <-chan struct{}) bool {
	select {
	case <-stop:
		return false
	default:
	}
	c.now = c.now.Add(d)
	c.waited += d
	return true
}

type lcdSend struct {
	at    time.Duration
	index int
}

// runPlayback plays passes of one LCD tick each, as the driver does, with
// each send costing cost (render + USB transfer).
func runPlayback(t *testing.T, delays []float64, cost time.Duration, span time.Duration) []lcdSend {
	t.Helper()
	clock := &fakeLCDClock{now: time.Unix(1000, 0)}
	start := clock.now
	var playback lcdPlayback
	playback.reset("test", lcdTimeline(delays))
	var sends []lcdSend
	for clock.now.Sub(start) < span {
		until := clock.now.Add(time.Second)
		ok := playback.play(clock, until, nil, func(index int) bool {
			if clock.now.Sub(start) >= span {
				return false // Count only sends inside the observed span.
			}
			sends = append(sends, lcdSend{at: clock.now.Sub(start), index: index})
			clock.now = clock.now.Add(cost)
			return true
		})
		if !ok {
			t.Fatal("playback stopped without a stop signal")
		}
		if clock.now.Sub(start) < span && clock.now.Before(until) {
			clock.now = until // The driver's next LCD tick starts the next pass.
		}
	}
	return sends
}

func uniformDelays(frames int, ms float64) []float64 {
	delays := make([]float64, frames)
	for i := range delays {
		delays[i] = ms
	}
	return delays
}

// A 20 fps GIF (the accepted 160 x 50 ms Midnight Aurora loop) must play at
// its authored speed: every frame, exactly on its 50 ms boundary, with render
// and transfer time absorbed instead of added.
func TestLCDPlaybackKeepsAuthoredSpeedUnderTransferCost(t *testing.T) {
	sends := runPlayback(t, uniformDelays(160, 50), 20*time.Millisecond, 16*time.Second)
	if len(sends) != 320 {
		t.Fatalf("sent %d frames over two 8 s loops, want 320", len(sends))
	}
	for i, send := range sends {
		if want := time.Duration(i) * 50 * time.Millisecond; send.at != want || send.index != i%160 {
			t.Fatalf("send %d: frame %d at %v, want frame %d at %v", i, send.index, send.at, i%160, want)
		}
	}
}

// A GIF authored faster than the panel (50 fps) is never sent faster than
// 30 fps, and still plays in real time by skipping frames.
func TestLCDPlaybackCapsAtPanelRateAndSkipsToStayOnTime(t *testing.T) {
	sends := runPlayback(t, uniformDelays(50, 20), 5*time.Millisecond, 3*time.Second)
	for i := 1; i < len(sends); i++ {
		if gap := sends[i].at - sends[i-1].at; gap < lcdMinFrameInterval {
			t.Fatalf("frames %d and %d sent %v apart, faster than the panel's %v", i-1, i, gap, lcdMinFrameInterval)
		}
	}
	for i, send := range sends {
		if want := int(send.at/(20*time.Millisecond)) % 50; send.index != want {
			t.Fatalf("send %d at %v showed frame %d, want real-time frame %d", i, send.at, send.index, want)
		}
	}
	if len(sends) < 85 || len(sends) > 91 {
		t.Fatalf("sent %d frames in 3 s, want about 90 (30 fps)", len(sends))
	}
}

// When the device is slower than the GIF, playback skips frames rather than
// slowing down, and never sleeps while behind.
func TestLCDPlaybackSkipsFramesWhenTransferIsSlowerThanTheGIF(t *testing.T) {
	sends := runPlayback(t, uniformDelays(40, 50), 70*time.Millisecond, 4*time.Second)
	for i, send := range sends {
		if want := int(send.at/(50*time.Millisecond)) % 40; send.index != want {
			t.Fatalf("send %d at %v showed frame %d, want real-time frame %d", i, send.at, send.index, want)
		}
		if i > 0 && sends[i].at-sends[i-1].at != 70*time.Millisecond {
			t.Fatalf("idle gap while behind schedule: %v", sends[i].at-sends[i-1].at)
		}
	}
}

// Loops shorter than the one-second LCD tick must not pause at the seam or at
// pass boundaries (formerly a 0.6 s loop idled 400 ms every loop).
func TestLCDPlaybackShortLoopHasNoSeamPause(t *testing.T) {
	sends := runPlayback(t, uniformDelays(6, 100), 10*time.Millisecond, 5*time.Second)
	if len(sends) != 50 {
		t.Fatalf("sent %d frames in 5 s, want 50", len(sends))
	}
	for i, send := range sends {
		if want := time.Duration(i) * 100 * time.Millisecond; send.at != want || send.index != i%6 {
			t.Fatalf("send %d: frame %d at %v, want frame %d at %v", i, send.index, send.at, i%6, want)
		}
	}
}

// Mixed delays, including a long final frame, keep their exact timing.
func TestLCDPlaybackHonorsMixedDelaysIncludingFinalFrame(t *testing.T) {
	sends := runPlayback(t, []float64{40, 120, 60, 500}, 15*time.Millisecond, 1440*time.Millisecond)
	want := []lcdSend{{0, 0}, {40, 1}, {160, 2}, {220, 3}, {720, 0}, {760, 1}, {880, 2}, {940, 3}}
	if len(sends) < len(want) {
		t.Fatalf("sent %d frames, want at least %d", len(sends), len(want))
	}
	for i, w := range want {
		if sends[i].index != w.index || sends[i].at != w.at*time.Millisecond {
			t.Fatalf("send %d: frame %d at %v, want frame %d at %vms", i, sends[i].index, sends[i].at, w.index, w.at)
		}
	}
}

// Zero delays mean "as fast as the panel allows": every frame, at 30 fps.
func TestLCDPlaybackZeroDelayShowsEveryFrameAtPanelRate(t *testing.T) {
	sends := runPlayback(t, uniformDelays(10, 0), 5*time.Millisecond, 2*time.Second)
	for i, send := range sends {
		if send.index != i%10 {
			t.Fatalf("send %d showed frame %d, want %d", i, send.index, i%10)
		}
		if i > 0 && sends[i].at-sends[i-1].at != lcdMinFrameInterval {
			t.Fatalf("zero-delay frames %v apart, want %v", sends[i].at-sends[i-1].at, lcdMinFrameInterval)
		}
	}
}

func TestLCDPlaybackStopsOnSignalAndOnSendRefusal(t *testing.T) {
	clock := &fakeLCDClock{now: time.Unix(1000, 0)}
	var playback lcdPlayback
	playback.reset("test", lcdTimeline(uniformDelays(4, 100)))
	stop := make(chan struct{})
	close(stop)
	sent := 0
	if playback.play(clock, clock.now.Add(time.Second), stop, func(int) bool { sent++; return true }) {
		t.Fatal("closed stop channel did not end playback")
	}
	if sent != 1 {
		t.Fatalf("sent %d frames before observing stop, want 1", sent)
	}
	refused := 0
	if !playback.play(clock, clock.now.Add(time.Second), nil, func(int) bool { refused++; return false }) || refused != 1 {
		t.Fatalf("send refusal: calls %d, want a single call and a normal return", refused)
	}
}

func TestLCDPlaybackKeyRestartsOnlyWhenAnimationChanges(t *testing.T) {
	a := lcdTimelineKey("aurora", []float64{50, 50})
	if a != lcdTimelineKey("aurora", []float64{50, 50}) {
		t.Fatal("identical animation produced a different key")
	}
	if a == lcdTimelineKey("aurora", []float64{50, 40}) || a == lcdTimelineKey("concentric", []float64{50, 50}) {
		t.Fatal("changed animation kept the same key")
	}
	var empty lcdPlayback
	empty.reset("none", nil)
	if !empty.play(&fakeLCDClock{now: time.Unix(1, 0)}, time.Unix(2, 0), nil, func(int) bool { t.Fatal("sent from empty"); return false }) {
		t.Fatal("empty animation reported stop")
	}
}
