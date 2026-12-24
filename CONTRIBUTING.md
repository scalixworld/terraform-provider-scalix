# Contributing to `terraform-provider-scalix`

Thank you for helping improve the official Terraform provider for Scalix Cloud.

## Development Workflow

1. Fork the repository and create a feature branch from `main`.
2. Run formatting and tests locally before opening a pull request:
   ```bash
   gofmt -s -w .
   go vet ./...
   go test ./...
   ```
3. Open a pull request against `main` with a clear description of the change and any updated examples or documentation under `docs/` and `examples/`.

## Reporting Bugs & Feature Requests

Please open a GitHub Issue at https://github.com/scalixworld/terraform-provider-scalix/issues with your Terraform version, provider version, and reproduction steps. For security issues, see [SECURITY.md](SECURITY.md).
