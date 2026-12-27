import { MaxLengthValidator } from "../basic/maxLengthValidator";
import { PatternValidator } from "../basic/patternValidator";
import { ReservedDeviceNameValidator } from "../basic/reservedDeviceNameValidator";
import { CompositeValidator } from "../compositeValidator";

// SECTION: ServiceIDValidator
export class ServiceIDValidator extends CompositeValidator<string> {
  // FUNCTION: Constructor
  constructor() {
    super([
      new MaxLengthValidator(30),
      new PatternValidator(/^[a-z0-9-]+$/, "半角英小文字・数字・ハイフンのみ使用できます。"),
      new PatternValidator(/^[a-z]/, "先頭は半角英小文字にしてください。"),
      new PatternValidator(/[a-z0-9]$/, "末尾は半角英小文字または数字にしてください。"),
      new ReservedDeviceNameValidator(),
    ]);
  }
}
