package gui

import (
	s "github.com/egoist/mygo/style"
)

func ResultField() []s.Attr{
	style := [...]s.Attr{
		s.Grow(1), 
		s.Background(s.Palette.SurfaceHover), 
		s.Padding(8), 
		s.Radius(8),
	}
	return style[:]
}