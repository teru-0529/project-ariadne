import type { Validator } from "./validator";

// SECTION: CompositeValidator
export class CompositeValidator<T> implements Validator<T> {
  // FUNCTION: Constructor
  constructor(private readonly validators: Validator<T>[]) {}

  // FUNCTION: Validate
  validate(value: T): string | undefined {
    for (const validator of this.validators) {
      const message = validator.validate(value);

      if (message !== undefined) {
        return message;
      }
    }

    return undefined;
  }
}
