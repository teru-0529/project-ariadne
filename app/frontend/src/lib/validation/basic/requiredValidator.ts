import type { Validator } from "../validator";

// SECTION: RequiredValidator
export class RequiredValidator implements Validator<string> {
  // FUNCTION: Validate
  validate(value: string): string | undefined {
    if (value.trim().length === 0) {
      return "必須項目です。";
    }

    return undefined;
  }
}
