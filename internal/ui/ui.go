package ui

import (
	"fmt"
	"strings"

	"time"

	"github.com/charmbracelet/lipgloss"
)

var (
	colorPrimary = lipgloss.Color("#00FF87")
	colorDim     = lipgloss.Color("#4D4D4D")
	colorCyan    = lipgloss.Color("#00D7FF")
	colorRed     = lipgloss.Color("#FF5F87")
	colorGreen   = lipgloss.Color("#00FF87")
	colorYellow  = lipgloss.Color("#FFD700")
	colorMuted   = lipgloss.Color("#888888")
	colorWhite   = lipgloss.Color("#FFFFFF")
)

var (
	primary = lipgloss.NewStyle().Foreground(colorPrimary)
	dim     = lipgloss.NewStyle().Foreground(colorDim)
	cyan    = lipgloss.NewStyle().Foreground(colorCyan)
	red     = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	green   = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	yellow  = lipgloss.NewStyle().Foreground(colorYellow).Bold(true)
	bold    = lipgloss.NewStyle().Bold(true)
	muted   = lipgloss.NewStyle().Foreground(colorMuted)
	white   = lipgloss.NewStyle().Foreground(colorWhite).Bold(true)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary).
			Padding(0, 2).
			Width(28)

	titleStyle = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)
)

const asciiArt = `
  ██████╗  █████╗  ██████╗ ██████╗ ██████╗
 ██╔════╝ ██╔══██╗██╔════╝██╔═══██╗██╔══██╗
 ██║  ███╗███████║██║     ██║   ██║██████╔╝
 ██║   ██║██╔══██║██║     ██║   ██║██╔══██╗
 ╚██████╔╝██║  ██║╚██████╗╚██████╔╝██║  ██║
  ╚═════╝ ╚═╝  ╚═╝ ╚═════╝ ╚═════╝ ╚═╝  ╚═╝`

var (
	versionStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("243"))
)

const version = "v1.3.0"
const welcome = "Welcome to Gacor CLI"
const description = "Manage PHP, Nginx, and databases from your terminal"

func Banner() {
	fmt.Println(primary.Render(asciiArt))
	fmt.Println()

	fmt.Println(versionStyle.Render(version))

	fmt.Println()
	fmt.Println()
	fmt.Println(white.Render(welcome))
	fmt.Println(white.Render(description))
	fmt.Println()

	// Tip line below, similar to OpenCode.
	dot := primary.Render("●")
	tipLabel := cyan.Copy().Bold(true).Render("Tip")
	tipText := muted.Render("Run ") + primary.Render("gacor run") + muted.Render(" to start PHP & Nginx · ") + primary.Render("gacor --help") + muted.Render(" for commands")
	fmt.Println(" " + dot + " " + tipLabel + " " + tipText)
	fmt.Println()
}

func Confirm(message string) (bool, error) {
	answer, err := PromptInput(message+" (y/N):", false)
	if err != nil {
		return false, err
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes", nil
}

func Success(msg string) {
	fmt.Println(green.Render("✓ " + msg))
}

func Error(msg string) {
	fmt.Println(red.Render("✗ " + msg))
}

func Info(msg string) {
	fmt.Println(cyan.Render("→ " + msg))
}

func Warn(msg string) {
	fmt.Println(yellow.Render("! " + msg))
}

func Label(label, value string) {
	fmt.Printf("%s %s\n", bold.Render(label+":"), value)
}

func StatusDot(running bool) string {
	if running {
		return green.Render("●")
	}
	return red.Render("●")
}

func Divider() {
	fmt.Println(dim.Render(strings.Repeat("─", 60)))
}

func Info2() string {
	return cyan.Render("→")
}

func Cyan(s string) string {
	return cyan.Render(s)
}

// Run and Stop Command UI
var (
	infoIcon   = lipgloss.NewStyle().Foreground(colorGreen)
	stepStyle  = lipgloss.NewStyle().Bold(true)
	clockStyle = lipgloss.NewStyle().Foreground(colorPrimary)
	utcStyle   = lipgloss.NewStyle().Foreground(colorMuted)
)

// StepTimed displays one log line with a timestamp and UTC offset at the start.
func StepTimed(msg string) {
	clock := time.Now().Format("15:04:05")
	offset := time.Now().Format("-07:00") + " UTC"

	line := clockStyle.Render(clock) + " " + utcStyle.Render(offset)
	ts := lipgloss.NewStyle().Width(22).Render(line)

	fmt.Println(ts + infoIcon.Render("●") + "  " + stepStyle.Render(msg))
}

// StepDetail displays a detail line below StepTimed, aligned with the message column
// (not the timestamp column) by padding the timestamp area with spaces.
func StepDetail(msg string) {
	indent := strings.Repeat(" ", 22+3) // Align with the timestamp width, icon, and spacing.
	fmt.Println(indent + muted.Render(msg))
}

// DatabaseSummary displays a styled result card after a database is installed and running.
func DatabaseSummary(engine, version, host string, port int, dbName, user, password string) {
	header := lipgloss.JoinVertical(
		lipgloss.Center,
		logo(),
		muted.Render(ver()),
	)

	title := green.Render("✓ ") + bold.Render(engine+" "+version+" is ready and running")

	rows := []string{
		title,
		"",
		muted.Render("Host     ") + bold.Render(host),
		muted.Render("Port     ") + bold.Render(fmt.Sprint(port)),
		muted.Render("Database ") + bold.Render(dbName),
		muted.Render("User     ") + bold.Render(user),
	}

	if password == "" {
		rows = append(rows, "", yellow.Render("! No password set — use for local development only"))
	} else {
		rows = append(rows, "", cyan.Render("→ Password is not stored. Save it somewhere safe."))
	}

	body := strings.Join(rows, "\n")
	panelView := panel.Render(body)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		header,
		"",
		panelView,
	)

	fmt.Println(content)
	fmt.Println()
}

func ver() string {
	return version
}
