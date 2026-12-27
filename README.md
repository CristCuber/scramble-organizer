# Scramble Organizer

Sorts the Computer Display PDFs from a TNoodle scramble zip into folders that follow the competition schedule on the WCA website. It keeps the passcodes apart from the PDFs, so they do not stay on the computer that scramblers use.

## Before the competition

- **Do this while you have internet.** The program gets the schedule from the WCA website on every run. Opening the sorted PDFs later needs no internet.
- **Finish the schedule on the WCA website first**, with groups for every round. A round without groups gets an empty folder and a warning.
- **Use the zip from TNoodle as it is.** The program reads two files inside it: the Computer Display PDFs and their passcodes.

## Use the web page

1. Open the program. The page opens in your browser. Keep the program's window open while you use the page.
2. Enter the Competition ID (for example `PinklaoCubingMaster2026`), or paste the WCA competition link.
3. Choose the TNoodle zip. Enter its password if it has one.
4. Click **Organize scrambles**. The sorted PDFs download as `<competition name> - Sorted Scrambles.zip`.
5. Read the warnings, if there are any.
6. Click **Copy passcodes** and paste them in the [phone checklist](https://wca-scramble-checklist.github.io). Then clear them from the page.
7. Before scramblers use the computer, move the TNoodle zip off it: it holds the passcodes too. Then close the page and the program.

The page runs on your computer only (`127.0.0.1`). The scrambles and passcodes are not uploaded anywhere; only the Competition ID goes to the WCA website.

## Result

```
<venue>/
  <room>/
    2026-03-01/
      1_2x2x2_r1/
        2x2x2 Round 1 Scramble Set A.pdf
      2_3x3x3_r1/
        3x3x3 Round 1 Scramble Set A.pdf
        3x3x3 Round 1 Scramble Set B.pdf
    2026-03-02/
      3_3x3x3 Fewest Moves_r1_a1/
        3x3x3 Fewest Moves Round 1 Scramble Set A Attempt 1.pdf
```

- The number in front is the order by start time, across all days and rooms.
- Dates follow the venue's timezone.
- Group 1 uses Set A, group 2 uses Set B, and so on. Groups that share one set are not supported.
- Fewest Moves and Multiple Blindfolded have one folder per attempt (`_a1`, `_a2`), with Set A only.
- Characters that a folder name cannot hold, such as `/` and `:`, become `-` in venue and room names.

## Use the terminal

```bash
./scramble-organizer -cli -zip "/path/to/scrambles.zip"
```

The program asks for the Competition ID, and for the zip password if there is one. The result goes into a folder named `scramble` next to the program.

- **This mode saves the passcodes on the computer**, in `scramble/sortedPasscode.txt`. Move that file off the computer before scramblers use it.
- The `scramble` folder must be empty or not exist yet. If it still has files from an earlier run, the program stops and changes nothing. Move the old folder to the Trash, then run again.

| Option | Meaning |
|---|---|
| `-cli` | Run in the terminal instead of opening the web page |
| `-zip <file>` | With `-cli`: the scramble zip. Default: `<competition name>.zip` next to the program |
| `-port <number>` | Port for the web page. Default: 8080, or any free port if that one is taken |
| `-no-browser` | Do not open the web page automatically |

## If something goes wrong

| Message | What to do |
|---|---|
| Could not reach the WCA website | Check the internet connection. The program gives up after 30 seconds. |
| Competition was not found | Check the Competition ID. |
| Zip file is not for this competition | Check that the zip and the Competition ID belong together. The files in the zip must start with the short name or the full name that the competition has on the WCA website. |
| `moving "… Scramble Set C.pdf"` … no such file | The schedule has more groups than the zip has scramble sets. Correct the schedule, or generate the scrambles again. |
| Scramble sets that match no group (warning) | The zip has more sets than the schedule has groups. The extra PDFs are left out of the result. |

## Development

Needs Go 1.19 or later.

```bash
go run ./cmd
```

```bash
go test ./...
```

Build for macOS (Apple silicon) and Windows:

```bash
GOOS=darwin GOARCH=arm64 go build -o executable/scramble-organizer ./cmd
```

```bash
GOOS=windows GOARCH=amd64 go build -o executable/scramble-organizer.exe ./cmd
```

`executable/` is not in git.

| Folder | Contents |
|---|---|
| `cmd/` | Entry point and options |
| `organizer/` | Reads the schedule and the zip, sorts the PDFs, lists the passcodes |
| `web/` | Local web server and its page |

The phone checklist lives in its own repo, [wca-scramble-checklist.github.io](https://github.com/wca-scramble-checklist/wca-scramble-checklist.github.io), and reads the passcode list that this program writes. If you change the format of the list, update `testdata/passcodes.txt` in both repos (here it is in `organizer/testdata/`).
