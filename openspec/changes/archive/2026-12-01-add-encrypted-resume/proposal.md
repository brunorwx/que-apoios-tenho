# Proposal

## Why

The brief lists an optional, encrypted "resume later". Some people need to
look up a rent or an income figure before finishing, and starting over loses
their answers.

## What Changes

- An opt-in "Continuar mais tarde neste dispositivo" panel:
  - the answers are encrypted in the browser with AES-GCM-256, using a key
    derived from a passphrase (PBKDF2-SHA-256, 310 000 iterations, random salt
    and IV);
  - only the ciphertext is kept in this browser's localStorage.
- On the intro screen, saved answers can be resumed with the passphrase, or
  discarded.
- "Apagar tudo" also deletes the encrypted save.
- The privacy page explains this.

## Capabilities

### New Capabilities

### Modified Capabilities
- `web-app`: answers may be stored locally only when encrypted and opted in; "Apagar tudo" removes them.

## Impact

`web/src/lib/resume.ts`, two components, layout and privacy page, an e2e test.
