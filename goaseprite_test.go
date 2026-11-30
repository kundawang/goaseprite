package goaseprite

import (
	"math"
	"testing"
)

// arraySample is a JSON Array export with two frames (100 ms and 200 ms) whose filenames are
// deliberately arbitrary and in reverse lexicographic order, so frame order can only come from
// the array itself.
const arraySample = `{
  "frames": [
    {
      "filename": "zzz_arbitrary_name.png",
      "frame": { "x": 0, "y": 0, "w": 16, "h": 16 },
      "rotated": false,
      "trimmed": false,
      "spriteSourceSize": { "x": 0, "y": 0, "w": 16, "h": 16 },
      "sourceSize": { "w": 16, "h": 16 },
      "duration": 100
    },
    {
      "filename": "aaa_arbitrary_name.png",
      "frame": { "x": 16, "y": 0, "w": 16, "h": 16 },
      "rotated": false,
      "trimmed": false,
      "spriteSourceSize": { "x": 0, "y": 0, "w": 16, "h": 16 },
      "sourceSize": { "w": 16, "h": 16 },
      "duration": 200
    }
  ],
  "meta": {
    "app": "http://www.aseprite.org/",
    "version": "1.3",
    "image": "sample.png",
    "format": "RGBA8888",
    "size": { "w": 32, "h": 16 },
    "scale": "1",
    "frameTags": [
      { "name": "anim", "from": 0, "to": 1, "direction": "forward" },
      { "name": "second", "from": 1, "to": 1, "direction": "forward" }
    ],
    "layers": [ { "name": "Layer 1", "opacity": 255, "blendMode": "normal" } ],
    "slices": []
  }
}`

// hashSample is the equivalent JSON Hash export: the same two frames, positions, durations and
// tags. Its filenames are also arbitrary (non-numeric), so they must be loaded in source order.
const hashSample = `{
  "frames": {
    "zzz_arbitrary_name.png": {
      "frame": { "x": 0, "y": 0, "w": 16, "h": 16 },
      "rotated": false,
      "trimmed": false,
      "spriteSourceSize": { "x": 0, "y": 0, "w": 16, "h": 16 },
      "sourceSize": { "w": 16, "h": 16 },
      "duration": 100
    },
    "aaa_arbitrary_name.png": {
      "frame": { "x": 16, "y": 0, "w": 16, "h": 16 },
      "rotated": false,
      "trimmed": false,
      "spriteSourceSize": { "x": 0, "y": 0, "w": 16, "h": 16 },
      "sourceSize": { "w": 16, "h": 16 },
      "duration": 200
    }
  },
  "meta": {
    "app": "http://www.aseprite.org/",
    "version": "1.3",
    "image": "sample.png",
    "format": "RGBA8888",
    "size": { "w": 32, "h": 16 },
    "scale": "1",
    "frameTags": [
      { "name": "anim", "from": 0, "to": 1, "direction": "forward" },
      { "name": "second", "from": 1, "to": 1, "direction": "forward" }
    ],
    "layers": [ { "name": "Layer 1", "opacity": 255, "blendMode": "normal" } ],
    "slices": []
  }
}`

