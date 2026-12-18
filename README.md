# macOS Messages Attachments Cleanup

Review local Messages attachments, largest first. The app uses `chat.db` for contact names and dates when available. Confirmed deletions move local files to macOS Trash using `/usr/bin/trash`. Messages may lose access to those attachments. The app leaves `chat.db` unchanged.

![Attachment list with a selected MOV file and its first frame in the right pane](docs/preview.png)

*Demo rendered from the TUI with fictional contacts and a generated test video.*

## Usage

1. From the repo directory, run `go run .` with Go 1.25.6 or newer. If macOS blocks access to Messages, grant your terminal Full Disk Access and restart it.
2. Move through the list to preview images and the first frame of videos. Use a direct iTerm2 session at least 60 columns wide and 16 rows tall. Video previews require FFmpeg (`brew install ffmpeg`).

| Keys | Action |
| --- | --- |
| `j` / `k` or ↓ / ↑ | Move down / up |
| `Ctrl-f` / `Ctrl-b` | Page forward / back |
| `gg` / `G` | Jump to first / last |
| `Space` / `Esc` | Toggle selection (*) / clear all. Changing filters clears selection. |
| `Ctrl-d` | Review selected files. Press uppercase `Y` to move to Trash or `Esc` to cancel. |
| `f` | Cycle minimum age |
| `p` | Toggle the preview pane |
| `K` | Keep and hide from current and future scans |
| `o` | Open the containing folder in Finder |
| `?` / `q` | Help / quit |

**Video cache** — With previews enabled, the app prepares first frames for the visible page and the next two pages, one video at a time. Private PNGs persist in `~/Library/Caches/mac-message-attachments-cleanup/frames-v1/`. The next successful scan removes frames for missing or changed videos. Press `p` to stop prefetching.

**Undo Keep** by closing the app and removing the exact path from the JSON array in `~/Library/Application Support/mac-message-attachments-cleanup/keep.json`. Kept files count toward disk totals. Moving a file changes its path.

## Inspiration

- [2ykwang/mac-cleanup-go](https://github.com/2ykwang/mac-cleanup-go) (macOS TUI cleaner)
- [dzogrim/MessagesAttachmentsCleanUp.sh](https://gist.github.com/dzogrim/7552134d4b0f4409c2dafa1bed080ea4) (shell script to remove attachments)
- [rmtbb/iMessageAttachmentsLinksExtractor.sh](https://gist.github.com/rmtbb/c77deb7a697b032d374c57cf96aa98c8) (shell script to extract attachments by conversation)
