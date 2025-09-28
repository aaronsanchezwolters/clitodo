package main

import (
	"clitodo/pkg/domain"
	"clitodo/pkg/repository"
	views "clitodo/pkg/ui"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	db.AutoMigrate(&domain.Task{}, &domain.TaskList{})

	repository := repository.NewGromTaskListRepository(*db)

	p := tea.NewProgram(views.NewMainView(&repository), tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
