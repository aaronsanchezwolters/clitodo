package ui

import (
	"clitodo/pkg/domain"
	"clitodo/pkg/repository"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ViewID int

const (
	View1Const ViewID = iota
	View2Const
)

type MainView struct {
	tabs        []domain.TaskList
	activeTab   int
	currentView ViewID
	boardScreen tea.Model
	view1       tea.Model
	view2       tea.Model
	KeyMap      KeyMap
	repository  repository.TaskRepository
}

func NewMainView(repository repository.TaskRepository) tea.Model {

	taskList, err := repository.GetTaskList()
	if err != nil {
		panic("error")
	}

	if len(taskList) == 0 {
		defaultBoard, err := repository.CreateTaskList(domain.TaskList{
			Title: "DefaultTask",
		})
		if err != nil {
			panic(err)
		}

		taskList = append(taskList, defaultBoard)
	}

	return MainView{
		taskList,
		0,
		0,
		NewBoardScreen(repository),
		NewListScreen(repository, 0),
		nil,
		DefaultKeyMap(),
		repository,
	}
}

func (m MainView) Init() tea.Cmd {
	return m.boardScreen.Init()
}

func (m MainView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, m.KeyMap.ForceQuit) {
			return m, tea.Quit
		}

	case AddTaskTrigger:
		m.view2 = NewAddTaskScreen()
		m.currentView = View2Const
	case TaskAdded:
		m.currentView = View1Const
	}

	var cmd tea.Cmd

	m.boardScreen, cmd = m.boardScreen.Update(msg)

	switch m.currentView {
	case View1Const:
		m.view1, cmd = m.view1.Update(msg)
	case View2Const:
		m.view2, cmd = m.view2.Update(msg)
	}

	return m, cmd
}

// The main view, which just calls the appropriate sub-view
func (m MainView) View() string {
	menu := m.boardScreen.View()

	var content string

	switch m.currentView {
	case View1Const:
		content = m.view1.View()
	case View2Const:
		content = m.view2.View()
	default:
		content = "Unknown view"
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, menu, columnGap.Render(""), content)
}
