package web

import (
	"keyboard-controller/keyboard"
	"keyboard-controller/mouse"
	"strings"
)

func stringToKeyCode(str string) keyboard.KeyCode {
	upperStr := strings.ToUpper(str)

	switch upperStr {
	case "A":
		return keyboard.KeyA
	case "B":
		return keyboard.KeyB
	case "C":
		return keyboard.KeyC
	case "D":
		return keyboard.KeyD
	case "E":
		return keyboard.KeyE
	case "F":
		return keyboard.KeyF
	case "G":
		return keyboard.KeyG
	case "H":
		return keyboard.KeyH
	case "I":
		return keyboard.KeyI
	case "J":
		return keyboard.KeyJ
	case "K":
		return keyboard.KeyK
	case "L":
		return keyboard.KeyL
	case "M":
		return keyboard.KeyM
	case "N":
		return keyboard.KeyN
	case "O":
		return keyboard.KeyO
	case "P":
		return keyboard.KeyP
	case "Q":
		return keyboard.KeyQ
	case "R":
		return keyboard.KeyR
	case "S":
		return keyboard.KeyS
	case "T":
		return keyboard.KeyT
	case "U":
		return keyboard.KeyU
	case "V":
		return keyboard.KeyV
	case "W":
		return keyboard.KeyW
	case "X":
		return keyboard.KeyX
	case "Y":
		return keyboard.KeyY
	case "Z":
		return keyboard.KeyZ
	case "1":
		return keyboard.Key1
	case "2":
		return keyboard.Key2
	case "3":
		return keyboard.Key3
	case "4":
		return keyboard.Key4
	case "5":
		return keyboard.Key5
	case "6":
		return keyboard.Key6
	case "7":
		return keyboard.Key7
	case "8":
		return keyboard.Key8
	case "9":
		return keyboard.Key9
	case "0":
		return keyboard.Key0
	case "ENTER", "RETURN":
		return keyboard.KeyEnter
	case "ESC", "ESCAPE":
		return keyboard.KeyEscape
	case "BACKSPACE", "BS":
		return keyboard.KeyBackspace
	case "TAB":
		return keyboard.KeyTab
	case "SPACE", " ":
		return keyboard.KeySpace
	case "MINUS", "-":
		return keyboard.KeyMinus
	case "EQUAL", "=":
		return keyboard.KeyEqual
	case "LEFTBRACE", "[":
		return keyboard.KeyLeftBrace
	case "RIGHTBRACE", "]":
		return keyboard.KeyRightBrace
	case "BACKSLASH", "\\":
		return keyboard.KeyBackslash
	case "SEMICOLON", ";":
		return keyboard.KeySemicolon
	case "APOSTROPHE", "'":
		return keyboard.KeyApostrophe
	case "GRAVE", "`":
		return keyboard.KeyGrave
	case "COMMA", ",":
		return keyboard.KeyComma
	case "DOT", ".":
		return keyboard.KeyDot
	case "SLASH", "/":
		return keyboard.KeySlash
	case "CAPSLOCK":
		return keyboard.KeyCapsLock
	case "F1":
		return keyboard.KeyF1
	case "F2":
		return keyboard.KeyF2
	case "F3":
		return keyboard.KeyF3
	case "F4":
		return keyboard.KeyF4
	case "F5":
		return keyboard.KeyF5
	case "F6":
		return keyboard.KeyF6
	case "F7":
		return keyboard.KeyF7
	case "F8":
		return keyboard.KeyF8
	case "F9":
		return keyboard.KeyF9
	case "F10":
		return keyboard.KeyF10
	case "F11":
		return keyboard.KeyF11
	case "F12":
		return keyboard.KeyF12
	case "PRINTSCREEN":
		return keyboard.KeyPrintScreen
	case "SCROLLLOCK":
		return keyboard.KeyScrollLock
	case "PAUSE":
		return keyboard.KeyPause
	case "INSERT":
		return keyboard.KeyInsert
	case "HOME":
		return keyboard.KeyHome
	case "PAGEUP":
		return keyboard.KeyPageUp
	case "DELETE", "DEL":
		return keyboard.KeyDelete
	case "END":
		return keyboard.KeyEnd
	case "PAGEDOWN":
		return keyboard.KeyPageDown
	case "RIGHT", "RIGHTARROW":
		return keyboard.KeyRightArrow
	case "LEFT", "LEFTARROW":
		return keyboard.KeyLeftArrow
	case "DOWN", "DOWNARROW":
		return keyboard.KeyDownArrow
	case "UP", "UPARROW":
		return keyboard.KeyUpArrow
	case "NUMLOCK":
		return keyboard.KeyNumLock
	default:
		return keyboard.KeyReserved
	}
}

func stringToKeyModifier(str string) keyboard.KeyModifier {
	lowerStr := strings.ToLower(str)

	switch lowerStr {
	case "ctrl", "control":
		return keyboard.ModifierLeftCtrl
	case "shift":
		return keyboard.ModifierLeftShift
	case "alt":
		return keyboard.ModifierLeftAlt
	case "win", "windows", "gui":
		return keyboard.ModifierLeftGUI
	default:
		return keyboard.ModifierNone
	}
}

func stringToMouseButton(str string) mouse.MouseButton {
	lowerStr := strings.ToLower(str)

	switch lowerStr {
	case "left":
		return mouse.ButtonLeft
	case "right":
		return mouse.ButtonRight
	case "middle":
		return mouse.ButtonMiddle
	default:
		return mouse.ButtonNone
	}
}
