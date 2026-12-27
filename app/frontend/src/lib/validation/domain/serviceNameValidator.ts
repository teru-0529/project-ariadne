import { ControlCharacterValidator } from "../basic/controlCharacterValidator";
import { MaxLengthValidator } from "../basic/maxLengthValidator";
import { CompositeValidator } from "../compositeValidator";

// SECTION: ServiceNameValidator
export class ServiceNameValidator extends CompositeValidator<string> {
  // FUNCTION: Constructor
  constructor() {
    super([new MaxLengthValidator(50), new ControlCharacterValidator()]);
  }
}
