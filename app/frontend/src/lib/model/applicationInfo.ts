// SECTION: ApplicationInfo

// TYPE:
export class ApplicationInfo {
  private readonly appVersion: string;
  private readonly releaseDate: string;
  private readonly schemaVersion: string;
  private readonly environment: string;

  // FUNCTION: Constructor
  constructor(appVersion: string, releaseDate: string, schemaVersion: string, environment: string) {
    this.appVersion = appVersion;
    this.releaseDate = releaseDate;
    this.schemaVersion = schemaVersion;
    this.environment = environment;
  }

  // FUNCTION: Get Version
  getVersion(): Version {
    return new Version(this.appVersion, this.releaseDate, this.schemaVersion);
  }

  // FUNCTION: Get Copyright
  getCopyright(): string {
    const startYear = "2026";
    const releaseYear = this.releaseDate.slice(0, 4);
    const years = startYear === releaseYear ? startYear : `${startYear}-${releaseYear}`;

    return `© ${years} PROJECT ARIADNE`;
  }

  // FUNCTION: Check Development Environment
  isDev(): boolean {
    return this.environment === "Dev";
  }
}

// SECTION: Version

// TYPE:
export class Version {
  readonly appVersion: string;
  readonly releaseDate: string;
  readonly schemaVersion: string;

  // FUNCTION: Constructor
  constructor(appVersion: string, releaseDate: string, schemaVersion: string) {
    this.appVersion = appVersion;
    this.releaseDate = releaseDate;
    this.schemaVersion = schemaVersion;
  }
}
