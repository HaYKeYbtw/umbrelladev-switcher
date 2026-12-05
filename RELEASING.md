# Releasing

1. Bump `version.txt` and push to `master`.
2. Tag the commit `vX.Y.Z` and push the tag. The Release workflow builds the app,
   signs the exe with the updater key (Actions secret `UPDATER_KEY`) and drafts a
   GitHub release. Publish the draft.

Windows code signing through SignPath is optional; without a `SIGNPATH_API_TOKEN`
secret the exe and installer are unsigned. The update source is set in
`internal/brand/brand.go`.
