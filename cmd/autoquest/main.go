//go:build windows

// autoquest drives the Flash Player projector window to walk through talk and
// delivery quests: follow the tracker link, talk to the NPC, finish, accept.
// It only looks at pixels and clicks; it never touches the server or the client.
// Moving the mouse stops it. It clicks only while the game window is focused.
//
// Build: go build -o bin/autoquest.exe ./cmd/autoquest
// Run:   bin/autoquest.exe            (-image shot.png prints the decision only)
package main

import (
	"flag"
	"image/png"
	"log"
	"os"
	"time"
)

const (
	tick          = 1500 * time.Millisecond
	maxRepeats    = 4
	maxIdleTicks  = 12
	mouseSlack    = 6
	stillFraction = 0.04
)

var park = point{760, 990}

func main() {
	imagePath := flag.String("image", "", "decide on a saved screenshot and exit")
	flag.Parse()

	v, err := newVision()
	if err != nil {
		log.Fatal(err)
	}
	if *imagePath != "" {
		if err := dryRun(v, *imagePath); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(v); err != nil {
		log.Fatal(err)
	}
}

func dryRun(v *vision, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		return err
	}
	b := &brain{}
	a := b.decide(v.observe(toRGBA(src)), true)
	log.Printf("%s: %s at %d,%d", path, a.kind, a.at.x, a.at.y)
	return nil
}

func run(v *vision) error {
	game, err := findWindow("Adobe Flash Player")
	if err != nil {
		return err
	}
	game.focus()
	time.Sleep(time.Second)
	game.move(park)

	b := &brain{}
	var previous *frame
	repeats, idle, last := 0, 0, action{}
	for {
		time.Sleep(tick)
		if !game.focused() {
			log.Print("game window not focused, waiting")
			previous = nil
			continue
		}
		if at := game.cursor(); abs(at.x-park.x) > mouseSlack || abs(at.y-park.y) > mouseSlack {
			log.Print("mouse moved, stopping")
			return nil
		}
		shot, err := game.capture()
		if err != nil {
			return err
		}
		still := previous != nil && changedFraction(previous, shot) < stillFraction
		previous = shot
		a := b.decide(v.observe(shot), still)
		if a.kind == actionWait {
			if !still {
				idle = 0
			} else if idle++; idle >= maxIdleTicks {
				log.Print("nothing to do: no tracked quest, dialog or quest bubble, stopping")
				return nil
			}
			continue
		}
		idle = 0
		if a == last {
			repeats++
		} else {
			repeats = 0
		}
		if repeats >= maxRepeats {
			log.Printf("%s had no effect %d times, stopping", a.kind, repeats)
			return nil
		}
		last = a
		log.Printf("%s at %d,%d", a.kind, a.at.x, a.at.y)
		game.click(a.at)
		game.move(park)
		previous = nil
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
