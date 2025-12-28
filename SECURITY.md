# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| latest  | :white_check_mark: |

## Reporting a Vulnerability

If you discover a security vulnerability, please report it by emailing the maintainers directly rather than opening a public issue.

Please include:

- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)

We will respond within 48 hours and work with you to understand and address the issue.

## Security Considerations

doppelgoner is designed with safety in mind:

- **Default to trash**: Files are moved to trash by default, not permanently deleted
- **Validation**: At least one copy of each file must be kept
- **Path validation**: Paths are validated before operations
- **Privilege warnings**: Warns when running as root/Administrator

However, users should be aware:

- Running with `--follow-symlinks` may traverse outside intended directories
- The delete action (`d`) permanently removes files
- Always review actions before applying them
