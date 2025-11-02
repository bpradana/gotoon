package gotoon

// package gotoon implements the Token-Oriented Object Notation (TOON) encoder
// and decoder described in docs/SPEC.md. TOON is a compact, line-oriented
// serialization format targeted at LLM workflows where predictable structure
// and reduced token counts are important.
//
// The package provides streaming encoders and decoders as well as helper
// functions for working with Go values. Encoding follows the normalization
// rules from Section 3 of the specification. Decoding enforces the strict-mode
// requirements described in Section 14 by default, while allowing callers to
// opt into a permissive mode when desired.
