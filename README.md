# macOS Messages Attachments Cleanup

Review local Messages attachments, largest first. The app uses `chat.db` for sender identifiers and dates when available. Confirmed deletions move local files to macOS Trash using `/usr/bin/trash`. Messages may lose access to those attachments. The app leaves `chat.db` unchanged.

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
| `d` | Scan the current filtered list for exact duplicates (kept files excluded). |
| `v` | Start a range, move in either direction, then press `v` or `Space` to select both endpoints and every row between them. `Esc` cancels the range. |
| `Space` / `Esc` | Toggle selection (*) / clear all. Changing filters clears selection. |
| `Ctrl-d` | Review selected files. Press uppercase `Y` to move to Trash or `Esc` to cancel. |
| `s` / `t` / `z` | Sort by sender / date / size. Press again to reverse. Dates fall back to file modification time. |
| `f` | Cycle minimum age |
| `p` | Toggle the preview pane |
| `Tab` | Switch between the main list and Kept. Clears selection. |
| `K` | Keep the highlighted file, or unkeep it in Kept. |
| `o` | Open the containing folder in Finder |
| `?` / `q` | Help / quit |

**Duplicates** — Press `d` to compare equal-size files by SHA-256. Use ←/→ to switch groups and ↑/↓ to choose a copy. Use `Space` or a `v` range to mark copies within a group. At least one per group must remain. Press `Ctrl-d` to review only these marks, then `Y` to confirm. `Esc` backs out.

**Video cache** — With previews enabled, the app prepares first frames for the visible page and the next two pages, one video at a time. Private PNGs persist in `~/Library/Caches/mac-message-attachments-cleanup/frames-v1/`. The next successful scan removes frames for missing or changed videos. Press `p` to stop prefetching.

**Review kept files** with `Tab`. This view shows all local kept attachments regardless of age and disables deletion. Press `K` to remove protection, then `Tab` to return to the filtered list. Protection follows the exact file path.

## Inspiration

- [2ykwang/mac-cleanup-go](https://github.com/2ykwang/mac-cleanup-go) (macOS TUI cleaner)
- [dzogrim/MessagesAttachmentsCleanUp.sh](https://gist.github.com/dzogrim/7552134d4b0f4409c2dafa1bed080ea4) (shell script to remove attachments)
- [rmtbb/iMessageAttachmentsLinksExtractor.sh](https://gist.github.com/rmtbb/c77deb7a697b032d374c57cf96aa98c8) (shell script to extract attachments by conversation)
