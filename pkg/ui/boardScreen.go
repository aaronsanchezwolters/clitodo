package ui

import (
	"clitodo/pkg/domain"
	"clitodo/pkg/repository"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	// Styles
	tabWidth        = 20
	tabStyle        = lipgloss.NewStyle().Padding(0, 1)
	activeTabStyle  = tabStyle.Copy().Bold(true).Foreground(lipgloss.Color("2"))
	columnGap       = lipgloss.NewStyle().PaddingLeft(1)
	leftColumnStyle = lipgloss.NewStyle().Width(tabWidth)
)

type BoardView struct {
	activeTab  int
	Tabs       []domain.TaskList
	keyMap     KeyMap
	repository repository.TaskRepository
	err        error
}

type dataLoadedMsg []domain.TaskList

func NewBoardScreen(repo repository.TaskRepository) tea.Model {
	return &BoardView{
		activeTab:  0,
		keyMap:     DefaultKeyMap(),
		repository: repo,
	}
}

func (m BoardView) Init() tea.Cmd {
	return func() tea.Msg {
		data, err := m.repository.GetTaskList()
		if err != nil {
			return ErrMsg{err}
		}
		return dataLoadedMsg(data)
	}
}

func (m BoardView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, m.keyMap.ToggleMenu) {
			if m.activeTab < len(m.Tabs)-1 {
				m.activeTab++
			} else {
				m.activeTab = 0
			}
		}
	case dataLoadedMsg:
		m.Tabs = msg
	case ErrMsg:
		m.err = msg.err
	}
	return m, nil
}

func (m BoardView) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v", m.err)
	}

	var tabList strings.Builder
	for i, tab := range m.Tabs {
		if i == m.activeTab {
			tabList.WriteString(activeTabStyle.Render("> " + tab.Title))
		} else {
			tabList.WriteString(tabStyle.Render("  " + tab.Title))
		}
		tabList.WriteRune('\n')
	}
	return leftColumnStyle.Render(tabList.String())
}
