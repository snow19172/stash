# Fork changes

## Automatic scanning and identification paths

- Automatic scanning and identification can be configured for individual paths within a library, rather than only for the library root.
- The file watcher watches each configured auto-scan path, and automatic identification matches files to the most specific configured path.
- Paths must be contained within a configured library. Attempts to configure paths outside all libraries are rejected.
- The settings panel allows paths to be added and removed while retaining each path's scan, identification, and source settings.
