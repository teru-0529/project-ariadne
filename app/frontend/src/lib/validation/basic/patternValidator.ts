import type { Validator } from "../validator";

// SECTION: PatternValidator
export class PatternValidator implements Validator<string> {
  // FUNCTION: Constructor
  constructor(
    private readonly pattern: RegExp,
    private readonly message: string,
  ) {}

  // FUNCTION: Validate
  validate(value: string): string | undefined {
    if (!this.pattern.test(value)) {
      return this.message;
    }

    return undefined;
  }
}
