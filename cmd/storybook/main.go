package main

import (
	"fmt"
	"image"
	"os"

	"github.com/gchumillas/prism/internal/platform"
	"github.com/gchumillas/prism/internal/ui"
	"github.com/gchumillas/prism/layout"
)

type Storybook struct {
	vs *layout.Stack
	// physical devices
	Display  *platform.Display
	Touch    *platform.Touch
	FontSize float64
}

func (sb *Storybook) Run() error {
	i := sb.Display.Image()
	sb.vs = layout.NewVStack()
	btn := ui.NewLabelButton(i, "Click me!", sb.FontSize)
	_, _ = sb.vs.Attach(btn)

	th := sb.Touch.NewTapHandlers()
	th.AddHandler(btn, func() {
		fmt.Println("clicked!")
	})

	// refresh the display
	return sb.refresh()
}

func (sb *Storybook) Render() {
	_, _ = sb.vs.Render(100, 200)
}

func (sb *Storybook) refresh() error {
	sb.Render()
	b := sb.Display.Image().Bounds()
	return sb.Display.Refresh([]image.Rectangle{b})
}

func main() {
	env, err := platform.LoadRuntime()
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		os.Exit(1)
	}

	sb := &Storybook{
		Touch:    env.Touch,
		Display:  env.Display,
		FontSize: env.FontSize,
	}

	if err := sb.Run(); err != nil {
		fmt.Fprint(os.Stderr, err)
		os.Exit(1)
	}

	env.Touch.Listen()
}
