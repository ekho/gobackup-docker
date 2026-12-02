# GoBackup Engine Configuration Implementation Plan

The operator-owned file in the original plan was superseded by [Compose environment variables](../../../README.md#gobackup-engine-settings).

> **For agentic workers:** Use superpowers:executing-plans for the individual changes. Verify each regression before and after the fix.

The agreed scope adds operator-supplied GoBackup settings, preserves Docker port publication during replacement and recovery, and recognizes three additional credential names. Redis RDB, GCS credential files, and SSH keys use explicit Compose mounts.

1. Exercise the generated YAML through reconciliation. An optional `GOBACKUP_DOCKER_ENGINE_CONFIG` file supplies root `web` and `workdir`. Keep the existing named profiles. Reject unsupported top-level keys, malformed YAML, and an unavailable configured file without replacing the last output. Watch the file through the normal debounce loop. Preserve environment placeholders and document when to restart GoBackup.
2. Exercise replacement and recovery at the Docker boundary, including fixed loopback bindings and an old record. Preserve the Docker SDK's exposed ports, configured bindings, and automatic publication flag. Record them before stopping the old engine. Recover missing port information in an older record while the original container exists.
3. Exercise credential labels for `passphrase`, `client_secret`, and `secret_access_key`. Reuse the existing environment and file paths for these names. Keep `credentials_file` as a regular upstream option.
4. Document configuration and limitations in the README. Run the existing Go checks and an isolated Docker integration test.
