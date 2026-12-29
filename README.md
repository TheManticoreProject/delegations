![Delegations, part of The Manticore Project](./.github/banner.png)

<p align="center">
      Audit, monitor, and manage Kerberos delegations in Active Directory.
      <br>
      <a href="https://github.com/TheManticoreProject/delegations/actions/workflows/commit.yaml" title="Build on commit"><img alt="Build on commit" src="https://github.com/TheManticoreProject/delegations/actions/workflows/commit.yaml/badge.svg"></a>
      <img alt="GitHub release (latest by date)" src="https://img.shields.io/github/v/release/TheManticoreProject/delegations">
      <img alt="Go Report Card" src="https://goreportcard.com/badge/github.com/TheManticoreProject/delegations">
      <a href="https://twitter.com/intent/follow?screen_name=podalirius_" title="Follow"><img src="https://img.shields.io/twitter/follow/podalirius_?label=Podalirius&style=social"></a>
      <a href="https://www.youtube.com/c/Podalirius_?sub_confirmation=1" title="Subscribe"><img alt="YouTube Channel Subscribers" src="https://img.shields.io/youtube/channel/subscribers/UCF_x5O7CSfr82AfNVTKOv_A?style=social"></a>
      <br>
</p>

## Features

- [x] Audit mode:
  - [x] Audit existing unconstrained delegations
  - [x] Audit existing constrained delegations with or without protocol transition
  - [x] Audit existing resource-based constrained delegations
- [x] Add mode:
  - [x] Add new unconstrained delegations
  - [x] Add new constrained delegations with or without protocol transition
  - [x] Add new resource-based constrained delegations
- [x] Find mode:
  - [x] Find unconstrained delegations
  - [x] Find constrained delegations with or without protocol transition
  - [x] Find resource-based constrained delegations
- [x] Clear mode:
  - [x] Clear existing unconstrained delegations
  - [x] Clear existing constrained delegations with or without protocol transition
  - [x] Clear existing resource-based constrained delegations
- [x] Remove mode:
  - [x] Remove existing unconstrained delegations
  - [x] Remove existing constrained delegations with or without protocol transition
  - [x] Remove existing resource-based constrained delegations
- [x] Monitor mode:
  - [x] Monitor modifications of all types of delegations in real-time
- [x] Protocol transition mode:
  - [x] Add protocol transition on a constrained delegation
  - [x] Remove protocol transition on a constrained delegation

## Installation

Build from source with Go 1.25 or newer.

```sh
git clone https://github.com/TheManticoreProject/delegations.git
cd delegations
go build -o manticore-delegations .
```

