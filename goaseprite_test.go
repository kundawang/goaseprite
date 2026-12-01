package goaseprite

import (
	"io/fs"
	"math"
	"os"
	"testing"
)

// writeFile writes data to path with the permissions of a regular file.
func writeFile(path, data string) error {
	return os.WriteFile(path, []byte(data), 0644)
}

// osDirFS is os.DirFS, kept behind a helper so the test file reads consistently.
func osDirFS(dir string) fs.FS {
	return os.DirFS(dir)
}

// trimSample is a fixed Aseprite JSON export with one untrimmed frame and one trimmed frame.
//
// Frame 0 is an untrimmed 16x16 frame at (0, 0). Frame 1 is the required trimmed sample: its
// image is an 8x6 block at (20, 0) on the spritesheet, and it belongs at offset (3, 5) inside
// its original 16x16 canvas. Frame 2 is another trimmed frame to make sure per-frame geometry
// isn't shared between frames.
const trimSample = `{
  "frames": {
    "sprite 0.aseprite": {
      "frame": { "x": 0, "y": 0, "w": 16, "h": 16 },
      "rotated": false,
      "trimmed": false,
      "spriteSourceSize": { "x": 0, "y": 0, "w": 16, "h": 16 },
      "sourceSize": { "w": 16, "h": 16 },
      "duration": 100
    },
    "sprite 1.aseprite": {
      "frame": { "x": 20, "y": 0, "w": 8, "h": 6 },
      "rotated": false,
      "trimmed": true,
      "spriteSourceSize": { "x": 3, "y": 5, "w": 8, "h": 6 },
      "sourceSize": { "w": 16, "h": 16 },
      "duration": 100
    },
    "sprite 2.aseprite": {
      "frame": { "x": 28, "y": 0, "w": 2, "h": 4 },
      "rotated": false,
      "trimmed": true,
      "spriteSourceSize": { "x": 12, "y": 9, "w": 2, "h": 4 },
      "sourceSize": { "w": 16, "h": 16 },
      "duration": 100
    }
  },
  "meta": {
    "app": "http://www.aseprite.org/",
    "version": "1.3",
    "image": "trimSample.png",
    "format": "RGBA8888",
    "size": { "w": 48, "h": 16 },
    "scale": "1",
    "frameTags": [
      { "name": "trimmed", "from": 1, "to": 2, "direction": "forward" },
      { "name": "reverse", "from": 1, "to": 2, "direction": "reverse" },
      { "name": "pingpong", "from": 1, "to": 2, "direction": "pingpong" }
    ],
    "layers": [ { "name": "Layer 1", "opacity": 255, "blendMode": "normal" } ],
    "slices": []
  }
}`

// checkFrameGeometry asserts a frame's source rectangle, original size, and draw offset.
func checkFrameGeometry(t *testing.T, frame Frame, x, y, w, h, offX, offY, srcW, srcH int, trimmed bool) {

	t.Helper()

	if frame.X != x || frame.Y != y {
		t.Fatalf("frame position = %d,%d; want %d,%d", frame.X, frame.Y, x, y)
	}

	if frame.W != w || frame.H != h {
		t.Fatalf("frame size = %d,%d; want %d,%d", frame.W, frame.H, w, h)
	}

	if frame.Trimmed != trimmed {
		t.Fatalf("frame Trimmed = %v; want %v", frame.Trimmed, trimmed)
	}

	if rx, ry, rw, rh := frame.SourceRect(); rx != x || ry != y || rw != w || rh != h {
		t.Fatalf("SourceRect() = %d,%d,%d,%d; want %d,%d,%d,%d", rx, ry, rw, rh, x, y, w, h)
	}

	if ow, oh := frame.OriginalSize(); ow != srcW || oh != srcH {
		t.Fatalf("OriginalSize() = %d,%d; want %d,%d", ow, oh, srcW, srcH)
	}

	if ox, oy := frame.DrawOffset(); ox != offX || oy != offY {
		t.Fatalf("DrawOffset() = %d,%d; want %d,%d", ox, oy, offX, offY)
	}

	if x1, y1, x2, y2 := frame.CanvasRect(); x1 != offX || y1 != offY || x2 != offX+w || y2 != offY+h {
		t.Fatalf("CanvasRect() = %d,%d,%d,%d; want %d,%d,%d,%d", x1, y1, x2, y2, offX, offY, offX+w, offY+h)
	}

}

