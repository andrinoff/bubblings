package play

import (
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type counter struct {
	n     int
	ticks int
	quit  bool
}

type tickMsg struct{}

func (c counter) Init() tea.Cmd { return nil }

func (c counter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up":
			c.n++
		case "t":
			return c, tea.Tick(10*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
		case "b":
			return c, tea.Batch(func() tea.Msg { return tickMsg{} }, func() tea.Msg { return tickMsg{} })
		case "ctrl+c":
			return c, tea.Quit
		}
	case tickMsg:
		c.ticks++
		return c, tea.Tick(10*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
	}
	return c, nil
}

func (c counter) View() tea.View { return tea.NewView("") }

func TestSimulate(t *testing.T) {
	steps, err := Parse("up up b ctrl+c up")
	if err != nil {
		t.Fatal(err)
	}
	c := Simulate(counter{}, steps).(counter)
	if c.n != 2 {
		t.Errorf("n = %d, want 2 (keys after quit must be ignored)", c.n)
	}
	// The first round unpacks the batch, then two ticks re-arm for the rest
	// of the rounds. Nothing runs after ctrl+c quits.
	if want := 2 * (maxRounds - 1); c.ticks != want {
		t.Errorf("ticks = %d, want %d", c.ticks, want)
	}
}

func TestSimulateTextInput(t *testing.T) {
	ti := textinput.New()
	ti.Focus()
	steps, err := Parse("type:hello backspace paste:!")
	if err != nil {
		t.Fatal(err)
	}
	m := Simulate(inputModel{ti}, steps).(inputModel)
	if got := m.ti.Value(); got != "hell!" {
		t.Errorf("value = %q, want %q", got, "hell!")
	}
}

type inputModel struct{ ti textinput.Model }

func (m inputModel) Init() tea.Cmd { return textinput.Blink }
func (m inputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.ti, cmd = m.ti.Update(msg)
	return m, cmd
}
func (m inputModel) View() tea.View { return tea.NewView(m.ti.View()) }

func TestParse(t *testing.T) {
	steps, err := Parse("q space ctrl+c shift+tab click:3,1 size:40x10")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range steps {
		switch msg := s[0].(type) {
		case tea.KeyPressMsg:
			got = append(got, msg.String())
		case tea.MouseClickMsg:
			got = append(got, msg.String())
		case tea.WindowSizeMsg:
			got = append(got, "size")
		}
	}
	if want := "q space ctrl+c shift+tab left size"; strings.Join(got, " ") != want {
		t.Errorf("got %q, want %q", strings.Join(got, " "), want)
	}
	if _, err := Parse("hyper+x"); err == nil {
		t.Error("expected an error for an unknown modifier")
	}
}

type logModel struct{ log []string }

type stepMsg string

func step(name string, d time.Duration) tea.Cmd {
	return func() tea.Msg { time.Sleep(d); return stepMsg(name) }
}

func (m logModel) Init() tea.Cmd { return nil }
func (m logModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case stepMsg:
		m.log = append(m.log, string(msg))
	case tea.KeyPressMsg:
		m.log = append(m.log, msg.String())
		switch msg.String() {
		case "s":
			return m, tea.Sequence(step("slow", 50*time.Millisecond), step("fast", 0), tea.Quit, step("never", 0))
		case "b":
			return m, tea.Batch(step("slow", 100*time.Millisecond), tea.Quit)
		case "q":
			return m, tea.Quit
		}
	}
	return m, nil
}
func (m logModel) View() tea.View { return tea.NewView(strings.Join(m.log, " ")) }

func TestSimulateQuit(t *testing.T) {
	for script, want := range map[string]string{
		"s x":      "s slow fast",
		"b x":      "b",
		"type:aqb": "a q",
	} {
		steps, err := Parse(script)
		if err != nil {
			t.Fatal(err)
		}
		if got := Simulate(logModel{}, steps).View().Content; got != want {
			t.Errorf("%s: got %q, want %q", script, got, want)
		}
	}
}
