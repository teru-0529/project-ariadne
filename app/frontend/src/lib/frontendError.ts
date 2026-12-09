// SECTION: Frontend Error

// TYPE:
export class FrontendError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "FrontendError";
  }
}

// SECTION: Error Handling

// TYPE:
type ErrorType = "Frontend" | "Backend" | "Other";

// FUNCTION: Private Function
function getErrorType(error: unknown): ErrorType {
  if (error instanceof FrontendError) {
    return "Frontend";
  }

  if (error instanceof Error) {
    const cause = error.cause;

    if (typeof cause === "object" && cause !== null && "ErrorType" in cause && cause.ErrorType === "Backend") {
      return "Backend";
    }
  }

  return "Other";
}

// FUNCTION: Public Function
export function isProcessedError(error: unknown): boolean {
  return getErrorType(error) !== "Other";
}

// FUNCTION: Public Function
export async function handleError(error: unknown): Promise<string> {
  switch (getErrorType(error)) {
    case "Frontend":
      return (error as FrontendError).message;

    case "Backend":
      return ((error as Error).cause as { Message: string }).Message;

    case "Other":
      // TODO: Log Error instances as ERROR and non-Error values as WARN.
      return "予期しないエラーが発生しました。";
  }
}
