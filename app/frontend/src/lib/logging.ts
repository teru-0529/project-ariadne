import { Log } from "../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";

// FUNCTION: Public Function
export async function info(message: string): Promise<void> {
  await writeLog("INFO", message);
}

// FUNCTION: Public Function
export async function warn(message: string): Promise<void> {
  await writeLog("WARN", message);
}

// FUNCTION: Public Function
export async function error(message: string): Promise<void> {
  await writeLog("ERROR", message);
}

// FUNCTION: Private Function
async function writeLog(level: string, message: string): Promise<void> {
  try {
    await Log(level, message);
  } catch {
    // NOTE: Ignore logging failures.
  }
}
