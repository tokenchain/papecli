# WalletKeeper — System Overview

## Purpose

WalletKeeper covers **private key generation**, **mnemonic handling**, **deterministic derivation**, and **wallet lifecycle** (import, export, storage, lookup) used by the DEX CLI, TUI, and signing (EIP712Signer). It does not hold UI focus or key-event routing (that is the terminal’s FocusKeyManager).

## Scope

- **In scope**
  - BIP-39 mnemonic generation and validation.
  - BIP-32/BIP-44 derivation to ECDSA private keys and Ethereum addresses.
  - Role-based derivation (consensus, staking, treasure, sys).
  - Mnemonic load/save (file, string), encrypted wallet file format.
  - Mnemonic lookup by address (user list, cache, file scan, fallback).
  - CLI wallet commands (mnemonic, ERC, Solana) and EIP712Signer integration.
- **Out of scope**
  - TUI focus/key routing (FocusKeyManager).
  - On-chain state or account modules (auth/bank keepers in morphcore).
  - EIP-712 signing logic (lives in standards msgfactory; WalletKeeper supplies the key).

## High-Level Architecture

```mermaid
flowchart TB
  subgraph Inputs
    MF[Mnemonic File]
    MS[Mnemonic String]
    PK[Private Key Hex]
  end

  subgraph "standards/clitool"
    Gen[GenerateMnemonic / GenerateMnemonicFromLength]
    Val[ValidateMnemonic]
    Load[LoadMnemonic]
    Derive[DeriveWalletFromMnemonic]
    HD[HDWalletGeneration]
    Path[parseDerivationPath / ethereumBasePath]
  end

  subgraph "terminal / consumers"
    Cache[MnemonicCache]
    Find[FindMnemonicForAddress]
    Sig[EIP712Signer]
    CLI[dexcli wallet]
  end

  MF --> Load
  MS --> Load
  Load --> Val
  Gen --> Val
  Val --> Derive
  Val --> HD
  Derive --> Path
  HD --> Path
  Path --> ECDSA[ECDSA Key + Address]

  ECDSA --> Sig
  ECDSA --> CLI
  Cache --> Find
  Find --> Derive
```

## Component Summary

| Layer | Location | Responsibility |
|-------|----------|----------------|
| **Mnemonic & derivation** | `standards/clitool` | BIP-39 gen/validate, BIP-32/44 path, `DeriveWalletFromMnemonic`, `HDWalletGeneration` |
| **Load/source** | `standards/clitool` | `LoadMnemonic(file, string)` |
| **Lookup & cache** | `terminal/pkg/common/utils/mnemonic_utils.go` | `MnemonicCache`, `FindMnemonicForAddress`, `LoadMnemonicsFromFile` |
| **CLI** | `terminal/cmd/dexcli/cmd/wallet.go` | wallet mnemonic/ERC/Solana import/export; uses clitool |
| **Signing** | `terminal/pkg/common/signature` | `EIP712Signer`; derive key via clitool, sign via standards |

## Dependencies

- **standards**: `clitool`, `types` (e.g. `FirstHardenedChild`), msgfactory for EIP-712.
- **go-bip39** / **go-bip32**: mnemonic and HD derivation (morpheum-labs forks).
- **go-ethereum/crypto**: ECDSA, `PubkeyToAddress`, `ToECDSA`.

## Security Notes

- Mnemonic and private keys are sensitive; encrypted wallet files use password-based encryption (dexcli internal).
- Lookup by address implies deriving from many mnemonics; use search limits and avoid logging mnemonics.
- Role-based derivation uses fixed role constants; rotation is the last path component.
