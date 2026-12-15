# Security policy

## Report a vulnerability

Keep vulnerability details private. If **Report a vulnerability** appears on the [Security tab](https://github.com/anton-fuji/ghatop/security), use it. Otherwise, open a public issue asking only for a private reporting channel. Wait for a private channel before sharing details.

脆弱性の詳細は公開しないでください。非公開の報告フォームがない場合は、Issue で連絡方法だけをお問い合わせください。日本語でも報告できます。

In private, include the affected revision, platform, impact and a minimal reproduction using synthetic data. Remove tokens, session identifiers, private repository names and real job logs. If credentials were exposed, revoke them with the issuing service.

## Running ghatop

- Treat workflow names, job metadata and logs as untrusted input. Review excerpts before sharing them with an agent.
- Use trusted executables for your editor and agent adapter. Check the destination before enabling automatic delivery.
- Test notifications with the [local inbox](examples/README.md). Keep its files private.
