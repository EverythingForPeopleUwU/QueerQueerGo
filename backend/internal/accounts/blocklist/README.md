# Common password blocklist

The SHA-256 digests are derived from the SecLists copy of the Xato 100,000 common password list. The imported subset contains trimmed, lowercase entries of 12 to 128 characters, which are the entries relevant to the local password minimum. Digests are stored for offline blocklist lookups. Actual user passwords use salted Argon2id.

- [Source list](https://github.com/danielmiessler/SecLists/blob/master/Passwords/Common-Credentials/xato-net-10-million-passwords-100000.txt)
- [SecLists MIT license](LICENSE)
