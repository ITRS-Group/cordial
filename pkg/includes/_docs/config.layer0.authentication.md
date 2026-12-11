# Layer 0 Authentication Configuration

>[!NOTE]
>The [Geneos Best Practice Guide](https://itrs-group.github.io/geneos-best-practice/) explains how to plan, add and override these includes. See [Using Best Practice Includes](https://itrs-group.github.io/geneos-best-practice/guide/05-configuration/03-using-best-practice-includes.html).

## Overview

`config.layer0.authentication.xml` is a Gateway setup template containing the standard authentication starting point: user authentication is turned on, a catch-all user gives system-authenticated users the `Administrators` role, and there are two roles and two user groups with disabled example users. It is a starting point for local configuration, not a functional include.

The Gateway setup created by `geneos` contains no authentication settings, so a Gateway without this file starts with the Geneos defaults and authentication off. The `all`, `demo` and `health-gateway` profiles add this file to their Gateways.

>[!WARNING]
>The catch-all `generic` user is enabled and gives every system-authenticated user administrative access, as in earlier Gateway setups created by `geneos`. Restrict or remove it for production. The named users in this file are examples. Review every identity and replace or remove them before enabling authentication. Never enable or use the example passwords; set new passwords, or use system or external authentication, for any account you keep.

For the example site name `acme`, the file is installed as:

| File | Purpose |
| ---- | ------- |
| `gateway/includes/acme-config/acme-config.layer0.authentication.xml` | Site authentication settings - copied once, never overwritten |

If no site name is set, the directory and prefix are `local`. Later installations do not overwrite the file, so your changes are kept. There is intentionally no read-only versioned `itrs.layer0.authentication.xml`: authentication is site-specific, so this file is a template for new installations.

## Usage

1. Edit the site file, or copy its settings into the main setup file. Replace the example users with your own, or remove them.

2. Add the file to your Gateway, either with `geneos set gateway NAME -i PRIORITY:PATH` or by pasting this XML under `Includes` in the Gateway Setup Editor (GSE):

   ```xml
   <includeGroup name="ITRS Layer 0 - Authentication">
       <include>
           <priority>4000</priority>
           <required>true</required>
           <location>../../includes/acme-config/acme-config.layer0.authentication.xml</location>
       </include>
   </includeGroup>
   ```

   Include priorities must be unique and must fit the Gateway's include hierarchy. Unlike the other layers, give the authentication file a low number so that it takes precedence. If the main setup file is priority `2` or higher, the authentication file can be priority `1`. With role permissions set up correctly, users who can edit the main setup cannot then override the settings in the authentication file.

3. The file turns authentication on (`authenticateUsers`). Test that administrators can still log in before relying on it.

Restrict access to the file, as it can contain user and password settings. If the Gateway uses an AES key file for encrypted passwords, use the same key file on all Gateways that share the file.

## Contents

### Settings

`authenticateUsers` is `true`. The enabled `generic` user, with the full name `Catch All User`, is a generic user allowed to log in with system authentication and has the `Administrators` role property.

### Roles

| Role | Role property | Permissions |
| ---- | ------------- | ----------- |
| `Administrators` | `Administrators` | No explicit permissions; the `Administrators` role property gives full administrative access |
| `ReadOnly` | `ReadOnly` | No access to any command on any target (`/*`, all command names); no access to the main setup file or any include file, with no locking |

### User Groups

| User group | Role property | Users |
| ---------- | ------------- | ----- |
| `Administrators` | `Administrators` | Two example named domain users and one generic user |
| `ReadOnly` | `ReadOnly` | One example Gateway sharing account |

All users in the groups are disabled (`disabled="true"`). Only the catch-all `generic` user above is enabled.

- The example named users in the `Administrators` group have full names, are allowed to log in and are allowed system authentication. They have no password in the file.

- The generic user in the `Administrators` group is marked as a generic user and is allowed to log in with system authentication. A generic user is used for system-authenticated users that have no individual user definition, so if enabled it gives such users the group's administrative role. Remove it unless that is what you intend.

- The `GWSharing` user in the `ReadOnly` group is intended as a Gateway sharing account. It has a local password and the `ReadOnly` role property. Set a new password before enabling it.

## Upgrades

The template is installed only when the site file does not already exist. Compare your site file with new releases of the template and merge any changes you need.

## Review Notes

- The example users are disabled and `GWSharing` has the placeholder `XXX` as its encoded password. Set a real password, encoded with the Gateway key file, for any account before enabling it.

- The template has no authentication policies; only roles and user groups are defined.