// TestTrimmedFrameGeometry checks the required fixed sample: a 16x16 original frame whose 8x6
// image sits at (20, 0) on the spritesheet and belongs at offset (3, 5) in its original canvas.
func TestTrimmedFrameGeometry(t *testing.T) {

	file := Read([]byte(trimSample))

	if file.Width != 48 || file.Height != 16 {
		t.Fatalf("file size = %d,%d; want 48,16", file.Width, file.Height)
	}

	// The File's frame size stays the logical, untrimmed size.
	if file.FrameWidth != 16 || file.FrameHeight != 16 {
		t.Fatalf("frame size = %d,%d; want 16,16", file.FrameWidth, file.FrameHeight)
	}

	if len(file.Frames) != 3 {
		t.Fatalf("len(Frames) = %d; want 3", len(file.Frames))
	}

	// The untrimmed frame keeps exactly the geometry the loader used to report.
	checkFrameGeometry(t, file.Frames[0], 0, 0, 16, 16, 0, 0, 16, 16, false)

	// The required trimmed sample.
	checkFrameGeometry(t, file.Frames[1], 20, 0, 8, 6, 3, 5, 16, 16, true)

	// A second trimmed frame with different geometry.
	checkFrameGeometry(t, file.Frames[2], 28, 0, 2, 4, 12, 9, 16, 16, true)

}

// TestTrimmedFramePlayerCoords checks that the Player expresses the trimmed texture range for
// the current frame, in both UV and spritesheet (pixel) coordinates.
func TestTrimmedFramePlayerCoords(t *testing.T) {

	file := Read([]byte(trimSample))
	player := file.CreatePlayer()

	if err := player.Play("trimmed"); err != nil {
		t.Fatalf("Play(\"trimmed\") returned error: %v", err)
	}

	// A forward tag starts on its first frame, which is the trimmed sample.
	if player.FrameIndex != 1 {
		t.Fatalf("initial frame index = %d; want 1", player.FrameIndex)
	}

	// Spritesheet rectangle of the trimmed image: (20, 0) to (28, 6), not the 16x16 frame size.
	if x1, y1, x2, y2 := player.CurrentFrameCoords(); x1 != 20 || y1 != 0 || x2 != 28 || y2 != 6 {
		t.Fatalf("CurrentFrameCoords() = %d,%d,%d,%d; want 20,0,28,6", x1, y1, x2, y2)
	}

	// The UV range covers only the trimmed texture.
	const epsilon = 1e-9
	u1, v1, u2, v2 := player.CurrentUVCoordsFull()

	if math.Abs(u1-20.0/48.0) > epsilon || math.Abs(v1-0) > epsilon ||
		math.Abs(u2-28.0/48.0) > epsilon || math.Abs(v2-6.0/16.0) > epsilon {
		t.Fatalf("CurrentUVCoordsFull() = %v,%v,%v,%v; want %v,0,%v,%v",
			u1, v1, u2, v2, 20.0/48.0, 28.0/48.0, 6.0/16.0)
	}

	if u, v := player.CurrentUVCoords(); math.Abs(u-20.0/48.0) > epsilon || math.Abs(v-0) > epsilon {
		t.Fatalf("CurrentUVCoords() = %v,%v; want %v,0", u, v, 20.0/48.0)
	}

	if du, dv := player.CurrentUVCoordsDelta(); math.Abs(du-8.0/48.0) > epsilon || math.Abs(dv-6.0/16.0) > epsilon {
		t.Fatalf("CurrentUVCoordsDelta() = %v,%v; want %v,%v", du, dv, 8.0/48.0, 6.0/16.0)
	}

	// The logical size and draw offset of the trimmed frame.
	if w, h := player.CurrentFrameOriginalSize(); w != 16 || h != 16 {
		t.Fatalf("CurrentFrameOriginalSize() = %d,%d; want 16,16", w, h)
	}

	if x, y := player.CurrentFrameDrawOffset(); x != 3 || y != 5 {
		t.Fatalf("CurrentFrameDrawOffset() = %d,%d; want 3,5", x, y)
	}

	frame, ok := player.CurrentFrame()
	if !ok {
		t.Fatal("CurrentFrame() returned no frame while playing")
	}

	checkFrameGeometry(t, frame, 20, 0, 8, 6, 3, 5, 16, 16, true)

	// Advancing the tag reaches the other trimmed frame with its own geometry.
	player.Update(0.15)

	if player.FrameIndex != 2 {
		t.Fatalf("after 150 ms frame index = %d; want 2", player.FrameIndex)
	}

	if x1, y1, x2, y2 := player.CurrentFrameCoords(); x1 != 28 || y1 != 0 || x2 != 30 || y2 != 4 {
		t.Fatalf("CurrentFrameCoords() = %d,%d,%d,%d; want 28,0,30,4", x1, y1, x2, y2)
	}

	if x, y := player.CurrentFrameDrawOffset(); x != 12 || y != 9 {
		t.Fatalf("CurrentFrameDrawOffset() = %d,%d; want 12,9", x, y)
	}

}

