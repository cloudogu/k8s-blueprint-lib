# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v3.3.0] - 2026-12-17
### Added
- [#23] Fields `doguApiVersion`, `values` and `mappedValues` for dogus to support v3 dogus
- [#23] Dogu diff action `update dogu values` and `doguApiVersion` in the dogu diff state

### Changed
- [#23] Update Go to 1.27.5 and update dependencies

## [v3.2.0] - 2026-01-05
### Added
- [#20] Support to specify storage class for dogus

## [v3.1.0] - 2025-10-29
### Added
- [#13] reference config by configmap

### Changed
- [#13] reference secrets in global config

## [v3.0.2] - 2025-10-27

### Fixed
- [#18] fix required empty field in blueprint mask


## [v3.0.1] - 2025-10-23
### Fixed
- Invalid blueprint CRD by regenerating it
- old kubebuilder version in CRDs

## [v3.0.0] - 2025-10-23

### Added
- [#11] Blueprint mask CRD, so that masks can be applied separately to the blueprint

### Changed
- [#11] **Breaking** blueprint mask have now a union type, where they can or added directly or referenced 
  - if you have a mask in your blueprint, you have to move it into the union type now

## [v2.0.1] - 2025-10-23

### Added
- [#14] Extracted state diff constants from operator

## [v2.0.0] - 2025-10-10

**Breaking Changes ahead**

### Added
- [#7] added validation rules for dogus and config

### Changed
- [#5] **Breaking** use yaml format for blueprint and blueprint mask instead of json strings
- [#5] **Breaking** use absent bool instead of targetState for dogus and components
- [#5] **Breaking** only reference sensitive config by secret
- [#5] update dependencies
- [#7] **Breaking** flatten config structure to be less hierarchical
- [#7] **Breaking** use conditions instead of status phases
- [#7] **Breaking** rename `dryRun`to `stopped` to reflect the new operating mode of the blueprint operator better

### Removed
- [#9] **Breaking** remove components from blueprint

## [v1.3.0] - 2025-06-04
### Added
- [#3] blueprints now support additionalMounts for configMaps and secrets in dogus

## [v1.0.0] - 2025-02-26
### Added
- Initial release
- Move blueprint-operator structs from k8s-blueprint-operator to this new library