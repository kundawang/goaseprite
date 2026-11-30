package goaseprite

import (
	"fmt"
	"reflect"
	"testing"
)

// cloneSampleFile builds the fixed sample: four frames of 0.1s each,
// with forward, reverse and ping-pong tags spanning all four frames.
func cloneSampleFile() *File {
	f := &File{
		Width:       64,
		Height:      16,
		FrameWidth:  16,
		FrameHeight: 16,
	}
	for i := 0; i < 4; i++ {
		f.Frames = append(f.Frames, &Frame{X: i * 16, Duration: 0.1})
	}
	f.Tags = []*Tag{
		{Name: "", Start: 0, End: 3, Direction: PlayForward, File: f},
		{Name: "fwd", Start: 0, End: 3, Direction: PlayForward, File: f},
		{Name: "rev", Start: 0, End: 3, Direction: PlayBackward, File: f},
		{Name: "pp", Start: 0, End: 3, Direction: PlayPingPong, File: f},
	}
	return f
}

// eventTrace records callback events fired by a Player.
type eventTrace struct{ events []string }

func (tr *eventTrace) attach(p *Player) {
	p.OnLoop = func() { tr.events = append(tr.events, "loop") }
	p.OnFrameChange = func() { tr.events = append(tr.events, "frame") }
	p.OnTagEnter = func(t *Tag) { tr.events = append(tr.events, "enter:"+t.Name) }
	p.OnTagExit = func(t *Tag) { tr.events = append(tr.events, "exit:"+t.Name) }
}

// playerState captures everything that influences future playback.
func playerState(p *Player) string {
	return fmt.Sprintf("frame=%d prev=%d counter=%v dir=%d held=%v",
		p.FrameIndex, p.PrevFrameIndex, p.frameCounter, p.playDirection, tagNames(p.TouchingTagsHeld()))
}

func tagNames(tags []*Tag) []string {
	names := []string{}
	for _, t := range tags {
		names = append(names, t.Name)
	}
	return names
}

// stepBoth advances original and clone with the same dt sequence and
// asserts identical frames, internal state and event traces after each step.
func stepBoth(t *testing.T, orig, clone *Player, origTr, cloneTr *eventTrace, dts []float32) {
	t.Helper()
	for i, dt := range dts {
		orig.Update(dt)
		clone.Update(dt)
		if got, want := playerState(clone), playerState(orig); got != want {
			t.Fatalf("step %d (dt=%v): clone state %s, original %s", i, dt, got, want)
		}
		if !reflect.DeepEqual(cloneTr.events, origTr.events) {
			t.Fatalf("step %d (dt=%v): clone events %v, original %v", i, dt, cloneTr.events, origTr.events)
		}
		if got, want := tagNames(clone.TouchingTagsPressed()), tagNames(orig.TouchingTagsPressed()); !reflect.DeepEqual(got, want) {
			t.Fatalf("step %d (dt=%v): clone pressed %v, original %v", i, dt, got, want)
		}
		if got, want := tagNames(clone.TouchingTagsReleased()), tagNames(orig.TouchingTagsReleased()); !reflect.DeepEqual(got, want) {
			t.Fatalf("step %d (dt=%v): clone released %v, original %v", i, dt, got, want)
		}
	}
}

// TestCloneResumeForward clones after advancing the fixed sample 0.15s
// (mid-frame 1) and verifies continued playback matches the original.
func TestCloneResumeForward(t *testing.T) {
	f := cloneSampleFile()
	orig := f.CreatePlayer()
	if err := orig.Play("fwd"); err != nil {
		t.Fatal(err)
	}
	origTr := &eventTrace{}
	origTr.attach(orig)

	orig.Update(0.15) // frame 1, 0.05s into it

	origTr.events = nil // only compare post-clone trajectories
	origTr.events = nil // only compare post-clone trajectories
	clone := orig.Clone()
	cloneTr := &eventTrace{}
	cloneTr.attach(clone) // per-clone recorders; Clone's own callback copying is checked separately

	if got, want := playerState(clone), playerState(orig); got != want {
		t.Fatalf("state right after Clone: clone %s, original %s", got, want)
	}

	stepBoth(t, orig, clone, origTr, cloneTr, []float32{0.05, 0.1, 0.07, 0.3, 0.1, 0.1})
}