// checkSample verifies the frame order, durations, dimensions and tags of a sample export and
// that the "anim" tag plays through both frames in order.
func checkSample(t *testing.T, file *File) {

	t.Helper()

	if file.Width != 32 || file.Height != 16 {
		t.Fatalf("size = %d,%d; want 32,16", file.Width, file.Height)
	}

	if file.FrameWidth != 16 || file.FrameHeight != 16 {
		t.Fatalf("frame size = %d,%d; want 16,16", file.FrameWidth, file.FrameHeight)
	}

	if len(file.Frames) != 2 {
		t.Fatalf("len(Frames) = %d; want 2", len(file.Frames))
	}

	if file.Frames[0].X != 0 || file.Frames[0].Y != 0 {
		t.Fatalf("frame 0 position = %d,%d; want 0,0", file.Frames[0].X, file.Frames[0].Y)
	}

	if file.Frames[1].X != 16 || file.Frames[1].Y != 0 {
		t.Fatalf("frame 1 position = %d,%d; want 16,0", file.Frames[1].X, file.Frames[1].Y)
	}

	if got := file.Frames[0].Duration; math.Abs(float64(got)-0.1) > 1e-6 {
		t.Fatalf("frame 0 duration = %v; want 0.1 (100 ms)", got)
	}

	if got := file.Frames[1].Duration; math.Abs(float64(got)-0.2) > 1e-6 {
		t.Fatalf("frame 1 duration = %v; want 0.2 (200 ms)", got)
	}

	// The default ("") tag covers the whole file.
	defaultTag := file.TagByName("")
	if defaultTag == nil {
		t.Fatal("default tag not found")
	}

	if defaultTag.Start != 0 || defaultTag.End != 1 {
		t.Fatalf("default tag range = %d..%d; want 0..1", defaultTag.Start, defaultTag.End)
	}

	anim := file.TagByName("anim")
	if anim == nil {
		t.Fatal("tag 'anim' not found")
	}

	if anim.Start != 0 || anim.End != 1 {
		t.Fatalf("tag 'anim' range = %d..%d; want 0..1", anim.Start, anim.End)
	}

	second := file.TagByName("second")
	if second == nil {
		t.Fatal("tag 'second' not found")
	}

	if second.Start != 1 || second.End != 1 {
		t.Fatalf("tag 'second' range = %d..%d; want 1..1", second.Start, second.End)
	}

	// Tag playback: play "anim" and step through it in 100 ms / 200 ms increments.
	player := file.CreatePlayer()
	if err := player.Play("anim"); err != nil {
		t.Fatalf("Play(\"anim\") returned error: %v", err)
	}

	if player.FrameIndex != anim.Start {
		t.Fatalf("initial frame index = %d; want %d", player.FrameIndex, anim.Start)
	}

	player.Update(0.11)
	if player.FrameIndex != 1 {
		t.Fatalf("after 110 ms frame index = %d; want 1", player.FrameIndex)
	}

	if x, _ := player.CurrentUVCoords(); x != 16/float32(file.Width) {
		t.Fatalf("current UV x = %v; want %v", x, 16/float32(file.Width))
	}

	looped := false
	player.OnLoop = func() { looped = true }

	player.Update(0.21)
	if player.FrameIndex != 0 {
		t.Fatalf("after 320 ms frame index = %d; want 0 (looped)", player.FrameIndex)
	}

	if !looped {
		t.Fatal("OnLoop was not called after the tag looped")
	}

	// Playing the default tag covers the full file. Update once per frame so each step uses the
	// duration of the frame being left.
	player = file.CreatePlayer()
	if err := player.Play(""); err != nil {
		t.Fatalf("Play(\"\") returned error: %v", err)
	}

	looped = false
	player.OnLoop = func() { looped = true }

	player.Update(0.1)
	if player.FrameIndex != 1 {
		t.Fatalf("default tag after 100 ms frame index = %d; want 1", player.FrameIndex)
	}

	player.Update(0.2)
	if player.FrameIndex != 0 {
		t.Fatalf("default tag after 300 ms frame index = %d; want 0 (looped)", player.FrameIndex)
	}

	if !looped {
		t.Fatal("OnLoop was not called after the default tag looped")
	}

}

func TestReadArrayFrames(t *testing.T) {
	checkSample(t, Read([]byte(arraySample)))
}

func TestReadHashFrames(t *testing.T) {
	checkSample(t, Read([]byte(hashSample)))
}

// TestHashFramesNumberedOrdering ensures the existing hash behavior (ordering by the numeric
// filename suffix) is preserved even when frames are out of source order.
func TestHashFramesNumberedOrdering(t *testing.T) {

	const hash = `{
	  "frames": {
	    "sprite 1.aseprite": {
	      "frame": { "x": 16, "y": 0, "w": 16, "h": 16 },
	      "duration": 200,
	      "sourceSize": { "w": 16, "h": 16 }
	    },
	    "sprite 0.aseprite": {
	      "frame": { "x": 0, "y": 0, "w": 16, "h": 16 },
	      "duration": 100,
	      "sourceSize": { "w": 16, "h": 16 }
	    }
	  },
	  "meta": { "image": "sample.png", "size": { "w": 32, "h": 16 }, "frameTags": [] }
	}`

	file := Read([]byte(hash))

	if len(file.Frames) != 2 {
		t.Fatalf("len(Frames) = %d; want 2", len(file.Frames))
	}

	if file.Frames[0].X != 0 || file.Frames[1].X != 16 {
		t.Fatalf("frame X order = %d,%d; want 0,16", file.Frames[0].X, file.Frames[1].X)
	}

	if math.Abs(float64(file.Frames[0].Duration)-0.1) > 1e-6 || math.Abs(float64(file.Frames[1].Duration)-0.2) > 1e-6 {
		t.Fatalf("durations = %v,%v; want 0.1,0.2", file.Frames[0].Duration, file.Frames[1].Duration)
	}

}

