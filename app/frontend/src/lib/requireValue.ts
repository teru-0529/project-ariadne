// SECTION: Value Validation

// FUNCTION: Public Function
export function requireValue<T>(value: T | null | undefined): T {
  if (value === null || value === undefined) {
    throw new Error("Required value is missing.");
  }

  return value;
}
