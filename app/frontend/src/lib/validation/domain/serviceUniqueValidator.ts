import type { Validator } from "../validator";

// SECTION: Service Unique Validator

// TYPE:
export class ServiceUniqueValidator implements Validator<string> {
  // FUNCTION: Constructor
  constructor(private readonly existingIDs: string[]) {}

  // FUNCTION: Validate
  validate(value: string): string | undefined {
    if (this.existingIDs.includes(value)) {
      return "既に使用されているIDです。";
    }

    return undefined;
  }
}
