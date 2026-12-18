package main

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// CalculatorService is the Wails-bound API. All calculator state lives in Go.
type CalculatorService struct {
	mu        sync.Mutex
	calc      *calculator
	storePath string
	window    *application.WebviewWindow
}

func NewCalculatorService() *CalculatorService {
	return newCalculatorService(defaultStorePath())
}

func newCalculatorService(storePath string) *CalculatorService {
	c := newCalculator()
	loadPersisted(storePath, c)
	return &CalculatorService{calc: c, storePath: storePath}
}

// attachWindow lets the service keep the native title bar in sync with the theme toggle.
func (s *CalculatorService) attachWindow(win *application.WebviewWindow) {
	s.mu.Lock()
	s.window = win
	s.mu.Unlock()
}

// GetState returns the current display, expression, history and memory.
func (s *CalculatorService) GetState() CalculatorState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calc.state()
}

// Press applies one calculator command and returns the resulting state.
func (s *CalculatorService) Press(key string) CalculatorState {
	s.mu.Lock()
	s.calc.press(key)
	if s.calc.dirty {
		savePersisted(s.storePath, s.calc)
		s.calc.dirty = false
	}
	state := s.calc.state()
	win := s.window
	dark := s.calc.theme == "dark"
	s.mu.Unlock()

	if key == "theme:toggle" && win != nil {
		applyTitleBarTheme(win.NativeWindow(), dark)
	}
	return state
}
