# Security policy

## Report a vulnerability

Keep vulnerability details private. If **Report a vulnerability** appears on the [Security tab](https://github.com/anton-fuji/ghatop/security), use it. Otherwise, open a public issue asking only for a private reporting channel. Wait for a private channel before sharing details.

脆弱性の詳細は公開しないでください。非公開の報告フォームがない場合は、Issue で連絡方法だけをお問い合わせください。日本語でも報告できます。

In private, include the affected revision, platform, impact and a minimal reproduction using synthetic data. Remove tokens, session identifiers, private repository names and real job logs. If credentials were exposed, revoke them with the issuing service.

## Automated checks

The [Security workflow](.github/workflows/security.yml) runs on pull requests, pushes to `main`, and weekly. You can also start it manually.

- `govulncheck` checks for reachable Go vulnerabilities.
- Trivy fails the job for HIGH or CRITICAL vulnerabilities and for suspected secrets at any severity. Investigate secrets privately with `trivy fs --scanners secret .`. Never paste matches into issues or CI logs. Dependency licenses are listed for review.
- GitHub code scanning receives Trivy vulnerability results and CodeQL analyses of Go and GitHub Actions. The workflow badge shows execution status. Review CodeQL alerts separately.

When updating Trivy, update both `VERSION` and the Linux 64-bit archive's `SHA256` in the workflow. Verify the digest against the [official release](https://github.com/aquasecurity/trivy/releases).

## Running ghatop

- Treat workflow names, job metadata and logs as untrusted input. Review excerpts before sharing them with an agent.
- Use trusted executables for your editor and agent adapter. Check the destination before enabling automatic delivery.
- Test notifications with the [local inbox](examples/README.md). Keep its files private.
