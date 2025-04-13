package tasks

type TaskStage string

const (
	TaskStageNone    TaskStage = ""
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
	TaskTypeStart   TaskType = "start"
	TaskTypeStop    TaskType = "stop"
	TaskTypeSuspend TaskType = "suspend"
	TaskTypeRestart TaskType = "restart"
)
