package domain

type Task struct {
	Id uint `gorm:"primaryKey"`

	TaskListId    uint
	ItemTitle     string
	Type          string
	ItemCompleted bool
}

func NewItem(title string) Task    { return Task{ItemTitle: title} }
func (i Task) Completed() bool     { return i.ItemCompleted }
func (i Task) Title() string       { return i.ItemTitle }
func (i Task) FilterValue() string { return i.ItemTitle }