// TestTrimmedFrameReversePlayback checks that reverse and ping-pong playback report the same
// per-frame trim geometry as forward playback.
func TestTrimmedFrameReversePlayback(t *testing.T) {

	file := Read([]byte(trimSample))

	// Reverse tags start on their last frame. Reverse playback must still report that frame's
	// geometry and then step to the first frame's geometry.
	player := file.CreatePlayer()

	if err := player.Play("reverse"); err != nil {
		t.Fatalf("Play(\"reverse\") returned error: %v", err)
	}

	if player.FrameIndex != 2 {
		t.Fatalf("reverse initial frame index = %d; want 2", player.FrameIndex)
	}

	frame, ok := player.CurrentFrame()
	if !ok {
		t.Fatal("CurrentFrame() returned no frame while playing reverse")
	}

	checkFrameGeometry(t, frame, 28, 0, 2, 4, 12, 9, 16, 16, true)

	player.Update(0.15)

	if player.FrameIndex != 1 {
		t.Fatalf("after 150 ms reverse frame index = %d; want 1", player.FrameIndex)
	}

	frame, ok = player.CurrentFrame()
	if !ok {
		t.Fatal("CurrentFrame() returned no frame while playing reverse")
	}

	checkFrameGeometry(t, frame, 20, 0, 8, 6, 3, 5, 16, 16, true)

	// Ping-pong playback forwards to the same trimmed frames.
	player = file.CreatePlayer()

	if err := player.Play("pingpong"); err != nil {
		t.Fatalf("Play(\"pingpong\") returned error: %v", err)
	}

	player.Update(0.15)

	if player.FrameIndex != 2 {
		t.Fatalf("pingpong frame index = %d; want 2", player.FrameIndex)
	}

	frame, ok = player.CurrentFrame()
	if !ok {
		t.Fatal("CurrentFrame() returned no frame while playing pingpong")
	}

	checkFrameGeometry(t, frame, 28, 0, 2, 4, 12, 9, 16, 16, true)

}

// TestUntrimmedFramesUnchanged checks that untrimmed frames still report exactly the same
// coordinates, sizes and UVs as the original loader.
func TestUntrimmedFramesUnchanged(t *testing.T) {

	const untrimmed = `{
	  "frames": {
	    "sprite 0.aseprite": {
	      "frame": { "x": 0, "y": 0, "w": 16, "h": 16 },
	      "trimmed": false,
	      "spriteSourceSize": { "x": 0, "y": 0, "w": 16, "h": 16 },
	      "sourceSize": { "w": 16, "h": 16 },
	      "duration": 100
	    },
	    "sprite 1.aseprite": {
	      "frame": { "x": 16, "y": 0, "w": 16, "h": 16 },
	      "trimmed": false,
	      "spriteSourceSize": { "x": 0, "y": 0, "w": 16, "h": 16 },
	      "sourceSize": { "w": 16, "h": 16 },
	      "duration": 100
	    }
	  },
	  "meta": {
	    "image": "untrimmed.png",
	    "size": { "w": 32, "h": 16 },
	    "frameTags": [ { "name": "walk", "from": 0, "to": 1, "direction": "forward" } ],
	    "layers": []
	  }
	}`

	file := Read([]byte(untrimmed))

	if file.FrameWidth != 16 || file.FrameHeight != 16 {
		t.Fatalf("frame size = %d,%d; want 16,16", file.FrameWidth, file.FrameHeight)
	}

	for i := 0; i < len(file.Frames); i++ {
		frame := file.Frames[i]
		if frame.Trimmed || frame.OffsetX != 0 || frame.OffsetY != 0 {
			t.Fatalf("frame %d treated as trimmed: %+v", i, frame)
		}
	}

	player := file.CreatePlayer()

	if err := player.Play("walk"); err != nil {
		t.Fatalf("Play(\"walk\") returned error: %v", err)
	}

	// The original behavior: the frame's rectangle is the full frame size.
	for i, wantX := range []int{0, 16} {

		player.SetFrameIndexInAnimation(i)

		if x1, y1, x2, y2 := player.CurrentFrameCoords(); x1 != wantX || y1 != 0 || x2 != wantX+16 || y2 != 16 {
			t.Fatalf("frame %d coords = %d,%d,%d,%d; want %d,0,%d,16", i, x1, y1, x2, y2, wantX, wantX+16)
		}

		if u, _ := player.CurrentUVCoords(); math.Abs(u-float64(wantX)/32.0) > 1e-9 {
			t.Fatalf("frame %d UV x = %v; want %v", i, u, float64(wantX)/32.0)
		}

		if w, h := player.CurrentFrameOriginalSize(); w != 16 || h != 16 {
			t.Fatalf("frame %d original size = %d,%d; want 16,16", i, w, h)
		}

		if x, y := player.CurrentFrameDrawOffset(); x != 0 || y != 0 {
			t.Fatalf("frame %d draw offset = %d,%d; want 0,0", i, x, y)
		}

	}

}