func TestReadEmptyArray(t *testing.T) {

	file := Read([]byte(`{ "frames": [], "meta": { "image": "sample.png", "size": { "w": 0, "h": 0 }, "frameTags": [] } }`))

	if len(file.Frames) != 0 {
		t.Fatalf("len(Frames) = %d; want 0", len(file.Frames))
	}

	if len(file.Tags) != 0 {
		t.Fatalf("len(Tags) = %d; want 0 (no default tag without frames)", len(file.Tags))
	}

	player := file.CreatePlayer()

	// With no tags there is no playable animation; playing any name, including the default
	// blank one, reports that clearly instead of entering a playable state.
	if err := player.Play(""); err == nil {
		t.Fatal("Play(\"\") on empty file succeeded; want an error")
	}

	// Update must not panic or advance into a nonexistent frame.
	player.Update(1.0)

	if player.FrameIndex != 0 {
		t.Fatalf("frame index = %d; want 0", player.FrameIndex)
	}

	if player.CurrentFrame() != nil {
		t.Fatal("CurrentFrame() returned a frame for an empty file")
	}

}

func TestReadMissingFrameFields(t *testing.T) {

	cases := map[string]string{
		"missing frame position": `{ "frames": [ { "frame": { "x": 0, "y": 0, "w": 16, "h": 16 }, "duration": 100 }, { "frame": { "w": 16, "h": 16 }, "duration": 200 } ], "meta": { "image": "sample.png", "size": { "w": 16, "h": 16 }, "frameTags": [ { "name": "anim", "from": 0, "to": 1, "direction": "forward" } ] } }`,
		"missing duration":       `{ "frames": [ { "frame": { "x": 0, "y": 0, "w": 16, "h": 16 }, "duration": 100 }, { "frame": { "x": 16, "y": 0, "w": 16, "h": 16 } } ], "meta": { "image": "sample.png", "size": { "w": 32, "h": 16 }, "frameTags": [ { "name": "anim", "from": 0, "to": 1, "direction": "forward" } ] } }`,
		"zero duration":          `{ "frames": [ { "frame": { "x": 0, "y": 0, "w": 16, "h": 16 }, "duration": 0 }, { "frame": { "x": 16, "y": 0, "w": 16, "h": 16 }, "duration": 200 } ], "meta": { "image": "sample.png", "size": { "w": 32, "h": 16 }, "frameTags": [ { "name": "anim", "from": 0, "to": 1, "direction": "forward" } ] } }`,
		"hash missing duration":  `{ "frames": { "sprite 0.aseprite": { "frame": { "x": 0, "y": 0, "w": 16, "h": 16 }, "duration": 100 }, "sprite 1.aseprite": { "frame": { "x": 16, "y": 0, "w": 16, "h": 16 } } }, "meta": { "image": "sample.png", "size": { "w": 32, "h": 16 }, "frameTags": [ { "name": "anim", "from": 0, "to": 1, "direction": "forward" } ] } }`,
	}

	for name, data := range cases {

		file := Read([]byte(data))

		if len(file.Frames) != 0 {
			t.Fatalf("%s: len(Frames) = %d; want 0", name, len(file.Frames))
		}

		if len(file.Tags) != 0 {
			t.Fatalf("%s: len(Tags) = %d; want 0", name, len(file.Tags))
		}

		player := file.CreatePlayer()

		// No tags exist for an invalid file, so playing the default blank tag must error rather
		// than start a playback that references missing frames.
		if err := player.Play(""); err == nil {
			t.Fatalf("%s: Play(\"\") succeeded on an invalid file", name)
		}

		player.Update(1.0)

		if player.FrameIndex != 0 || player.CurrentFrame() != nil {
			t.Fatalf("%s: invalid playable state (FrameIndex = %d, CurrentFrame = %v)", name, player.FrameIndex, player.CurrentFrame())
		}

		// A tag that claims to be playable isn't reachable, since no tags were created.
		if err := player.Play("anim"); err == nil {
			t.Fatalf("%s: Play(\"anim\") succeeded on an invalid file", name)
		}

	}

}
