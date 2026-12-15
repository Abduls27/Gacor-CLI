package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ServiceStatus holds data for a service (PHP, Nginx, Redis, or a database) displayed on the status screen.
type ServiceStatus struct {
	Label   string // "PHP", "Nginx", "Redis", "MySQL"
	Version string
	Running bool
	PID     int    // 0 if no PID is available
	Detail  string // Optional, e.g. "127.0.0.1:3306"
}

// ---------- Kartu status untuk output CLI (gacor php/nginx/database/cache) ----------

// StatusBox membungkus isi dengan border berwarna sesuai status running.
func StatusBox(title, content string, running bool) string {
	borderColor := lipgloss.Color("#FF5F87")
	if running {
		borderColor = lipgloss.Color("#00FF87")
	}
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(0, 2).
		Width(28)

	header := muted.Render("/" + title + "─")
	return style.Render(header + "\n" + content)
}

func PrintStatus(phpVersion, nginxVersion string, phpRunning, nginxRunning bool, phpPid, nginxPid int) {
	phpStatus := red.Render("● STOPPED")
	if phpRunning {
		phpStatus = green.Render("● RUNNING") + muted.Render(fmt.Sprintf("  PID: %d", phpPid))
	}
	phpBox := StatusBox("PHP", bold.Render("PHP "+phpVersion)+"\n"+phpStatus, phpRunning)

	nginxStatus := red.Render("● STOPPED")
	if nginxRunning {
		nginxStatus = green.Render("● RUNNING") + muted.Render(fmt.Sprintf("  PID: %d", nginxPid))
	}
	nginxBox := StatusBox("Nginx", bold.Render("Nginx "+nginxVersion)+"\n"+nginxStatus, nginxRunning)

	fmt.Println(lipgloss.JoinHorizontal(lipgloss.Top, phpBox, "  ", nginxBox))
	fmt.Println()
}

func PrintDatabaseStatus(name, version string, port int, running bool) {
	status := red.Render("● STOPPED")
	if running {
		status = green.Render("● RUNNING")
	}
	content := bold.Render(name+" "+version) + "\n" +
		status + "\n" +
		muted.Render(fmt.Sprintf("127.0.0.1:%d", port))
	fmt.Println(StatusBox("Database", content, running))
	fmt.Println()
}

func PrintCacheStatus(version string, port int, running bool, pid int) {
	status := red.Render("● STOPPED")
	if running {
		status = green.Render("● RUNNING") + muted.Render(fmt.Sprintf("  PID: %d", pid))
	}
	content := bold.Render("Redis "+version) + "\n" +
		status + "\n" +
		muted.Render(fmt.Sprintf("127.0.0.1:%d", port))
	fmt.Println(StatusBox("Cache", content, running))
	fmt.Println()
}

// ---------- Layar TUI `gacor status` ----------

type statusModel struct {
	services      []ServiceStatus
	width, height int
	quit          bool
}

func (m statusModel) Init() tea.Cmd { return nil }

func (m statusModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "q", "enter":
			m.quit = true
			return m, tea.Quit
		}
	}
	return m, nil
}

const (
	statusCardWidth  = 30
	statusCardHeight = 5 // 2 border + 3 baris isi (judul, status, PID/detail)
)

func statusCard(s ServiceStatus) string {
	borderColor := lipgloss.Color("#FF5F87")
	dot := red.Render("●")
	state := red.Render("STOPPED")
	if s.Running {
		borderColor = lipgloss.Color("#00FF87")
		dot = green.Render("●")
		state = green.Render("RUNNING")
	}

	// Baris ke-3 selalu ada: PID kalau running, detail kalau ada, selain itu kosong.
	third := " "
	if s.Running && s.PID > 0 {
		third = muted.Render(fmt.Sprintf("PID %d", s.PID))
	} else if s.Detail != "" {
		third = muted.Render(s.Detail)
	}

	name := bold.Render(s.Label)
	if s.Version != "" {
		name += " " + muted.Render(s.Version)
	}

	body := muted.Render("/"+s.Label+"─") + "\n" +
		name + "\n" +
		dot + " " + state + "\n" +
		third

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(0, 2).
		Width(statusCardWidth).
		Height(statusCardHeight).
		Render(body)
}

func (m statusModel) View() string {
	if m.quit {
		return ""
	}

	header := lipgloss.JoinVertical(
		lipgloss.Center,
		logo(),
		muted.Render(version),
		"",
		white.Render("Service Status"),
		muted.Render("Live status of PHP, Nginx, Redis, and database"),
	)

	var cards []string
	for _, s := range m.services {
		cards = append(cards, statusCard(s))
	}

	var rows []string
	for i := 0; i < len(cards); i += 2 {
		if i+1 < len(cards) {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cards[i], "  ", cards[i+1]))
		} else {
			rows = append(rows, cards[i])
		}
	}

	grid := lipgloss.JoinVertical(lipgloss.Center, rows...)

	hints := bright.Render("esc/q/enter") + muted.Render(" close")
	footer := lipgloss.PlaceHorizontal(78, lipgloss.Right, hints)

	mainContent := lipgloss.JoinVertical(
		lipgloss.Center,
		header,
		"",
		grid,
		"",
		footer,
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, mainContent)
}

// ShowStatus menampilkan TUI status layar penuh.
func ShowStatus(services []ServiceStatus) error {
	_, err := tea.NewProgram(
		statusModel{services: services},
		tea.WithAltScreen(),
	).Run()
	return err
}
