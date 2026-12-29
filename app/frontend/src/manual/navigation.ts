// SECTION: Navigation

// TYPE:
export interface Navigation {
  groups: NavigationGroup[];
}

// TYPE:
export interface NavigationGroup {
  title: string;
  pages: NavigationPage[];
}

// TYPE:
export interface NavigationPage {
  title: string;
  pageId: string;
  historyTitle?: string;
}

// FUNCTION: Load navigation
export async function loadNavigation(): Promise<Navigation> {
  const response = await fetch("/manual/navigation.json");

  if (!response.ok) {
    throw new Error(`Failed to load navigation: ${response.status}`);
  }

  return (await response.json()) as Navigation;
}
