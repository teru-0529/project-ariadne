// SECTION: Types

// TYPE:
export const OperationStatus = {
  Success: "success",
  Error: "error",
} as const;

export type OperationStatus = (typeof OperationStatus)[keyof typeof OperationStatus];

// TYPE:
export type OperationResultCallback = (status: OperationStatus, message: string) => void;