On Windows, use `go build -o manticore-delegations.exe .`. Download prebuilt binaries
from [GitHub Releases](https://github.com/TheManticoreProject/delegations/releases).
New release assets use `manticore-delegations-<os>-<arch>` with an `.exe` extension on
Windows. Releases through `v1.1.0` use the `Delegations-` prefix.

## Usage

The first positional argument selects the mode.

```text
$ ./manticore-delegations --help
manticore-delegations - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.1

Usage: manticore-delegations <add|audit|clear|find|monitor|remove>

   add      Add a constrained, unconstrained, or resource-based constrained delegation to a computer, user or group.
   audit    Audit constrained, unconstrained, and resource-based constrained delegations in Active Directory.
   clear    Clear a constrained, unconstrained, or resource-based constrained delegation from a computer, user or group.
   find     Find a constrained, unconstrained, or resource-based constrained delegation from a computer, user or group.
   monitor  Monitor constrained, unconstrained, and resource-based constrained delegations in Active Directory.
   remove   Remove a constrained, unconstrained, or resource-based constrained delegation from a computer, user or group.
```

`add`, `clear`, `find`, and `remove` take a second positional argument for the
operation or delegation type. For example, `./manticore-delegations find constrained --help`
shows the flags for a constrained delegation search.

For password authentication without Kerberos, use `--use-ldaps --ldap-port 636`
and a domain controller certificate trusted by your system. Set the `DELEGATIONS_PASSWORD`
environment variable before running the examples below.

<details>
<summary><code>add --help</code></summary>

```text
$ ./manticore-delegations add --help
manticore-delegations - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.1

Usage: manticore-delegations add <constrained|protocoltransition|rbcd|unconstrained>

   constrained         Add a constrained delegation to a computer, user or group.
   protocoltransition  Add a protocol transition to a computer, user or group.
   rbcd                Add a resource-based delegation to a computer, user or group.
   unconstrained       Add a unconstrained delegation to a computer, user or group.
```

</details>

<details>
<summary><code>audit --help</code></summary>

```text
$ ./manticore-delegations audit --help
manticore-delegations - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.1

Usage: manticore-delegations audit --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] [--distinguished-name <string>] [--ignore-legitimate] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. Use LDAPS for a simple bind. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug                           Debug mode. (default: false)
    -D, --distinguished-name <string> Distinguished name of the computer, user or group to audit for delegations. (default: "")
    -I, --ignore-legitimate           Ignore legitimate unconstrained delegations, keep only suspicious ones. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> Port number to connect to LDAP server. (default: 389)
    -L, --use-ldaps             Use LDAP over TLS. Specify the LDAPS port (usually 636). (default: false)
    -k, --use-kerberos          Use Kerberos authentication. (default: false)
```

</details>

<details>
<summary><code>clear --help</code></summary>

```text
$ ./manticore-delegations clear --help
manticore-delegations - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.1

Usage: manticore-delegations clear <constrained|rbcd|unconstrained>

   constrained    Clear a constrained delegation to a computer, user or group.
   rbcd           Clear a resource-based delegation to a computer, user or group.
   unconstrained  Clear a unconstrained delegation to a computer, user or group.
```

</details>

<details>
<summary><code>find --help</code></summary>

```text
$ ./manticore-delegations find --help
manticore-delegations - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.1

Usage: manticore-delegations find <constrained|rbcd|unconstrained>

   constrained    Find a constrained delegation to a computer, user or group.
   rbcd           Find a resource-based delegation to a computer, user or group.
   unconstrained  Find a unconstrained delegation to a computer, user or group.
```

</details>

<details>
<summary><code>monitor --help</code></summary>

```text
$ ./manticore-delegations monitor --help
manticore-delegations - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.1

Usage: manticore-delegations monitor --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. Use LDAPS for a simple bind. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> Port number to connect to LDAP server. (default: 389)
    -L, --use-ldaps             Use LDAP over TLS. Specify the LDAPS port (usually 636). (default: false)
    -k, --use-kerberos          Use Kerberos authentication. (default: false)
```

</details>

<details>
<summary><code>remove --help</code></summary>

```text
$ ./manticore-delegations remove --help
manticore-delegations - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.1

Usage: manticore-delegations remove <constrained|protocoltransition|rbcd|unconstrained>

   constrained         Remove a constrained delegation to a computer, user or group.
   protocoltransition  Remove a protocol transition to a computer, user or group.
   rbcd                Remove a resource-based delegation to a computer, user or group.
   unconstrained       Remove a unconstrained delegation to a computer, user or group.
```

</details>

## Demonstration

This audit queried a local LDAPS fixture with one test domain controller.

```text
$ ./manticore-delegations audit --dc-ip 127.0.0.1 --use-ldaps --ldap-port 38409 -d lab.example -u reader -p "$DELEGATIONS_PASSWORD"
manticore-delegations - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.1

[2026-12-29 22h24m32s.704978] [>] Unconstrained Delegations (1):
[2026-12-29 22h24m32s.705011]   └── CN=LAB-DC,OU=Domain Controllers,DC=lab,DC=example (Legitimate: DC)
[2026-12-29 22h24m32s.705014]
[2026-12-29 22h24m32s.706476] [>] Constrained Delegations (0)
[2026-12-29 22h24m32s.708124] [>] Constrained Delegations with Protocol Transition (0)
[2026-12-29 22h24m32s.709448] [>] Resource-Based Constrained Delegations (0)
[2026-12-29 22h24m32s.709505] Done.
```

The screenshots below show earlier builds.

<details open>
<summary><b>Audit Mode</b></summary>

The audit mode allows you to scan your Active Directory environment for all types of delegations:

```bash
./manticore-delegations audit --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/audit.png" alt="Demonstration of Audit Mode" width="100%">

</details>


<details>
<summary><b>Add Mode</b></summary>

The add mode allows you to add a constrained, unconstrained, or resource-based constrained delegation on an object. For the `add rbcd` and `remove rbcd` examples, set `DELEGATION_IDENTITY` to the principal you want to add or remove.

```bash
./manticore-delegations add constrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD" --allowed-to-delegate-to "HOST/PC02.MANTICORE.local"
```

<img src="./.github/examples/add_constrained.png" alt="Demonstration of Add Mode" width="100%">

```bash
./manticore-delegations add constrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD" --allowed-to-delegate-to "HOST/PC02.MANTICORE.local" --with-protocol-transition
```

<img src="./.github/examples/add_constrained_with_protocol_transition.png" alt="Demonstration of Add Mode" width="100%">


```bash
./manticore-delegations add unconstrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/add_unconstrained.png" alt="Demonstration of Add Mode" width="100%">

```bash
./manticore-delegations add rbcd --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD" --allowed-to-act-on-behalf-of-another-identity "$DELEGATION_IDENTITY"
```

<img src="./.github/examples/add_rbcd.png" alt="Demonstration of Add Mode" width="100%">

</details>


<details>
<summary><b>Clear Mode</b></summary>

The clear mode allows you to clear a constrained, unconstrained, or resource-based constrained delegation on an object:

```bash
./manticore-delegations clear constrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/clear_constrained.png" alt="Demonstration of Clear Mode" width="100%">

```bash
./manticore-delegations clear constrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD" --with-protocol-transition
```

<img src="./.github/examples/clear_constrained_with_protocol_transition.png" alt="Demonstration of Clear Mode" width="100%">

```bash
./manticore-delegations clear unconstrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/clear_unconstrained.png" alt="Demonstration of Clear Mode" width="100%">

```bash
./manticore-delegations clear rbcd --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/clear_rbcd.png" alt="Demonstration of Clear Mode" width="100%">

</details>


<details>
<summary><b>Find Mode</b></summary>

The find mode allows you to find a constrained, unconstrained, or resource-based constrained delegation on an object:

```bash
./manticore-delegations find constrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/find_constrained.png" alt="Demonstration of Find Mode" width="100%">

```bash
./manticore-delegations find constrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD" --with-protocol-transition
```

<img src="./.github/examples/find_constrained_with_protocol_transition.png" alt="Demonstration of Find Mode" width="100%">


```bash
./manticore-delegations find unconstrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/find_unconstrained.png" alt="Demonstration of Find Mode" width="100%">

```bash
./manticore-delegations find rbcd --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/find_rbcd.png" alt="Demonstration of Find Mode" width="100%">

</details>


<details>
<summary><b>Remove Mode</b></summary>

The remove mode allows you to remove a constrained, unconstrained, or resource-based constrained delegation from an object:

```bash
./manticore-delegations remove constrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD" --allowed-to-delegate-to "HOST/PC02.MANTICORE.local"
```

<img src="./.github/examples/remove_constrained.png" alt="Demonstration of Remove Mode" width="100%">

```bash
./manticore-delegations remove constrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD" --allowed-to-delegate-to "HOST/PC02.MANTICORE.local" --with-protocol-transition
```

<img src="./.github/examples/remove_constrained_with_protocol_transition.png" alt="Demonstration of Remove Mode" width="100%">

```bash
./manticore-delegations remove unconstrained --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/remove_unconstrained.png" alt="Demonstration of Remove Mode" width="100%">

```bash
./manticore-delegations remove rbcd --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD" --allowed-to-act-on-behalf-of-another-identity "$DELEGATION_IDENTITY"
```

<img src="./.github/examples/remove_rbcd.png" alt="Demonstration of Remove Mode" width="100%">
</details>


<details>
<summary><b>Protocol Transition Mode</b></summary>

The protocol transition mode allows you to add or remove protocol transition for a constrained delegation on an object:

```bash
./manticore-delegations add protocoltransition --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/add_protocol_transition.png" alt="Demonstration of Protocol Transition Mode" width="100%">

```bash
./manticore-delegations remove protocoltransition --distinguished-name "CN=PC01,CN=Computers,DC=MANTICORE,DC=local" --dc-ip "192.168.56.101" --use-ldaps --ldap-port 636 -d "MANTICORE.local" -u "Administrator" -p "$DELEGATIONS_PASSWORD"
```

<img src="./.github/examples/remove_protocol_transition.png" alt="Demonstration of Protocol Transition Mode" width="100%">

</details>

## Contributing

Pull requests are welcome. Feel free to open an issue if you want to add other features.

## Credits
  - [Remi GASCOU (Podalirius)](https://github.com/p0dalirius) for the creation of the [Delegations](https://github.com/p0dalirius/Delegations) project before transferring it to TheManticoreProject.
