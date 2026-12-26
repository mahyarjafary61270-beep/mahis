package desktop

import (
        "bytes"
        "image/png"
        "testing"
)

// Every tray state has its icon in both formats: a 32 px PNG with a
// visible symbol and an ICO.
func TestTrayIcons(t *testing.T) {
        for _, name := range []string{iconRunning, iconRunningAsleep, iconSet, iconSetAsleep, iconWaiting, iconError, iconOff} {
                data, err := trayFiles.ReadFile("tray/" + name + ".png")
                if err != nil {
                        t.Fatal(err)
                }
                img, err := png.Decode(bytes.NewReader(data))
                if err != nil {
                        t.Fatalf("%s: %v", name, err)
                }
                if b := img.Bounds(); b.Dx() != 32 || b.Dy() != 32 {
                        t.Fatalf("%s: size %v", name, b)
                }
                // The icon must actually draw something.
                visible := false
                for y := 0; y < 32 && !visible; y++ {
                        for x := 0; x < 32 && !visible; x++ {
                                if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
                                        visible = true
                                }
                        }
                }
                if !visible {
                        t.Fatalf("%s: the icon is empty", name)
                }
                ico, err := trayFiles.ReadFile("tray/" + name + ".ico")
                if err != nil || !bytes.Equal(ico[:4], []byte{0, 0, 1, 0}) {
                        t.Fatalf("%s: not an ICO file: %v", name, err)
                }
                if len(trayIcon(name)) == 0 {
                        t.Fatalf("%s: no icon for this system", name)
                }
        }
}
