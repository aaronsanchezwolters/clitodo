package ui

import "clitodo/pkg/domain"

type TaskAdded struct {
	IsSucces bool
	Item     domain.Task
}

type ErrMsg struct {
	err error
}

type AddTaskTrigger bool
