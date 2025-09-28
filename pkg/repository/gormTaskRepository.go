package repository

import (
	"clitodo/pkg/domain"

	"gorm.io/gorm"
)

type GromTaskRepository struct {
	db gorm.DB
}

func NewGromTaskListRepository(db gorm.DB) GromTaskRepository {
	return GromTaskRepository{
		db: db,
	}
}

func (r *GromTaskRepository) CreateTaskList(taskList domain.TaskList) (domain.TaskList, error) {
	result := r.db.Create(&taskList)
	if result.Error != nil {
		return domain.TaskList{}, result.Error
	}

	return taskList, nil
}

func (r *GromTaskRepository) GetTaskList() ([]domain.TaskList, error) {
	var taskLists []domain.TaskList
	result := r.db.Find(&taskLists)
	if result.Error != nil {
		return nil, result.Error
	}

	return taskLists, nil
}

func (r *GromTaskRepository) GetTaskByListId(id uint) ([]domain.Task, error) {
	var tasks []domain.Task
	result := r.db.Where("task_list_id = ?", id).Find(&tasks)
	if result.Error != nil {
		return nil, result.Error
	}

	return tasks, nil
}

func (r *GromTaskRepository) CreateTask(task domain.Task) (domain.Task, error) {
	result := r.db.Create(&task)
	if result.Error != nil {
		return domain.Task{}, result.Error
	}

	return task, nil
}

func (r *GromTaskRepository) DeleteTask(task domain.Task) (bool, error) {
	result := r.db.Delete(&task)
	if result.Error != nil {
		return false, result.Error
	}

	return true, nil
}

func (r *GromTaskRepository) UpdateTask(task domain.Task) (domain.Task, error) {
	result := r.db.Save(&task)
	if result.Error != nil {
		return domain.Task{}, result.Error
	}

	return task, nil
}
