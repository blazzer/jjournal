# Security

## Service passwords and MD5

LiveJournal-code services authenticate with a challenge. The client proves knowledge of the password by sending `md5(challenge + md5(password))`. The protocol never needs the plaintext password after that, but it does need the MD5.

That MD5 is password-equivalent for the service. Anyone who has it can log in. It is also unsalted, so it is cheap to crack offline if it leaks. This site stores it only inside the member's vault, encrypted with a key derived from the member's passphrase. It is not stored under `SECRET_KEY` once a profile exists.

"Remember password" is optional. If it is off, the site keeps only a service session token. When that token expires, the member enters the service password again.

## What a leak exposes

- A copy of the database does not reveal vaulted service passwords. Tokens and cookie signatures still need `SECRET_KEY`.
- A copy of the database plus `SECRET_KEY` reveals unexpired service tokens, not vaulted passwords.
- The operator of the running host can read the database, the keys, and process memory. Signup says so. Mirrored friends-locked posts are stored in plaintext in the database.

## Membership

Signup is limited to handles in a local allowlist file. The file is not part of the repository. A service password does not create an account and does not sign in a profile that already has a passphrase.

## Reporting

Report a vulnerability to the operator contact configured for the deployment. Do not open a public issue with a working exploit or a live credential.
