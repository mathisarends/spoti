# Feedback implementation tally

This file tracks the 15 findings in `FEEDBACK.md`. A finding is checked only after
automated tests and an iterative CLI check cover it.

- [x] 1. Accept bare IDs, Spotify URIs, and open.spotify.com URLs
- [x] 2. Print identifiers for playlist tracks and user listening data
- [x] 3. Make repeated play and pause operations idempotent
- [x] 4. Report the number of playlist items actually removed
- [x] 5. Reject invalid `library list` item types
- [x] 6. Add machine-readable JSON output to every read command
- [x] 7. Include actionable identifiers and timing in `status`
- [x] 8. Distinguish empty results from errors
- [x] 9. Confirm every successful playback mutation
- [x] 10. Print each error exactly once
- [x] 11. Validate limits and expose paging
- [x] 12. Parse numeric arguments strictly and validate their ranges
- [x] 13. Prevent accidental playlist clearing through `replace`
- [x] 14. Add playlist deletion, bounded queue output, and clear transfer semantics
- [x] 15. Show the useful metadata already returned by `info`

Progress: **15/15 complete**.
