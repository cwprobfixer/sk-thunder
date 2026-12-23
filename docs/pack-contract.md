# SK Thunder Pack Contract v1

- Pack folder: `packs/<naam>/pack.json`
- Fields: `apiVersion` (1), `name`, `version`, `entry` ("declarative"), `commands[]`, `panels[]`, `description`
- Host pack ko scan karke commands/panels UI me dikhata hai. Dummy pack misaal hai.
- Kharab ya purana apiVersion wala pack chhup jata hai, app crash nahi hota.
- Native DLL pack v1 me nahi hai — koi load/inject/hook rasta nahi khulta.
- User ka code `src/custom/` aur `packs/` me rehta hai, updater inhe nahi chhoota.
