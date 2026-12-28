import type { paths } from "./contract";
import Ajv2020 from "ajv/dist/2020.js";
import addFormats from "ajv-formats";
import spec from "./openapi.json" with { type: "json" };

type Task = paths["/api/tasks/{id}"]["get"]["responses"][200]["content"]["application/json"];
const ajv = new Ajv2020({ allErrors: true });
addFormats(ajv);
const isTask = ajv.compile<Task>(spec.components.schemas.Task);

export function label(task: Task): string {
  return "#" + task.id + " · " + task.title;
}

export function decodeTask(input: unknown): Task {
  if (!isTask(input)) throw new Error(ajv.errorsText(isTask.errors));
  return input;
}
