import * as backup from "./backup"
import * as deployment from "./deployment.ts"
import * as event from "./event.ts"
import * as agent from "./agent.ts"
import * as network from "./network.ts"
import * as task from "./task.ts"
import * as template from "./template.ts"

export const api = {
  backup,
  deployment,
  event,
  agent,
  network,
  task,
  template
};