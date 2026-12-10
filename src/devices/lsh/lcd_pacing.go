package lsh

import (
	"fmt"
	"time"
)

// lcdMinFrameInterval is the TITAN RX LCD panel's published 30 FPS limit.
// Frames are never started more often than this; a GIF authored faster than
// the panel plays at its real speed by skipping frames rather than slowing.
const lcdMinFrameInterval = time.Second / 30

// lcdClock abstracts time so playback scheduling can be tested exactly.
type lcdClock interface {
	Now() time.Time
	// Wait blocks for d or until stop closes. It reports false on stop.
	Wait(d time.Duration, stop <-chan struct{}) bool
}

type lcdRealClock struct{}

func (lcdRealClock) Now() time.Time { return time.Now() }

func (lcdRealClock) Wait(d time.Duration, stop <-chan struct{}) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-stop:
		return false
	}
}

// lcdTimeline converts GIF frame delays (milliseconds) into frame durations.
// A zero or negative delay means "as fast as the display allows" and maps to
// one panel frame, so every such frame is still shown.
func lcdTimeline(delays []float64) []time.Duration {
	timeline := make([]time.Duration, len(delays))
	for i, delay := range delays {
		duration := time.Duration(delay * float64(time.Millisecond))
		if duration <= 0 {
			duration = lcdMinFrameInterval
		}
		timeline[i] = duration
	}
	return timeline
}

// lcdPlayback is the continuing real-time schedule of one LCD's animation.
// The origin persists across playback passes, so loop seams and pass
// boundaries never pause or restart the animation.
type lcdPlayback struct {
	key    string
	origin time.Time
	next   time.Time
	frames []time.Duration
	total  time.Duration
}

// reset restarts the schedule when the animation itself changes.
func (p *lcdPlayback) reset(key string, timeline []time.Duration) {
	var total time.Duration
	for _, duration := range timeline {
		total += duration
	}
	*p = lcdPlayback{key: key, frames: timeline, total: total}
}

// frameAt returns the frame current at elapsed and how long it stays current.
func (p *lcdPlayback) frameAt(elapsed time.Duration) (int, time.Duration) {
	position := elapsed % p.total
	for index, duration := range p.frames {
		if position < duration {
			return index, duration - position
		}
		position -= duration
	}
	return len(p.frames) - 1, p.frames[len(p.frames)-1] // unreachable for total > 0
}

// play sends frames on the real-time schedule until the next frame is due at
// or after until. send renders/transfers one frame and reports false when
// playback must stop (mode change, exit). Render and transfer time are taken
// out of the frame's display time instead of being added to it; when they
// exceed it, the frame current at the next send time is chosen, skipping
// frames to stay on time. play reports false if stop closed.
func (p *lcdPlayback) play(clock lcdClock, until time.Time, stop <-chan struct{}, send func(index int) bool) bool {
	if p.total <= 0 {
		return true
	}
	for {
		now := clock.Now()
		if p.origin.IsZero() {
			p.origin, p.next = now, now
		}
		if !now.Before(until) {
			return true // Even when behind, yield to the caller once per pass.
		}
		if p.next.After(now) {
			if !p.next.Before(until) {
				return true // The next frame belongs to the next pass.
			}
			if !clock.Wait(p.next.Sub(now), stop) {
				return false
			}
			now = clock.Now()
		}
		index, remaining := p.frameAt(now.Sub(p.origin))
		if !send(index) {
			return true
		}
		p.next = now.Add(max(remaining, lcdMinFrameInterval))
	}
}

// lcdTimelineKey identifies an animation, so a changed background or timing
// restarts the schedule while an unchanged one keeps its phase.
func lcdTimelineKey(name string, delays []float64) string {
	return fmt.Sprintf("%s|%v", name, delays)
}
