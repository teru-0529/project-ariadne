// TYPE:
export type AriadneStatus = "Managed" | "Unmanaged" | "Unknown";

// TYPE:
export type ReferenceType = "Branch" | "Tag" | "Commit" | "Unknown";

// TYPE:
export type ChangeStatus = "Unchanged" | "Changed" | "Unknown";

// TYPE:
type RepositoryState =
  | {
      ariadneStatus: "Managed";
      repositoryInfo: RepositoryInfo;
    }
  | {
      ariadneStatus: "Unmanaged" | "Unknown";
      repositoryInfo: null;
    };

// SECTION: AriadneContext

// TYPE:
export class AriadneContext {
  readonly workspacePath: string;
  readonly defaultServiceID: string;
  readonly activeServiceID: string;
  private readonly repositoryState: Readonly<RepositoryState>;

  // FUNCTION: Constructor
  constructor(
    workspacePath: string,
    defaultServiceID: string,
    activeServiceID: string,
    repositoryState: RepositoryState,
  ) {
    this.workspacePath = workspacePath;
    this.defaultServiceID = defaultServiceID;
    this.activeServiceID = activeServiceID;
    this.repositoryState = { ...repositoryState };
  }

  // FUNCTION: Get Ariadne Status
  get ariadneStatus(): AriadneStatus {
    return this.repositoryState.ariadneStatus;
  }

  // FUNCTION: Get Repository Info
  getRepositoryInfo(): RepositoryInfo {
    if (this.repositoryState.ariadneStatus !== "Managed") {
      throw new Error("Repository information is not available.");
    }
    return this.repositoryState.repositoryInfo;
  }
}

// SECTION: RepositoryInfo

// TYPE:
export class RepositoryInfo {
  readonly repositoryPath: string;
  private readonly referenceType: ReferenceType;
  private readonly referenceNames: string;
  private readonly changeStatus: ChangeStatus;

  // FUNCTION: Constructor
  constructor(
    repositoryPath: string,
    referenceType: ReferenceType,
    referenceNames: string,
    changeStatus: ChangeStatus,
  ) {
    this.repositoryPath = repositoryPath;
    this.referenceType = referenceType;
    this.referenceNames = referenceNames;
    this.changeStatus = changeStatus;
  }

  // FUNCTION: Check Reference Availability
  hasReference(): boolean {
    return this.referenceType !== "Unknown";
  }

  // FUNCTION: Get Reference
  getReference(): string {
    if (!this.hasReference()) {
      return "参照情報の取得失敗";
    }
    return `${this.referenceType}: ${this.referenceNames}`;
  }

  // FUNCTION: Check Change Status Availability
  hasChangeStatus(): boolean {
    return this.changeStatus !== "Unknown";
  }

  // FUNCTION: Get Change Status
  getChangeStatus(): string {
    switch (this.changeStatus) {
      case "Unchanged":
        return "コミット済みの設計データと一致";
      case "Changed":
        return "コミット済みの設計データと不一致";
      case "Unknown":
        return "変更状態の取得失敗";
    }
  }
}
