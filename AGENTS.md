# Agent instructions

## Build after every change

After finishing any code, test, or documentation change, run:

```sh
go tool mygo build
```

Then report the artifacts:

- `build/windows-amd64/FieldGo.exe`
- `build/windows-amd64/fieldgo-setup-<version>-amd64.exe`

Keep the default target (`windows/amd64`) and keep the installer unless the
task explicitly says otherwise.
