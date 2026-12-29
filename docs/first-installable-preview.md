# First installable preview

> Historical review from before publication. For current instructions use the [RC4 installation guide](../README.md#install).

[Track progress in issue #23](https://github.com/hamedtanha/solowolf/issues/23). Update the issue checklist as evidence arrives. This document records the 2026-12-22 offline review and proposed priorities.

## Baseline and limits

The reviewed branch ended at `efcee90`. The offline review used supplied code excerpts, VM output and local packaging artifacts. It did not include a complete checkout or a clean installation.

Ubuntu 24.04 amd64 lab runs demonstrated CPU limit detection, setup, an offline benchmark, user service provisioning, start, restart, stop and a pool change. The dashboard reported two accepted shares on SoloLuck. Toggling autostart preserved the running PID with linger disabled. Actual login and boot behavior still need testing.

The local `0.1.0~dev1` DEB passed its accompanying checksum. Its sole executable matched the local test fixture byte for byte. The miner was absent. **Do not release that artifact.** This finding is specific to the inspected package. Verify the contents of every release candidate independently.

## Intended user journey

1. Install the CLI and a compatible prebuilt miner with one verified command from GitHub Releases. No local compiler or hand-edited units should be needed.
2. Run `solowolf`. On first use, inspect compatibility, explain direct networking and CPU defaults, validate the receiving address and let the user choose a pool. Ask before preparing the service. Start only after explicit consent.
3. On subsequent launches, open the dashboard. Preserve the existing CLI commands and read-only views. Keep status, settings and service controls discoverable at 80 columns.
4. Preview only changed values. Explain interruptions before stopping an active service. Verify the resulting state and report recovery failures or a pending restart clearly.

## Proposed dashboard controls

| Key | Action |
| --- | --- |
| S | Preview start or stop |
| R | Refresh |
| C | Edit settings |
| B | Preview an offline benchmark |
| A | Review autostart and its effect at login or boot |
| I | Inspect host |
| H | Help |
| Q | Quit without stopping the miner |

Keep confirmation separate from shortcut selection. Returning from a prompt should restore the dashboard and terminal state. Explain missing evidence without treating a configured route as observed. Review receiving address exposure in unit files and process arguments.

## Delivery order

- Integrate first run and dashboard controls using the existing domain and adapter boundaries.
- Complete route, profile, freshness and replay evidence. Exercise error recovery and read-only paths.
- Review the dependency chain #18 → #19 → #21 → #22. Reconcile packaging #20 with the integrated CLI. Remove the lab binary fallback.
- Exercise signed release verification, offline setup, repeated installation, upgrade interruption, rollback and removal on a clean VM. Record revision, platform, expected and actual results, skipped checks and sanitized evidence.
- Keep the preview private until a separate publication decision. Defer Telegram, advanced failover, expanded history, web UI, multi-host management and wider distribution support.

## Interrupted service changes (preview safety policy)

- Configure only while the managed miner is stopped and autostart is off. Turn off autostart explicitly before editing; it remains off until explicitly enabled again.
- Service control checks the unit bytes, ownership and autostart link before start/restart. A missing or mismatched file/link is an error, not permission to repair or start. Stop remains available when the unit identity can still be verified, even if settings are missing.
- Enabling autostart publishes settings before creating the link; disabling removes the link before publishing settings. In-process failures attempt guarded rollback. This is not a power-loss-atomic transaction and no automatic recovery is promised after abrupt termination.
- If a change was interrupted, do not log out/reboot or retry start until the state is understood. Inspect `solowolf status` and `solowolf autostart status` first. If the owner recognizes the exact user service and needs to stop it despite identity drift, use the regular user's `systemctl --user stop solowolf-miner.service` after checking its identity. Do not stop an unrelated unit.
- Keep private copies of the settings (`$XDG_CONFIG_HOME/solowolf/config.json`, default `$HOME/.config/solowolf`), ownership record (`user-service.json`), exact user unit (`systemd/user/solowolf-miner.service` under the same config root), and autostart link state before maintenance. Treat them as one snapshot; do not publish them (they include a receiving address).
- For a mismatched state, after verifying the miner is stopped and the paths refer to the owner's SoloWolf files, the owner may restore that known-good snapshot with autostart off, reload the user manager, and verify status and autostart status before a confirmed start. Without a trusted snapshot, preserve the affected files in a private quarantine and use an explicitly reviewed fresh setup/provision with autostart off; never overwrite a foreign or unverified unit or guess an ownership record. If the user cannot establish the affected paths or ownership, stop and request assistance. An end-to-end interrupted-change recovery drill remains a release acceptance test.
