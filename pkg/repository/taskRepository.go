package repository

import "clitodo/pkg/domain"

type TaskRepository interface {
	CreateTaskList(taskList domain.TaskList) (domain.TaskList, error)
	GetTaskList() ([]domain.TaskList, error)
	GetTaskByListId(id uint) ([]domain.Task, error)
	CreateTask(task domain.Task) (domain.Task, error)
	DeleteTask(task domain.Task) (bool, error)
	UpdateTask(task domain.Task) (domain.Task, error)
}
