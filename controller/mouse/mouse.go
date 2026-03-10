package mouse

type MouseButton uint8

const (
	ButtonNone   MouseButton = 0x00
	ButtonLeft   MouseButton = 0x01
	ButtonRight  MouseButton = 0x02
	ButtonMiddle MouseButton = 0x04
)

type MouseReport struct {
	Buttons uint8
	X       int8
	Y       int8
	Wheel   int8
}

type Controller struct {
	report MouseReport
}

func NewController() *Controller {
	return &Controller{
		report: MouseReport{},
	}
}

func (c *Controller) PressButton(button MouseButton) {
	c.report.Buttons |= uint8(button)
}

func (c *Controller) ReleaseButton(button MouseButton) {
	c.report.Buttons &^= uint8(button)
}

func (c *Controller) Move(x, y int8) {
	c.report.X = x
	c.report.Y = y
}

func (c *Controller) Scroll(delta int8) {
	c.report.Wheel = delta
}

func (c *Controller) Reset() {
	c.report = MouseReport{}
}

func (c *Controller) GetReport() MouseReport {
	return c.report
}

func (c *Controller) SetReport(report MouseReport) {
	c.report = report
}
