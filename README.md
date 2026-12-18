## macOS Messages App Attachments Cleanup

Interactive TUI to review Messages attachments on disk. Only local media files appear. `chat.db` supplies contact and date information when available.

Inspired by:
- [2ykwang/mac-cleanup-go](https://github.com/2ykwang/mac-cleanup-go) (macOS TUI cleaner)
- [dzogrim/MessagesAttachmentsCleanUp.sh](https://gist.github.com/dzogrim/7552134d4b0f4409c2dafa1bed080ea4) (shell script to remove attachments)
- [rmtbb/iMessageAttachmentsLinksExtractor.sh](https://gist.github.com/rmtbb/c77deb7a697b032d374c57cf96aa98c8) (shell script to extract attachments by conversation)

Use `j`/`k` to move, `Ctrl-f`/`Ctrl-b` to page forward/backward, `gg`/`G` to jump to the first/last filtered attachment, and `?` for help.

In a direct iTerm2 session, the right pane previews the selection automatically at 60 × 16 cells or larger. Press `p` to toggle it. macOS `sips` creates image thumbnails. FFmpeg extracts the first frame of MOV, MP4, M4V and 3GP videos. Install it with `brew install ffmpeg` if missing. Previews use temporary PNGs and leave originals untouched.

Press `K` (Shift+k) to keep the selected attachment. It disappears immediately and stays hidden on later scans. Summary totals include kept items. The app never deletes attachments.

Keep matches the exact path. Moving a file changes its path. To undo, close the app, remove the corresponding entry from `~/Library/Application Support/mac-message-attachments-cleanup/keep.json` (a JSON array of paths), and reopen the app.
