# Security Policy

本项目仅提供技术参考，不构成安全合规承诺或专业安全服务。生产使用前请自行进行安全评估、渗透测试、依赖审计和合规审查。

## Sensitive Files

Do not commit runtime secrets or generated data:

- `config.json`
- `data/`
- database files
- `.dsn` files
- API keys, auth codes, payment keys, SMTP passwords, JWT secrets

## Before Publishing

Run a secret scan before pushing to a public repository. At minimum, search for real domains, IPs, PID values, API keys, auth codes, payment keys and passwords.

## Reporting

If you publish this project, add a security contact here for vulnerability reports.
