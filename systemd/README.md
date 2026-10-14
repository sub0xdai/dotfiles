# systemd user units

A versioned mirror of `~/.config/systemd/user/`, which stays the live copy.

| Unit | Runs |
|---|---|
| `jev-trigger.service` | the Jev log watcher that opens a Pi session on a detected error |
| `workspace-snapshot.service` | the resumable workspace snapshot |
| `workspace-snapshot.timer` | the daily trigger for that snapshot |

## Rule

No secrets in these files. A unit gets paths and flags only.

Credentials stay in an unversioned file that the program reads itself, which is what
`jev.sh` already does with `~/.config/typesafe/credentials.env` (mode 0600, not tracked).

If a service ever needs a secret, pass it with `EnvironmentFile=` pointing outside this
repository.

## Changing a unit

Edit the live file first, then copy it here, so the unit running on the machine and the
versioned copy never disagree:

```sh
cp ~/.config/systemd/user/<unit> ~/dotfiles/systemd/.config/systemd/user/<unit>
systemctl --user daemon-reload
```

Nothing links these files automatically. Copying them back from this repository is a manual step.
