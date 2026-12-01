# Satsuma: copyright, additional terms and credits

Satsuma  
Copyright (C) 2026 Miroshka and Mikan  
<https://github.com/getmikan/satsuma>

Satsuma is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License version 3 as published by the Free Software Foundation ([LICENSE](LICENSE)), with the additional terms below. It is distributed WITHOUT ANY WARRANTY; see the GNU General Public License for details.

## Additional terms (GNU GPL v3, section 7)

These terms apply to Satsuma as a whole (the daemon, the module and the app) and to every copy and modified version of it:

1. **Attribution, section 7(b).** Copies and modified versions must keep the copyright notice above and a link to <https://github.com/getmikan/satsuma>, in this file and wherever the program shows its authorship.
2. **No passing off, section 7(c).** A modified version must be clearly marked as changed and as different from the original, and must not be presented as Satsuma or as an official Satsuma release. It must use its own Android application id (not `org.getmikan.satsuma`) and its own module id (not `satsuma`), so that it never installs or updates over the original.
3. **Names and logos, section 7(e).** No rights are granted to the name "Satsuma" or to the Satsuma logo (the mandarin). A modified version must use another name and another logo. See [TRADEMARK.md](TRADEMARK.md).

## Third-party code

- **[Citrus](https://github.com/getmikan/Citrus)**, GPL-3.0, a fork of **[mihomo](https://github.com/MetaCubeX/mihomo)** (GPL-3.0, by MetaCubeX and contributors): the proxy core the module ships and runs.
- **[zashboard](https://github.com/Zephyruso/zashboard)**, MIT, by Zephyruso and contributors: the dashboard the module ships.

The other libraries Satsuma builds with keep their own licenses, listed in `daemon/go.mod`, `app/gradle/libs.versions.toml` and `module/webroot/package.json`.