// TestTrimGeometryMissingOrInvalid checks the explicit handling of missing and out-of-bounds
// geometry fields. Such frames must still be loaded and playable, and must not be drawn at an
// arbitrary position: they are treated as untrimmed.
func TestTrimGeometryMissingOrInvalid(t *testing.T) {

	frameJSON := func(fields string) string {
		return `{ "frames": { "sprite 0.aseprite": {
			"frame": { "x": 20, "y": 0, "w": 8, "h": 6 }, ` + fields + ` "duration": 100
		} }, "meta": { "image": "sample.png", "size": { "w": 48, "h": 16 },
			"frameTags": [ { "name": "anim", "from": 0, "to": 0, "direction": "forward" } ] } }`
	}

	cases := map[string]string{
		// No sourceSize and no spriteSourceSize: the exported rectangle is the original canvas.
		"missing source and sprite source": frameJSON(`"trimmed": false,`),
		// sourceSize present, spriteSourceSize missing: nothing can position the frame.
		"missing sprite source": frameJSON(`"trimmed": true, "sourceSize": { "w": 16, "h": 16 },`),
		// spriteSourceSize's size doesn't describe the exported frame.
		"mismatched sprite source size": frameJSON(`"trimmed": true,
			"spriteSourceSize": { "x": 3, "y": 5, "w": 4, "h": 6 }, "sourceSize": { "w": 16, "h": 16 },`),
		// Negative offset.
		"negative offset": frameJSON(`"trimmed": true,
			"spriteSourceSize": { "x": -3, "y": 5, "w": 8, "h": 6 }, "sourceSize": { "w": 16, "h": 16 },`),
		// The visible region extends past the original canvas.
		"out of bounds": frameJSON(`"trimmed": true,
			"spriteSourceSize": { "x": 12, "y": 5, "w": 8, "h": 6 }, "sourceSize": { "w": 16, "h": 16 },`),
		// No sourceSize, but a nonzero offset: the offset can't be checked against a canvas.
		"offset without source size": frameJSON(`"trimmed": true,
			"spriteSourceSize": { "x": 3, "y": 5, "w": 8, "h": 6 },`),
		// No usable frame size and no sourceSize: the frame has nothing to draw, but must not
		// invent geometry.
		"degenerate frame size": `{ "frames": { "sprite 0.aseprite": {
			"frame": { "x": 20, "y": 0, "w": 0, "h": 0 }, "trimmed": true, "duration": 100
		} }, "meta": { "image": "sample.png", "size": { "w": 48, "h": 16 },
			"frameTags": [ { "name": "anim", "from": 0, "to": 0, "direction": "forward" } ] } }`,
	}

	for name, data := range cases {

		file := Read([]byte(data))

		if len(file.Frames) != 1 {
			t.Fatalf("%s: len(Frames) = %d; want 1", name, len(file.Frames))
		}

		frame := file.Frames[0]

		if frame.Trimmed {
			t.Fatalf("%s: frame marked trimmed despite unusable geometry", name)
		}

		if frame.OffsetX != 0 || frame.OffsetY != 0 {
			t.Fatalf("%s: frame offset = %d,%d; want 0,0", name, frame.OffsetX, frame.OffsetY)
		}

		if w, h := frame.OriginalSize(); w != frame.SourceWidth || h != frame.SourceHeight {
			t.Fatalf("%s: OriginalSize() = %d,%d; want stored source size %d,%d", name, w, h, frame.SourceWidth, frame.SourceHeight)
		}

		// An unusable trim geometry must not leave a logical size that is smaller than the
		// frame itself.
		if frame.SourceWidth < frame.W || frame.SourceHeight < frame.H {
			t.Fatalf("%s: stored original size %d,%d is smaller than frame size %d,%d",
				name, frame.SourceWidth, frame.SourceHeight, frame.W, frame.H)
		}

		player := file.CreatePlayer()

		if err := player.Play("anim"); err != nil {
			t.Fatalf("%s: Play(\"anim\") returned error: %v", name, err)
		}

		// Playback and frame access must work without panicking.
		player.Update(0.15)

		current, ok := player.CurrentFrame()
		if !ok {
			t.Fatalf("%s: CurrentFrame() returned no frame", name)
		}

		if x1, y1, _, _ := player.CurrentFrameCoords(); x1 != current.X || y1 != current.Y {
			t.Fatalf("%s: CurrentFrameCoords() doesn't match the current frame", name)
		}

		if x, y := player.CurrentFrameDrawOffset(); x != 0 || y != 0 {
			t.Fatalf("%s: CurrentFrameDrawOffset() = %d,%d; want 0,0", name, x, y)
		}

	}

}

