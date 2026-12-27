import type TextField from "../../component/field/TextField.svelte";
import { Service } from "./service";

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
}
