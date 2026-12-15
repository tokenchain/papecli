# Design: Join split text files into one file

This document defines the “join” feature: taking a set of previously split text fragments and combining them back into one complete text file.

The join feature is designed as the inverse of “split”: it restores the original line order and content (or the original plaintext, when the split fragments were encrypted).

## Goals

- Reconstruct a single text file from split fragment files produced by the split feature.
- Preserve content order deterministically and safely.
- Produce an output file name that is meaningful by default, without requiring the user to pick a name.
- Support both plaintext fragments and encrypted fragments (where each fragment is stored as encrypted text).
- Fail safely: detect missing fragments, duplicates, and ordering ambiguity rather than producing a silently corrupted output.

## Non-goals

- Auto-detecting arbitrary naming schemes without a format hint.
- Attempting to “repair” missing pieces, duplicates, or partial writes.
- Supporting binary data; join is for text files (including mnemonic lists and similar line-oriented content).

## Inputs

Join supports two conceptual input modes:

- Directory mode: the user points to a directory containing the fragments; join discovers and orders fragments using a naming format that includes a numeric count index.
- Explicit file list mode: the user provides the fragment files as a list; join preserves the user-provided order, but may optionally reorder by numeric index when a naming format is provided and matches all inputs.

## Fragment naming and discovery

Join uses a file naming format that contains a single token representing the fragment index. Conceptually:

- The format contains a fixed prefix.
- The format contains exactly one index token.
- The format contains a fixed suffix.

Examples of typical formats (shown as description only):

- Prefix “split_”, suffix “.txt”
- Prefix “mn_5k_”, suffix “.txt”
- Prefix “enc_”, suffix “.txt”

Discovery rule (directory mode):

- Scan the directory entries.
- Select files whose filename matches the prefix and suffix.
- Extract the numeric index from the middle portion.
- Accept only indices greater than or equal to 1.

## Ordering and validation

Ordering rule:

- Sort fragments by numeric index ascending (1, 2, 3, …).

Validation rules:

- No duplicates: if two files claim the same index, join must error.
- No gaps: indices must be contiguous starting at 1. If index 2 is missing, join must error.
- No ambiguity: if the provided format token appears more than once in the format, join must error (this avoids ambiguous parsing).

Rationale:

- Lexicographic order is unsafe (“1, 10, 2”); numeric ordering is required.
- Silent skipping is unsafe; strict contiguity prevents partial reconstruction from being mistaken for success.

## Output file naming (default behavior)

When the user does not specify an output path, join generates an output file path automatically.

Design objectives for the default name:

- It should be obvious the file is a reconstructed join result.
- It should preserve the original extension when possible (typically “.txt”).
- It should avoid overwriting an existing file; if a collision occurs, join should choose a new name by adding a numeric suffix.

Suggested naming strategy:

- Use a “joined_” prefix.
- Derive a base name from the fragment naming prefix when available; otherwise, fall back to the directory name.
- Choose the extension from the fragment suffix when it looks like a normal file extension; otherwise default to “.txt”.
- If the computed output path already exists, append “_2”, “_3”, etc. until an unused name is found.

## Joining plaintext fragments

For plaintext fragments, join concatenates the fragment file contents in index order.

Important detail:

- Join does not attempt to normalize newlines; it concatenates content as stored. This ensures the result matches the original split output exactly.

## Joining encrypted fragments

When fragments were produced with per-fragment encryption, each fragment file contains encrypted text (not the original plaintext).

In this mode:

- Each fragment file is decrypted independently to recover its plaintext.
- The decrypted plaintexts are concatenated in index order to produce the final plaintext output file.

Key handling:

- Join requires a decryption key when decrypt mode is enabled.
- The key must be treated as sensitive and should not be logged.

## Optional mnemonic-line validation

Join supports an optional validation that is useful for mnemonic list files:

- For the final joined plaintext output, each non-empty line must contain exactly 12 words.
- Blank lines are ignored by this validation.

This validation is a safety check to detect corruption early (wrong key, wrong fragments, wrong ordering, or malformed input).

## Output and observability

The join command should provide a simple success signal:

- It should report the output file path that was written.

On failure:

- Error messages should clearly state what went wrong (missing index, duplicate index, no matching files, invalid format, missing key).

## Safety and security considerations

- Never silently succeed with incomplete input.
- Avoid leaking secrets: keys should never be printed; encrypted fragments should not be decrypted unless explicitly requested.
- Prefer file permissions that are safe for sensitive data (joined outputs often contain mnemonics or private keys).

## Compatibility notes

- Join is intended to be the inverse of split when used with the same fragment naming format and line-based splitting.
- When split used encryption, join must be used in decrypt mode with the same key to restore plaintext.

