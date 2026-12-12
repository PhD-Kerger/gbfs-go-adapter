# GBFS Go JSON Schema and Language Bindings

This repository provides JSON Schema definitions and Go language bindings for the General Bikeshare Feed Specification (GBFS), supporting versions 2.0, 2.1, 2.2, 2.3, 3.0, and 3.1-RC3.

## Features

- Comprehensive JSON Schema definitions for GBFS v2.0, v2.1, v2.2, v2.3, v3.0, and v3.1-RC3.
- Go language bindings structured incrementally across minor versions (`v2.0` -> `v2.1` -> `v2.2` -> `v2.3`, and `v3.0` -> `v3.1-RC3`).

## Installation

To use the GBFS JSON Schema and Go bindings in your project, you can either clone this repository:

```bash
git clone https://github.com/PhDKerger/gbfs-go-adapter.git
cd gbfs-go-adapter
```

or you can use our Go module directly by adding it to your `go.mod` file:

```bashgo
require github.com/PhDKerger/gbfs-go-adapter v0.5.0
```

## Usage

You can use the provided JSON Schema files to validate GBFS feeds in your applications. The Go bindings can be imported into your Go projects for seamless integration.

## Related Projects

The original code basis of this repository was forked from the official [gbfs-json-schema](https://github.com/MobilityData/gbfs-json-schema) repository maintained by MobilityData, which contains the authoritative JSON Schema files for GBFS feeds. As the official Go connector for GBFS does not support all versions of the GBFS specification, this repository extends the original schemas to provide comprehensive support for all GBFS versions.
