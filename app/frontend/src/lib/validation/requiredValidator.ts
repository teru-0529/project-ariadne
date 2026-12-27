// SECTION: RequiredValidator
export class RequiredValidator {
  // FUNCTION: Validate
  validate(value: string): boolean {
    return value.trim().length > 0;
  }

  // FUNCTION: Get Message
  getMessage(): string {
    return "必須項目です。";
  }
}
