import type { Validator } from "../validator";

// SECTION: MaxLengthValidator
export class MaxLengthValidator implements Validator<string> {
  // FUNCTION: Constructor
  constructor(private readonly maxLength: number) {}

  // FUNCTION: Validate
  validate(value: string): string | undefined {
    if ([...value].length > this.maxLength) {
      return `${this.maxLength}文字以内で入力してください。`;
    }

    return undefined;
  }
}
