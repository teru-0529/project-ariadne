import type TextField from "../../component/field/TextField.svelte";
import type { Validity } from "../validation/validator";
import { Service } from "./service";

// SECTION: Types

// TYPE:
export type ServiceChange = {
  type: "name";
  value: unknown;
};

// SECTION: Service Input

// TYPE:
export class ServiceInput {
  private readonly initialService: Service;
  private readonly idField: TextField;
  private readonly nameField: TextField;

  // FUNCTION: Constructor
  constructor(initialService: Service, idField: TextField, nameField: TextField) {
    this.initialService = initialService;
    this.idField = idField;
    this.nameField = nameField;
  }

  // FUNCTION: Get Values
  getValues(): Service {
    return new Service(this.idField.getValue(), this.nameField.getValue());
  }

  // FUNCTION: Get ID
  getID(): string {
    return this.initialService.id;
  }

  // FUNCTION: Get Changes
  getChanges(): ServiceChange[] {
    const changes: ServiceChange[] = [];
    const values = this.getValues();

    if (values.name !== this.initialService.name) {
      changes.push({
        type: "name",
        value: values.name,
      });
    }

    return changes;
  }

  // FUNCTION: Has Changes
  hasChanges(): boolean {
    return this.getChanges().length > 0;
  }

  // FUNCTION: Validate
  validate(): void {
    this.idField.validate();
    this.nameField.validate();
  }

  // FUNCTION: Get Validity
  getValidity(): Validity {
    const validities = [this.idField.getValidity(), this.nameField.getValidity()];

    if (validities.includes("INVALID")) {
      return "INVALID";
    }

    if (validities.includes("UNKNOWN")) {
      return "UNKNOWN";
    }

    return "VALID";
  }
}
