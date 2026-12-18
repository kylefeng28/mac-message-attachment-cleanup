## macOS Messages App Attachments Cleanup

Interactive TUI to clean up attachments from Messages App history.

Inspired by:
- [2ykwang/mac-cleanup-go](https://github.com/2ykwang/mac-cleanup-go) (macOS TUI cleaner)
- [dzogrim/MessagesAttachmentsCleanUp.sh](https://gist.github.com/dzogrim/7552134d4b0f4409c2dafa1bed080ea4) (shell script to remove attachments)
- [rmtbb/iMessageAttachmentsLinksExtractor.sh](https://gist.github.com/rmtbb/c77deb7a697b032d374c57cf96aa98c8) (shell script to extract attachments by conversation)

Use `j`/`k` to move, `gg`/`G` to jump to the first/last filtered attachment, and `?` for help.

In a direct iTerm2 session, press `p` to preview a local image and Enter to return. macOS `sips` creates a temporary thumbnail.
