export type ComposeTarget = {
  composePath: string;
  composePaths?: readonly string[];
  projectName?: string;
  composeProfiles?: readonly string[];
};

export function dockerComposePrefix(target: ComposeTarget, profiles: readonly string[]): string[] {
  const paths = target.composePaths ?? [target.composePath];
  if (paths.length === 0 || paths.some((path) => typeof path !== "string" || path.length === 0)) throw new Error("Compose file inventory is invalid");
  const argv = ["compose"];
  if (target.projectName !== undefined) argv.push("--project-name", requireComposeProjectName(target.projectName));
  for (const profile of [...new Set([...(target.composeProfiles ?? []), ...profiles])]) {
    if (!/^[a-z0-9][a-z0-9_-]{0,62}$/.test(profile)) throw new Error("Compose profile is invalid");
    argv.push("--profile", profile);
  }
  for (const path of paths) argv.push("-f", path);
  return argv;
}

export function requireComposeProjectName(value: unknown): string {
  if (typeof value !== "string" || !/^[a-z0-9][a-z0-9_-]{0,62}$/.test(value)) throw new Error("Compose project name is invalid");
  return value;
}
