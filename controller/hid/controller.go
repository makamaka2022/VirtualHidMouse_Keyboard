package hid

import (
	"fmt"
	"keyboard-controller/keyboard"
	"keyboard-controller/mouse"
	"keyboard-controller/serial"
	"time"
)

const (
	HID_CMD_KEYBOARD = 0x01
	HID_CMD_MOUSE    = 0x02
)

type Controller struct {
	serialPort   *serial.Port
	keyboardCtrl *keyboard.Controller
	mouseCtrl    *mouse.Controller
	connected    bool
}

func NewController() *Controller {
	return &Controller{
		keyboardCtrl: keyboard.NewController(),
		mouseCtrl:    mouse.NewController(),
		connected:    false,
	}
}

func (c *Controller) Connect(portName string) error {
	config := serial.Config{
		PortName:     portName,
		BaudRate:     115200,
		ReadTimeout:  100 * time.Millisecond,
		WriteTimeout: 100 * time.Millisecond,
	}

	port, err := serial.Open(config)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", portName, err)
	}

	c.serialPort = port
	c.connected = true
	fmt.Printf("Connected to %s\n", portName)
	return nil
}

func (c *Controller) Disconnect() {
	if c.connected {
		c.serialPort.Close()
		c.connected = false
		fmt.Println("Disconnected")
	}
}

func (c *Controller) IsConnected() bool {
	return c.connected
}

func (c *Controller) SendKeyboardReport(report keyboard.KeyboardReport) error {
	if !c.connected {
		return fmt.Errorf("not connected to device")
	}

	buffer := make([]byte, 8)
	buffer[0] = HID_CMD_KEYBOARD
	buffer[1] = report.Modifier
	buffer[2] = report.Reserved
	copy(buffer[3:], report.Keycode[:])

	fmt.Printf("Sending: %02X %02X %02X %02X %02X %02X %02X %02X\n",
		buffer[0], buffer[1], buffer[2], buffer[3], buffer[4], buffer[5], buffer[6], buffer[7])

	_, err := c.serialPort.Write(buffer)
	if err != nil {
		return fmt.Errorf("failed to send keyboard report: %w", err)
	}

	return nil
}

func (c *Controller) SendKeyPress(key keyboard.KeyCode, modifier keyboard.KeyModifier) error {
	report := keyboard.KeyboardReport{
		Modifier: uint8(modifier),
		Reserved: 0,
	}
	report.Keycode[0] = uint8(key)

	return c.SendKeyboardReport(report)
}

func (c *Controller) SendKeyRelease(key keyboard.KeyCode, modifier keyboard.KeyModifier) error {
	report := keyboard.KeyboardReport{
		Modifier: uint8(modifier),
		Reserved: 0,
	}

	return c.SendKeyboardReport(report)
}

func (c *Controller) SendKeyStroke(key keyboard.KeyCode, modifier keyboard.KeyModifier) error {
	if err := c.SendKeyPress(key, modifier); err != nil {
		return err
	}

	time.Sleep(50 * time.Millisecond)

	if err := c.SendKeyRelease(key, modifier); err != nil {
		return err
	}

	return nil
}

func (c *Controller) SendTypeString(text string) error {
	for _, ch := range text {
		key := c.keyboardCtrl.CharToKeyCode(ch)
		if key == keyboard.KeyReserved {
			continue
		}

		modifier := keyboard.ModifierNone
		if c.keyboardCtrl.NeedsShift(ch) {
			modifier = keyboard.ModifierLeftShift
		}

		if err := c.SendKeyStroke(key, modifier); err != nil {
			return err
		}

		time.Sleep(30 * time.Millisecond)
	}

	return nil
}

func (c *Controller) SendReleaseAll() error {
	report := keyboard.KeyboardReport{}
	return c.SendKeyboardReport(report)
}

func (c *Controller) SendMouseReport(report mouse.MouseReport) error {
	if !c.connected {
		return fmt.Errorf("not connected to device")
	}

	buffer := make([]byte, 5)
	buffer[0] = HID_CMD_MOUSE
	buffer[1] = report.Buttons
	buffer[2] = uint8(report.X)
	buffer[3] = uint8(report.Y)
	buffer[4] = uint8(report.Wheel)

	fmt.Printf("Sending: %02X %02X %02X %02X %02X\n",
		buffer[0], buffer[1], buffer[2], buffer[3], buffer[4])

	_, err := c.serialPort.Write(buffer)
	if err != nil {
		return fmt.Errorf("failed to send mouse report: %w", err)
	}

	return nil
}

func (c *Controller) SendMouseMove(x, y int8) error {
	report := mouse.MouseReport{
		Buttons: 0,
		X:       x,
		Y:       y,
		Wheel:   0,
	}

	return c.SendMouseReport(report)
}

func (c *Controller) SendMouseClick(button mouse.MouseButton) error {
	report := mouse.MouseReport{
		Buttons: uint8(button),
		X:       0,
		Y:       0,
		Wheel:   0,
	}

	if err := c.SendMouseReport(report); err != nil {
		return err
	}

	time.Sleep(50 * time.Millisecond)

	report.Buttons = 0
	return c.SendMouseReport(report)
}

func (c *Controller) SendMousePress(button mouse.MouseButton) error {
	report := mouse.MouseReport{
		Buttons: uint8(button),
		X:       0,
		Y:       0,
		Wheel:   0,
	}

	return c.SendMouseReport(report)
}

func (c *Controller) SendMouseRelease(button mouse.MouseButton) error {
	report := mouse.MouseReport{
		Buttons: 0,
		X:       0,
		Y:       0,
		Wheel:   0,
	}

	return c.SendMouseReport(report)
}

func (c *Controller) SendMouseScroll(delta int8) error {
	report := mouse.MouseReport{
		Buttons: 0,
		X:       0,
		Y:       0,
		Wheel:   delta,
	}

	return c.SendMouseReport(report)
}
