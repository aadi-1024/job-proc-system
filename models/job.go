package models

type Job struct {
	Id       int    `json:"id" gorm:"primaryKey;autoincrement"`
	ProcTime int    `json:"proc_time"`
	Message  string `json:"message"`
	Status   string `json:"status"`
}
