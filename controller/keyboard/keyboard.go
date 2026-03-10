package keyboard

type KeyModifier uint8

const (
	ModifierNone       KeyModifier = 0x00
	ModifierLeftCtrl   KeyModifier = 0x01
	ModifierLeftShift  KeyModifier = 0x02
	ModifierLeftAlt    KeyModifier = 0x04
	ModifierLeftGUI    KeyModifier = 0x08
	ModifierRightCtrl  KeyModifier = 0x10
	ModifierRightShift KeyModifier = 0x20
	ModifierRightAlt   KeyModifier = 0x40
	ModifierRightGUI   KeyModifier = 0x80
)

type KeyCode uint8

const (
	KeyReserved    KeyCode = 0x00
	KeyA           KeyCode = 0x04
	KeyB           KeyCode = 0x05
	KeyC           KeyCode = 0x06
	KeyD           KeyCode = 0x07
	KeyE           KeyCode = 0x08
	KeyF           KeyCode = 0x09
	KeyG           KeyCode = 0x0A
	KeyH           KeyCode = 0x0B
	KeyI           KeyCode = 0x0C
	KeyJ           KeyCode = 0x0D
	KeyK           KeyCode = 0x0E
	KeyL           KeyCode = 0x0F
	KeyM           KeyCode = 0x10
	KeyN           KeyCode = 0x11
	KeyO           KeyCode = 0x12
	KeyP           KeyCode = 0x13
	KeyQ           KeyCode = 0x14
	KeyR           KeyCode = 0x15
	KeyS           KeyCode = 0x16
	KeyT           KeyCode = 0x17
	KeyU           KeyCode = 0x18
	KeyV           KeyCode = 0x19
	KeyW           KeyCode = 0x1A
	KeyX           KeyCode = 0x1B
	KeyY           KeyCode = 0x1C
	KeyZ           KeyCode = 0x1D
	Key1           KeyCode = 0x1E
	Key2           KeyCode = 0x1F
	Key3           KeyCode = 0x20
	Key4           KeyCode = 0x21
	Key5           KeyCode = 0x22
	Key6           KeyCode = 0x23
	Key7           KeyCode = 0x24
	Key8           KeyCode = 0x25
	Key9           KeyCode = 0x26
	Key0           KeyCode = 0x27
	KeyEnter       KeyCode = 0x28
	KeyEscape      KeyCode = 0x29
	KeyBackspace   KeyCode = 0x2A
	KeyTab         KeyCode = 0x2B
	KeySpace       KeyCode = 0x2C
	KeyMinus       KeyCode = 0x2D
	KeyEqual       KeyCode = 0x2E
	KeyLeftBrace   KeyCode = 0x2F
	KeyRightBrace  KeyCode = 0x30
	KeyBackslash   KeyCode = 0x31
	KeySemicolon   KeyCode = 0x33
	KeyApostrophe  KeyCode = 0x34
	KeyGrave       KeyCode = 0x35
	KeyComma       KeyCode = 0x36
	KeyDot         KeyCode = 0x37
	KeySlash       KeyCode = 0x38
	KeyCapsLock    KeyCode = 0x39
	KeyF1          KeyCode = 0x3A
	KeyF2          KeyCode = 0x3B
	KeyF3          KeyCode = 0x3C
	KeyF4          KeyCode = 0x3D
	KeyF5          KeyCode = 0x3E
	KeyF6          KeyCode = 0x3F
	KeyF7          KeyCode = 0x40
	KeyF8          KeyCode = 0x41
	KeyF9          KeyCode = 0x42
	KeyF10         KeyCode = 0x43
	KeyF11         KeyCode = 0x44
	KeyF12         KeyCode = 0x45
	KeyPrintScreen KeyCode = 0x46
	KeyScrollLock  KeyCode = 0x47
	KeyPause       KeyCode = 0x48
	KeyInsert      KeyCode = 0x49
	KeyHome        KeyCode = 0x4A
	KeyPageUp      KeyCode = 0x4B
	KeyDelete      KeyCode = 0x4C
	KeyEnd         KeyCode = 0x4D
	KeyPageDown    KeyCode = 0x4E
	KeyRightArrow  KeyCode = 0x4F
	KeyLeftArrow   KeyCode = 0x50
	KeyDownArrow   KeyCode = 0x51
	KeyUpArrow     KeyCode = 0x52
	KeyNumLock     KeyCode = 0x53
	KeyKPDivide    KeyCode = 0x54
	KeyKPMultiply  KeyCode = 0x55
	KeyKPMinus     KeyCode = 0x56
	KeyKPPlus      KeyCode = 0x57
	KeyKPEnter     KeyCode = 0x58
	KeyKP1         KeyCode = 0x59
	KeyKP2         KeyCode = 0x5A
	KeyKP3         KeyCode = 0x5B
	KeyKP4         KeyCode = 0x5C
	KeyKP5         KeyCode = 0x5D
	KeyKP6         KeyCode = 0x5E
	KeyKP7         KeyCode = 0x5F
	KeyKP8         KeyCode = 0x60
	KeyKP9         KeyCode = 0x61
	KeyKP0         KeyCode = 0x62
	KeyKPDot       KeyCode = 0x63
)

