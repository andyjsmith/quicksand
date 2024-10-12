package tasks

type TaskStage string

const (
	TaskStageClone   TaskStage = "clone"
	TaskStageStart   TaskStage = "start"
	TaskStageStop    TaskStage = "stop"
	TaskStageDestroy TaskStage = "destroy"
)

type TaskType string

const (
	TaskTypeUnknown TaskType = "unknown"
	TaskTypeDeploy  TaskType = "deploy"
	TaskTypeDestroy TaskType = "destroy"
)
