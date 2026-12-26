# 099-animal-species-data-and-8dir-sprites

## As a...
Player and developer

## I want...
All 5 animal species defined in JSON data, with final 32x32 4-direction idle and walk art.

## So that...
Every species has clear data and consistent art before new animals appear in maps.

## Acceptance Criteria
- [x] Add `assets/entities/animals/species.json` with entries for dog, cow, horse, goat, and wolf.
- [x] Each entry defines id, prompt name, entity path, use, role, taming rule, variant, behaviour, mount speed, and wolf values (food steps, vision radius, calm hold frames).
- [x] Goat is the only species with role `barrier_breaker`. Wolf uses `none` (capture-only). Horse and cow use `mount`. Dog and goat use `companion`.
- [x] Dog and cow entries match current behavior.
- [x] Add a typed Go loader with validation and table-driven tests for valid data, missing fields, invalid use/role/rule, and clear errors.
- [x] Final art for all 5 species: 32x32 frames, 4 direction images (e, se, ne, n), 4-frame idle and 6-frame walk strips. Other 4 directions use horizontal mirroring.
- [x] Update dog and cow sprite JSON and images. Remove hurt and die images. Add horse, goat, and wolf sprite JSON and images.
- [x] Existing dog tutorial and cow tests stay green.
- [x] Do not add new animal spawn markers to maps.

## Notes
See `../098-define-animal-species-and-roles/SPEC.md` sections 2, 3, 6, and 7.
