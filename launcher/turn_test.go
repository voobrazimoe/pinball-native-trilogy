package launcher

import (
	"image"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
)

// The launcher and every game share one turn of the picture.
func TestTurn(t *testing.T) {
	f := setup(t, "dreams", "illusions")
	if len(f.buttons()) != 3 {
		t.Error("a button to turn the picture on a host that can't")
	}
	hostabi.SetTurnSupport(f, true)
	f.importAllNow(t)
	rects := f.buttonRects()
	if len(rects) != len(f.buttons()) || rects[0].Min.X < 0 || rects[3].Max.X > width {
		t.Fatalf("the buttons are at %v", rects)
	}
	f.MouseDelta(-2000, -2000)
	at := rects[1].Min.Add(image.Pt(20, 10))
	f.MouseDelta(int32(2*at.X), int32(2*at.Y))
	f.PlungerFire()
	if f.Turn() != hostabi.TurnRight {
		t.Fatalf("a click: %v", f.Turn())
	}

	f.Key(keyF1)
	dreams := f.stubs["dreams"]
	if !dreams.turns || dreams.turn != hostabi.TurnRight {
		t.Fatalf("the game was told %v, %v", dreams.turns, dreams.turn)
	}
	dreams.turn = hostabi.TurnLeft // in its options
	f.step()
	dreams.done = true
	f.step()
	if f.Turn() != hostabi.TurnLeft {
		t.Fatalf("the game's options left %v", f.Turn())
	}

	again, err := New(f.o, 0)
	if err != nil {
		t.Fatal(err)
	}
	if again.Turn() != hostabi.TurnNone {
		t.Error("turned on a host that can't")
	}
	again.key(keyF1 + 2) // starts before the host tells what it can
	again.SetTurnSupport(true)
	if s := f.stubs["illusions"]; again.Turn() != hostabi.TurnLeft || s.turn != hostabi.TurnLeft {
		t.Errorf("the next launch: %v, its game %v", again.Turn(), s.turn)
	}
}
