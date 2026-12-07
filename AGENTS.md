# Repository instructions

## Markdown documentation

Leave a blank line before and after each bullet or numbered list item, including between consecutive items and around nested lists. In block quotes, use an empty quoted line (`>`) to keep the list inside the quote.

## Generated documentation

Do not edit or regenerate the generated Markdown in the `docs/` directories listed in `GENERATED_DOC_DIRS` in the `Makefile`, for example `tools/geneos/docs/`, including `COMMANDS.md`. Do not run the `tools/geneos/utils/docs` generator or `make docs` to refresh them. The release documentation build regenerates them.

Change the sources instead:

* The command documentation in each command's `_docs/*.md` file.

* The flag and command help text in the Go source.

* Hand-written files such as `README.md` and `CHANGELOG.md`.

If a change to a source makes the generated files out of date, leave them alone and do not mention it as a problem.
