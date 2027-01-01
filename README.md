# Scramble Organizer

**English** | [ภาษาไทย](README.th.md)

Sorts the Computer Display PDFs from a TNoodle scramble zip into folders that follow the competition schedule on the WCA website. It keeps the passcodes apart from the PDFs, so they do not stay on the computer that scramblers use.

**[Download the latest version](https://github.com/CristCuber/scramble-organizer/releases/latest)** for Mac and Windows. One zip holds both programs, and the page says how to open yours the first time.

## Before the competition

- **Do this while you have internet.** The program gets the schedule from the WCA website on every run. Opening the sorted PDFs later needs no internet.
- **Finish the schedule on the WCA website first**, with groups for every round. A round without groups gets an empty folder and a warning. If the groups change later, see [If the groups change later](#if-the-groups-change-later).
- **Use the zip from TNoodle as it is.** The program reads two files inside it: the Computer Display PDFs and their passcodes.
- **Make backup scrambles too** (optional). See [Backup scrambles](#backup-scrambles).

## Use the web page

1. Open the program. The page opens in your browser. Keep the program's window open while you use the page.
2. Enter the Competition ID (for example `PinklaoCubingMaster2026`), or paste the WCA competition link.
3. Choose the TNoodle zip, and the backup zip if you have one. Enter the zip password if there is one.
4. Click **Organize scrambles**. The sorted PDFs download as `<competition name> - Sorted Scrambles.zip`, together with the backup PDFs if you chose a backup zip.
5. Read the warnings, if there are any.
6. With a backup zip: check its name, date and number of sets on the page before you use the download. If it is the wrong zip, move the download to the Trash and organize again with the right one.
7. Bring the passcodes to [Scramble Desk](https://scramble-desk.github.io) on your phone, in one of the two ways below. Then clear them from the page.
8. Before scramblers use the computer, move the TNoodle zips off it: they hold the passcodes too. Move the locked file off it as well, if you downloaded it. Then close the page and the program.

The page runs on your computer only (`127.0.0.1`). The scrambles and passcodes are not uploaded anywhere; only the Competition ID goes to the WCA website.

### Bring the passcodes to your phone

- **Copy and paste**, when the computer and the phone share a clipboard, such as a Mac and an iPhone. Click **Copy passcodes**, then press **Paste scramble passcodes** on the phone. The phone then shows how many sets it found: compare that with **PDFs** in the result on the computer.
- **Locked file**, for any other phone. Click **Download locked file** and write down the 4 words. Send the file to the phone, press **Open from a file** there, and type the words.

The locked file can go through a chat or email, because it opens only with the words. Never send the words together with the file. You can give the same file to every Delegate, and tell them the words in person. Each new run makes new words, which do not open an older file.

Scramble Desk can also open TNoodle's own passcode file. That file is not locked, so use the locked file when you can. The file with `ORDERED` in its name works too: it has the same passcodes in another order.

What the phone checks, and what it cannot see, is in [Scramble Desk's guide](https://github.com/scramble-desk/scramble-desk.github.io#how-the-page-checks-what-you-give-it). In any case, open one PDF with its passcode before the competition.

## Result

```
BACKUP/                                          only with a backup zip
  3x3x3/
    BACKUP 3x3x3 Round 1 Scramble Set A.pdf
    BACKUP 3x3x3 Round 1 Scramble Set B.pdf
<room>/
  2026-03-01/
    01_2x2x2_r1/
      2x2x2 Round 1 Scramble Set A.pdf
    02_3x3x3_r1/
      3x3x3 Round 1 Scramble Set A.pdf
      3x3x3 Round 1 Scramble Set B.pdf
  2026-03-02/
    03_3x3x3 Fewest Moves_r1_a1/
      3x3x3 Fewest Moves Round 1 Scramble Set A Attempt 1.pdf
```

With more than one room, each room has only its own groups. The venue folder is there only when the schedule has more than one venue:

```
<venue>/
  Blue Room/
    2026-03-01/
      02_Pyraminx_r1/
      04_3x3x3_r1/          Sets B, D
  Red Room/
    2026-03-01/
      01_2x2x2_r1/
      03_3x3x3_r1/          Sets A, C
```

- The number in front is the order by start time, across all days and rooms. It is the same number as in the table on the page, so the numbers in one room can skip.
- A round without groups has an empty folder.
- Dates follow the venue's timezone.
- Group 1 uses Set A, group 2 uses Set B, and so on. Groups that share one set are not supported.
- Fewest Moves and Multiple Blindfolded have one folder per attempt (`_a1`, `_a2`), with Set A only. If an attempt is in more than one room, each room gets a copy of the same PDF, with a warning.
- Characters that a folder name cannot hold, such as `/` and `:`, become `-` in venue and room names. A room or venue with the name `BACKUP` gets a `_` at the end, so that it stays apart from the backup folder.

## Backup scrambles

A backup zip is a second TNoodle zip with spare sets, for when a set cannot be used or its extra scrambles run out.

**Make it**

- The simplest way is to select the competition in TNoodle and generate again. The rounds, formats and number of sets are then right.
- A zip made by hand works too, with any name, rounds and number of sets. Use the same format as the real rounds (a mean of 3 set is too short for an average of 5 round), and give it a name that you will recognize later.
- Both zips must have the same password.
- Decide which zip is the backup before anyone sees a scramble, and never use a zip from an earlier competition.

**What you get**

A folder `BACKUP` in the same result, with one folder per event: see [Result](#result). It is next to the rooms, or next to the venues if there are more than one.

The round in the name is the one in the backup zip. Any set can stand in for any round of its event. The passcodes are copied together with the main ones, and Scramble Desk shows them behind a **Backup** button in each round.

**At the competition** (suggestions, not WCA rules)

- For an extra attempt, use E1 and E2 of the main set first. Then a competitor's third extra (E3) is scramble 1 of the backup set, E4 is scramble 2, and so on. TNoodle makes no E1 and E2 for Fewest Moves and Multiple Blindfolded.
- Use one backup set for one group only.
- Write it on the score sheet, for example `E3 = BACKUP R1 Set A #1`. Phones do not share their ticks.

**After the competition**

- Keep both zips as they are. The JSON file is in the `Interchange` folder of each zip.
- If you used backup scrambles, add them to a copy of the main zip's JSON file, in the round and group where you used them. Then upload that one file on the competition's Upload Scrambles page.
- Do this before the first upload. The WCA website skips a file with the same `version` and `generationDate` as an earlier upload, so if you already uploaded the unedited file, delete it there first. This last point comes from the website's source code and has not been tried.

## If the groups change later

The result, the copied passcodes and the locked file do not change by themselves.

- **More groups:** each new group needs one more scramble set. If the zip already has it, run the program again with the same zip. If not, use a backup set, or generate the scrambles again in TNoodle with the new number of sets.
- **Fewer groups:** nothing to do. The last sets are not used.

After you ran the program again, copy the passcodes or download the locked file again. In Scramble Desk press **⋯**, then **Add passcodes**: it fills in only what is missing, and keeps the sets that were opened.

If you generated the scrambles again, every set is new. Put only the new group's PDF on the scramble computer, or replace all PDFs of the sets that were not opened yet and press **Replace … not opened yet** on the phone. A PDF opens only with the passcode from the same zip.

## Use the terminal

```bash
./scramble-organizer -cli -zip "/path/to/scrambles.zip"
```

With a backup zip:

```bash
./scramble-organizer -cli -zip "/path/to/scrambles.zip" -backup "/path/to/backup.zip"
```

The program asks for the Competition ID, and for the zip password if there is one. The result goes into a folder named `scramble` next to the program, with the backup PDFs in `scramble/BACKUP`.

- **This mode saves the passcodes on the computer**, in `scramble/sortedPasscode.txt`. Move that file off the computer before scramblers use it.
- The folder `scramble` must be empty or not exist yet. If it still has files from an earlier run, the program stops and changes nothing. Move the old folder to the Trash, then run again.

| Option | Meaning |
|---|---|
| `-cli` | Run in the terminal instead of opening the web page |
| `-zip <file>` | With `-cli`: the scramble zip. Default: `<competition name>.zip` next to the program |
| `-backup <file>` | With `-cli`: a second TNoodle zip with spare sets |
| `-port <number>` | Port for the web page. Default: 8080, or any free port if that one is taken |
| `-no-browser` | Do not open the web page automatically |

## If something goes wrong

| Message | What to do |
|---|---|
| Could not reach the WCA website | Check the internet connection. The program gives up after 30 seconds. |
| Competition was not found | Check the Competition ID. |
| Zip file is not for this competition | Check that the zip and the Competition ID belong together. The files in the zip must start with the short name or the full name that the competition has on the WCA website. Accents may be left out, as TNoodle does (`Cafe` for `Café`). |
| This version of the program does not know an event | The WCA schedule has an event that the program lacks. Get a newer version, or add the event to `organizer/const.go` with the name that TNoodle gives its PDFs, and build again. |
| … is in the WCA schedule more than once (warning) | A Fewest Moves or Multiple Blindfolded attempt is in several rooms, and each has the same scrambles. Check that the rooms hold it at the same time. |
| `moving "… Scramble Set C.pdf"` … no such file | The schedule has more groups than the zip has scramble sets. Correct the schedule, or generate the scrambles again. |
| Scramble sets that match no group (warning) | The zip has more sets than the schedule has groups. The extra PDFs are left out of the result. |
| The zip password is incorrect | Type the password again. If you are sure that it is right, the zip may be damaged: copy it again from where TNoodle saved it. |
| The backup zip holds the same scrambles | You chose the same zip twice, or a copy of it. Generate another one in TNoodle. |
| The password does not open the backup zip | Generate the backup zip again with the same password as the main zip. |
| The passcode list is damaged, or incomplete (on the phone) | Text was added or left out on the way. Click **Copy passcodes** and paste again, or use the locked file. |
| The words do not fit this file (on the phone) | The words belong to another file. Each run of the program makes new words, and a file that a phone sends has its own. Use the words that came with this file, or download the locked file again. |
| No backup sets for: … | The backup zip has nothing for these events. Scramble Desk shows no Backup button for them, until you add backup passcodes for them there. |
| This is not a passcode list (on the phone) | The first line is missing, or something else was copied: click **Copy passcodes** and paste again. A locked file cannot be pasted: use **Open from a file**. If that does not help, the phone still has an older version of the page, which cannot read backup sets. Open it once with internet, close it, then open it again. |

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

Build one zip to share, with the Mac program (Apple silicon and Intel) and the Windows program. Run this on a Mac with Xcode's command line tools, and set `version` to the one in `web/index.html`:

```bash
version=1.0 && build=$(mktemp -d) && out="$build/Scramble Organizer $version" && mkdir -p "$out/Mac" "$out/Windows" executable &&
GOOS=darwin GOARCH=arm64 go build -trimpath -o "$build/arm64" ./cmd &&
GOOS=darwin GOARCH=amd64 go build -trimpath -o "$build/amd64" ./cmd &&
GOOS=windows GOARCH=amd64 go build -trimpath -o "$out/Windows/scramble-organizer.exe" ./cmd &&
lipo -create -output "$out/Mac/scramble-organizer" "$build/arm64" "$build/amd64" &&
codesign --force --sign - "$out/Mac/scramble-organizer" &&
(cd "$build" && zip -rX "$OLDPWD/executable/scramble-organizer-$version.zip" "Scramble Organizer $version")
```

`executable/` is not in git.

Before every release, raise the version next to the title in `web/index.html`, and give the commit the same git tag.

| Folder | Contents |
|---|---|
| `cmd/` | Entry point and options |
| `organizer/` | Reads the schedule and the zip, sorts the PDFs, lists the passcodes |
| `web/` | Local web server and its page |

The phone page, Scramble Desk, lives in its own repo, [scramble-desk.github.io](https://github.com/scramble-desk/scramble-desk.github.io), and reads the passcode list and the locked file that this program writes. It can also read TNoodle's own passcode file. If you change the format of the list or of the locked file, update `passcodes.txt`, `passcodes-backup.txt` and `passcodes-locked.txt` in the `testdata` folder of both repos (here it is `organizer/testdata/`). `UPDATE_TESTDATA=1 go test ./organizer` writes a new `passcodes-locked.txt`. A new WCA event goes into `organizer/const.go` here and `wcif.js` there.
