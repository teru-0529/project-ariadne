import type { Validator } from "../validator";

// SECTION: ControlCharacterValidator
export class ControlCharacterValidator implements Validator<string> {
  // FUNCTION: Validate
  validate(value: string): string | undefined {
    if (/[\p{Cc}\u2028\u2029]/u.test(value)) {
      return "改行・制御文字は使用できません。";
    }

    return undefined;
  }
}