type KeyboardReport struct {
	Modifier uint8
	Reserved uint8
	Keycode  [6]uint8
}

type Controller struct {
	report KeyboardReport
}

func NewController() *Controller {
	return &Controller{
		report: KeyboardReport{},
	}
}

func (c *Controller) PressKey(key KeyCode, modifier KeyModifier) {
	c.report.Modifier |= uint8(modifier)
	for i := 0; i < 6; i++ {
		if c.report.Keycode[i] == 0 || c.report.Keycode[i] == uint8(key) {
			c.report.Keycode[i] = uint8(key)
			break
		}
	}
}

func (c *Controller) ReleaseKey(key KeyCode, modifier KeyModifier) {
	c.report.Modifier &^= uint8(modifier)
	for i := 0; i < 6; i++ {
		if c.report.Keycode[i] == uint8(key) {
			c.report.Keycode[i] = 0
		}
	}
}

func (c *Controller) PressAndReleaseKey(key KeyCode, modifier KeyModifier) {
	c.PressKey(key, modifier)
	c.ReleaseKey(key, modifier)
}

func (c *Controller) ReleaseAllKeys() {
	c.report = KeyboardReport{}
}

func (c *Controller) GetReport() KeyboardReport {
	return c.report
}

func (c *Controller) SetReport(report KeyboardReport) {
	c.report = report
}

func (c *Controller) TypeString(text string) {
	for _, ch := range text {
		c.TypeChar(ch)
	}
}

func (c *Controller) TypeChar(ch rune) {
	key := c.CharToKeyCode(ch)
	if key == KeyReserved {
		return
	}

	modifier := ModifierNone
	if c.NeedsShift(ch) {
		modifier = ModifierLeftShift
	}

	c.PressAndReleaseKey(key, modifier)
}

func (c *Controller) CharToKeyCode(ch rune) KeyCode {
	lowerCh := toLower(ch)

	switch lowerCh {
	case 'a':
		return KeyA
	case 'b':
		return KeyB
	case 'c':
		return KeyC
	case 'd':
		return KeyD
	case 'e':
		return KeyE
	case 'f':
		return KeyF
	case 'g':
		return KeyG
	case 'h':
		return KeyH
	case 'i':
		return KeyI
	case 'j':
		return KeyJ
	case 'k':
		return KeyK
	case 'l':
		return KeyL
	case 'm':
		return KeyM
	case 'n':
		return KeyN
	case 'o':
		return KeyO
	case 'p':
		return KeyP
	case 'q':
		return KeyQ
	case 'r':
		return KeyR
	case 's':
		return KeyS
	case 't':
		return KeyT
	case 'u':
		return KeyU
	case 'v':
		return KeyV
	case 'w':
		return KeyW
	case 'x':
		return KeyX
	case 'y':
		return KeyY
	case 'z':
		return KeyZ
	case '1':
		return Key1
	case '2':
		return Key2
	case '3':
		return Key3
	case '4':
		return Key4
	case '5':
		return Key5
	case '6':
		return Key6
	case '7':
		return Key7
	case '8':
		return Key8
	case '9':
		return Key9
	case '0':
		return Key0
	case ' ':
		return KeySpace
	case '-':
		return KeyMinus
	case '=':
		return KeyEqual
	case '[':
		return KeyLeftBrace
	case ']':
		return KeyRightBrace
	case '\\':
		return KeyBackslash
	case ';':
		return KeySemicolon
	case '\'':
		return KeyApostrophe
	case '`':
		return KeyGrave
	case ',':
		return KeyComma
	case '.':
		return KeyDot
	case '/':
		return KeySlash
	case '\n':
		return KeyEnter
	case '\t':
		return KeyTab
	case '\b':
		return KeyBackspace
	case '\x1b':
		return KeyEscape
	default:
		return KeyReserved
	}
}

func (c *Controller) NeedsShift(ch rune) bool {
	if isUpper(ch) {
		return true
	}

	switch ch {
	case '!', '@', '#', '$', '%', '^', '&', '*', '(', ')', '_', '+', '{', '}', '|', ':', '"', '~', '<', '>', '?':
		return true
	default:
		return false
	}
}

func toLower(ch rune) rune {
	if ch >= 'A' && ch <= 'Z' {
		return ch + 32
	}
	return ch
}

func isUpper(ch rune) bool {
	return ch >= 'A' && ch <= 'Z'
}
