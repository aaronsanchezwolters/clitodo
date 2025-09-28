package domain

type TaskList struct {
	Id    uint `gorm:"primaryKey"`
	Title string
	Tasks []Task `gorm:"foreignKey:TaskListId"`
}
