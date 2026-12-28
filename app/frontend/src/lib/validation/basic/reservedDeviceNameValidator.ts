import type { Validator } from "../validator";

// SECTION: ReservedDeviceNameValidator
export class ReservedDeviceNameValidator implements Validator<string> {
  // FUNCTION: Validate
  validate(value: string): string | undefined {
    if (/^(con|prn|aux|nul|com[1-9]|lpt[1-9])$/.test(value)) {
      return "予約デバイス名は使用できません。";
    }

    return undefined;
  }
}