// TestCloneResumeReverse does the same for a reverse-playing tag.
func TestCloneResumeReverse(t *testing.T) {
	f := cloneSampleFile()
	orig := f.CreatePlayer()
	if err := orig.Play("rev"); err != nil {
		t.Fatal(err)
	}
	origTr := &eventTrace{}
	origTr.attach(orig)

	orig.Update(0.15) // frame 2 heading backward

	origTr.events = nil // only compare post-clone trajectories
	clone := orig.Clone()
	cloneTr := &eventTrace{}
	cloneTr.attach(clone)

	if got, want := playerState(clone), playerState(orig); got != want {
		t.Fatalf("state right after Clone: clone %s, original %s", got, want)
	}

	stepBoth(t, orig, clone, origTr, cloneTr, []float32{0.05, 0.1, 0.25, 0.1, 0.1, 0.1})
}

// TestCloneResumePingPongTurn clones right after the ping-pong playback
// bounces off the last frame, so the clone must keep the reversed direction.
func TestCloneResumePingPongTurn(t *testing.T) {
	f := cloneSampleFile()
	orig := f.CreatePlayer()
	if err := orig.Play("pp"); err != nil {
		t.Fatal(err)
	}
	origTr := &eventTrace{}
	origTr.attach(orig)

	// 0.45s: walks 0->1->2->3, bounces at the end, lands on frame 2 going backward.
	orig.Update(0.45)
	if orig.FrameIndex != 2 {
		t.Fatalf("expected ping-pong to have bounced to frame 2, got %d", orig.FrameIndex)
	}

	origTr.events = nil // only compare post-clone trajectories
	clone := orig.Clone()
	cloneTr := &eventTrace{}
	cloneTr.attach(clone)

	if got, want := playerState(clone), playerState(orig); got != want {
		t.Fatalf("state right after Clone: clone %s, original %s", got, want)
	}

	stepBoth(t, orig, clone, origTr, cloneTr, []float32{0.05, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1})
}

// TestCloneIndependence verifies that advancing or rewinding one player
// does not affect the other, including the touching-tag slices.
func TestCloneIndependence(t *testing.T) {
	f := cloneSampleFile()
	orig := f.CreatePlayer()
	if err := orig.Play("fwd"); err != nil {
		t.Fatal(err)
	}
	orig.Update(0.15)

	clone := orig.Clone()
	before := playerState(orig)

	clone.Update(0.5)
	clone.SetFrameIndexInAnimation(0)
	clone.Update(0.3)

	if got := playerState(orig); got != before {
		t.Fatalf("original changed after advancing clone: was %s, now %s", before, got)
	}
	if playerState(clone) == before {
		t.Fatalf("clone did not advance independently of the original")
	}

	// The original must still resume correctly from its pre-clone state.
	orig.Update(0.05)
	if orig.FrameIndex != 2 {
		t.Fatalf("original should resume to frame 2, got %d", orig.FrameIndex)
	}
}

// TestCloneCopiesCallbacks verifies Clone carries over the callback
// configuration and that Play keeps working on the clone.
func TestCloneCopiesCallbacks(t *testing.T) {
	f := cloneSampleFile()
	orig := f.CreatePlayer()
	orig.PlaySpeed = 2
	if err := orig.Play("pp"); err != nil {
		t.Fatal(err)
	}
	origTr := &eventTrace{}
	origTr.attach(orig)
	orig.Update(0.15)

	clone := orig.Clone()
	if clone.OnLoop == nil || clone.OnFrameChange == nil || clone.OnTagEnter == nil || clone.OnTagExit == nil {
		t.Fatal("Clone did not copy callback configuration")
	}
	if clone.PlaySpeed != 2 {
		t.Fatalf("Clone did not copy PlaySpeed: %v", clone.PlaySpeed)
	}

	// Events fired on the clone go to the shared (copied) callbacks.
	before := len(origTr.events)
	clone.Update(0.5)
	if len(origTr.events) == before {
		t.Fatal("clone's copied callbacks never fired")
	}

	// Play remains compatible on the clone.
	if err := clone.Play("rev"); err != nil {
		t.Fatal(err)
	}
	clone.Update(0.05)
	if clone.FrameIndex != 2 {
		t.Fatalf("clone Play(\"rev\") then Update: expected frame 2, got %d", clone.FrameIndex)
	}
}
