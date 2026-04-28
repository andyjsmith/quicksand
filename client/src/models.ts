export type Template = {
  id: string
  enabled: boolean
  name: string
  subtitle: string
  description: string
  software: string[]
  icon: string
  created_at: string
  created_by: string
}

export class TemplateAdmin {
  id: string = "";
  enabled: boolean = true;
  name: string = "";
  subtitle: string = "";
  description: string = "";
  software: string[] = [];
  icon: string = "";
  vmid?: number;
  iface: string = "";
  username: string = "";
  password: string = "";
  created_at: string = "";
  created_by: string = "";

  constructor(obj?: Partial<TemplateAdmin>) {
    if (obj) {
      Object.assign(this, obj);
    }
  }
}

// export type TemplateAdmin = {
//   id: string
//   enabled: boolean
//   name: string
//   subtitle: string
//   description: string
//   software: string[]
//   icon: string
//   vmid: number
//   iface: string
//   username: string
//   password: string
//   created_at: string
//   created_by: string
// }

export enum DeploymentStatus {
  UNKNOWN = "unknown",
  DEPLOYING = "deploying",
  RUNNING = "running",
  DELETING = "deleting",
  STARTING = "starting",
  FAILED = "failed",
  STOPPING = "stopping",
  STOPPED = "stopped",
  SUSPENDING = "suspending",
  SUSPENDED = "suspended"
}

export type Deployment = {
  id: string
  user_id: string
  template_id: string
  name: string
  successful: boolean
  completed: boolean
  created_at: string
  status: string
  template_name: string
  template_icon: string
}

export type Error = {
  error: string
}

export type CustomNetwork = {
  id: string
  name: string
  enabled: boolean
}

export type Networks = {
  internet: boolean
  isolated: boolean
  custom: CustomNetwork[]
}

export type EventInfo = {
  id: number
  timestamp: string
  type: number
  type_string: string
  user_id: number
  username: string
  message: string
}

export type Task = {
  id: string
  deployment_id: string
  user_id: string
  upid: string
  vmid: number
  type: string
  stage: string
  progress: number
  start_time: string
}

export enum FileType {
  FileTypeUnknown = 0,
  FileTypeFile = 1,
  FileTypeDirectory = 2
}

export type FileItem = {
  name: string
  size: number
  modified: number
  type: FileType
}
