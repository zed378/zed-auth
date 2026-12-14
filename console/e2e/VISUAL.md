# Workbench visual checks

From `console/`, run `npm run visual:docker` to compare or `npm run visual:update` to regenerate. Docker installs Linux dependencies in its disposable `/app` directory. Keep the image tag in `package.json` and CI aligned with the locked Playwright version. The visual config checks the image metadata before running.

Each group gets a reduced-motion screenshot at 1440, 1200, 900 and 599 px with the default and organization accents. The console has no dark theme. A separate check inspects animation and transition durations, including the open modal and side panel.

CI only compares. A missing image fails. Download `workbench-visual-diffs` from the failed run to inspect changes. A human approves an intentional change by reviewing the images and committing the updated PNGs in `e2e/__screenshots__/` with the change. Remove obsolete PNGs when renaming or deleting groups.