// TestTrimGeometryWithoutSourceSize checks that a missing sourceSize doesn't discard a valid
// frame rectangle. The frame can't be positioned (there is no canvas to offset it within), so it
// is reported as untrimmed at its own size rather than being dropped.
func TestTrimGeometryWithoutSourceSize(t *testing.T) {

	const data = `{ "frames": { "sprite 0.aseprite": {
		"frame": { "x": 20, "y": 0, "w": 8, "h": 6 },
		"trimmed": true,
		"spriteSourceSize": { "x": 3, "y": 5, "w": 8, "h": 6 },
		"duration": 100
	} }, "meta": { "image": "sample.png", "size": { "w": 48, "h": 16 },
		"frameTags": [ { "name": "anim", "from": 0, "to": 0, "direction": "forward" } ] } }`

	file := Read([]byte(data))

	if len(file.Frames) != 1 {
		t.Fatalf("len(Frames) = %d; want 1", len(file.Frames))
	}

	frame := file.Frames[0]

	checkFrameGeometry(t, frame, 20, 0, 8, 6, 0, 0, 8, 6, false)

	// The File's logical frame size comes from a frame with no declared original size, so it
	// is that frame's own size.
	if file.FrameWidth != 8 || file.FrameHeight != 6 {
		t.Fatalf("frame size = %d,%d; want 8,6", file.FrameWidth, file.FrameHeight)
	}

	player := file.CreatePlayer()

	if err := player.Play("anim"); err != nil {
		t.Fatalf("Play(\"anim\") returned error: %v", err)
	}

	if x1, y1, x2, y2 := player.CurrentFrameCoords(); x1 != 20 || y1 != 0 || x2 != 28 || y2 != 6 {
		t.Fatalf("CurrentFrameCoords() = %d,%d,%d,%d; want 20,0,28,6", x1, y1, x2, y2)
	}

	if w, h := player.CurrentFrameOriginalSize(); w != 8 || h != 6 {
		t.Fatalf("CurrentFrameOriginalSize() = %d,%d; want 8,6", w, h)
	}

}

// TestTrimmedFrameFromOpen checks that Open reports the same per-frame geometry as Read.
func TestTrimmedFrameFromOpen(t *testing.T) {
	dir := t.TempDir()

	if err := writeFile(dir+"/trim.json", trimSample); err != nil {
		t.Fatal(err)
	}

	file, err := Open("trim.json", osDirFS(dir))
	if err != nil {
		t.Fatalf("Open() returned error: %v", err)
	}

	if file.Path != "trim.json" {
		t.Fatalf("Path = %q; want %q", file.Path, "trim.json")
	}

	if len(file.Frames) != 3 {
		t.Fatalf("len(Frames) = %d; want 3", len(file.Frames))
	}

	checkFrameGeometry(t, file.Frames[1], 20, 0, 8, 6, 3, 5, 16, 16, true)

}
