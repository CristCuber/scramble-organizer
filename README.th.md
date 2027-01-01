# Scramble Organizer

[English](README.md) | **ภาษาไทย**

โปรแกรมนี้จัด Computer Display PDF จาก zip ของ TNoodle ลงโฟลเดอร์ตามตารางแข่งบนเว็บ WCA และแยก passcode ออกจาก PDF เพื่อไม่ให้ passcode ค้างอยู่ในคอมพิวเตอร์ที่ scrambler ใช้

**[ดาวน์โหลดเวอร์ชันล่าสุด](https://github.com/CristCuber/scramble-organizer/releases/latest)** สำหรับ Mac และ Windows โปรแกรมทั้งสองอยู่ใน zip เดียว และหน้าดาวน์โหลดบอกวิธีเปิดครั้งแรกไว้ด้วย

หน้าจอของโปรแกรมเป็นภาษาอังกฤษ คู่มือนี้จึงเขียนชื่อปุ่มและข้อความตามที่เห็นบนจอ

## ก่อนวันแข่ง

- **ทำตอนที่มีอินเทอร์เน็ต** โปรแกรมดึงตารางแข่งจากเว็บ WCA ทุกครั้งที่จัดไฟล์ ส่วนการเปิด PDF ที่จัดแล้วไม่ต้องใช้อินเทอร์เน็ต
- **ทำตารางแข่งบนเว็บ WCA ให้เสร็จก่อน** และใส่กลุ่มให้ครบทุกรอบ รอบที่ไม่มีกลุ่มจะได้โฟลเดอร์ว่างพร้อมคำเตือน ถ้ากลุ่มเปลี่ยนภายหลัง ดู [ถ้ากลุ่มเปลี่ยนภายหลัง](#groups-change)
- **ใช้ zip จาก TNoodle ตามเดิม ไม่ต้องแก้** โปรแกรมอ่าน 2 ไฟล์ข้างใน คือ Computer Display PDF และ passcode ของ PDF เหล่านั้น
- **สร้าง scramble สำรองไว้ด้วย** (ไม่บังคับ) ดู [Scramble สำรอง](#backup)

## ใช้ผ่านหน้าเว็บ

1. เปิดโปรแกรม หน้าเว็บจะเปิดขึ้นในเบราว์เซอร์ อย่าปิดหน้าต่างของโปรแกรมระหว่างใช้งาน
2. ใส่ Competition ID (เช่น `PinklaoCubingMaster2026`) หรือวางลิงก์งานแข่งจากเว็บ WCA
3. เลือก zip ของ TNoodle และ zip สำรองถ้ามี ถ้า zip มีรหัสผ่านให้ใส่ด้วย
4. กด **Organize scrambles** เบราว์เซอร์จะดาวน์โหลด PDF ที่จัดแล้วเป็นไฟล์ `<ชื่องานแข่ง> - Sorted Scrambles.zip` ถ้าเลือก zip สำรองไว้ PDF สำรองจะอยู่ในไฟล์เดียวกัน
5. อ่านคำเตือน ถ้ามี
6. ถ้าใช้ zip สำรอง ให้ตรวจชื่อ วันที่ และจำนวน set บนหน้าเว็บก่อนนำไฟล์ที่ดาวน์โหลดไปใช้ ถ้าเลือก zip ผิด ให้ย้ายไฟล์ที่ดาวน์โหลดลงถังขยะ แล้วจัดใหม่ด้วย zip ที่ถูกต้อง
7. นำ passcode ไปใส่ [Scramble Desk](https://scramble-desk.github.io) บนมือถือ ด้วยวิธีใดวิธีหนึ่งด้านล่าง แล้วล้าง passcode ออกจากหน้าเว็บ
8. ก่อนให้ scrambler ใช้คอมพิวเตอร์ ให้ย้าย zip ของ TNoodle ออกจากเครื่อง เพราะในนั้นมี passcode อยู่ด้วย ถ้าดาวน์โหลดไฟล์ล็อกไว้ ให้ย้ายออกเช่นกัน จากนั้นปิดหน้าเว็บและโปรแกรม

หน้าเว็บนี้ทำงานในคอมพิวเตอร์ของคุณเท่านั้น (`127.0.0.1`) ไม่มีการอัปโหลด scramble หรือ passcode ไปที่ใด สิ่งเดียวที่ส่งไปยังเว็บ WCA คือ Competition ID

### นำ passcode ไปใส่มือถือ

- **คัดลอกแล้ววาง** ใช้เมื่อคอมพิวเตอร์กับมือถือใช้คลิปบอร์ดร่วมกัน เช่น Mac กับ iPhone กด **Copy passcodes** แล้วกด **Paste scramble passcodes** บนมือถือ มือถือจะบอกจำนวน set ที่พบ ให้เทียบกับตัวเลข **PDFs** ในผลลัพธ์บนคอมพิวเตอร์
- **ไฟล์ล็อก** ใช้กับมือถืออื่น ๆ กด **Download locked file** แล้วจดคำ 4 คำไว้ ส่งไฟล์ไปที่มือถือ กด **Open from a file** แล้วพิมพ์คำทั้ง 4

ไฟล์ล็อกส่งทางแชตหรืออีเมลได้ เพราะเปิดได้ด้วยคำ 4 คำนั้นเท่านั้น ห้ามส่งคำไปพร้อมกับไฟล์ คุณส่งไฟล์เดียวกันให้ Delegate ทุกคนได้ แล้วบอกคำกันต่อหน้า ทุกครั้งที่จัดไฟล์ใหม่ โปรแกรมจะสร้างคำชุดใหม่ ซึ่งเปิดไฟล์เก่าไม่ได้

Scramble Desk เปิดไฟล์ passcode ของ TNoodle โดยตรงได้ด้วย แต่ไฟล์นั้นไม่ได้ล็อก จึงควรใช้ไฟล์ล็อกถ้าทำได้ ไฟล์ที่มีคำว่า `ORDERED` ในชื่อก็ใช้ได้ เพราะมี passcode ชุดเดียวกัน ต่างกันแค่ลำดับ

มือถือตรวจอะไรให้บ้าง และตรวจอะไรไม่ได้ อ่านได้ใน[คู่มือของ Scramble Desk](https://github.com/scramble-desk/scramble-desk.github.io/blob/main/README.th.md#check) ไม่ว่าใช้วิธีไหน ให้ลองเปิด PDF หนึ่งไฟล์ด้วย passcode ก่อนวันแข่ง

<a id="result"></a>

## ผลลัพธ์

```
BACKUP/                                          มีเฉพาะเมื่อใช้ zip สำรอง
  3x3x3/
    BACKUP 3x3x3 Round 1 Scramble Set A.pdf
    BACKUP 3x3x3 Round 1 Scramble Set B.pdf
<ห้อง>/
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

ถ้ามีหลายห้อง แต่ละห้องจะมีเฉพาะกลุ่มของตัวเอง ส่วนชั้นสถานที่จะมีเฉพาะเมื่อตารางแข่งมีหลายสถานที่:

```
<สถานที่>/
  Blue Room/
    2026-03-01/
      02_Pyraminx_r1/
      04_3x3x3_r1/          Set B, D
  Red Room/
    2026-03-01/
      01_2x2x2_r1/
      03_3x3x3_r1/          Set A, C
```

- เลขข้างหน้าคือลำดับตามเวลาเริ่ม นับต่อกันทุกวันและทุกห้อง ตรงกับเลขในตารางบนหน้าเว็บ เลขในห้องหนึ่งจึงอาจข้ามได้
- รอบที่ไม่มีกลุ่มจะได้โฟลเดอร์ว่าง
- วันที่เป็นไปตามเขตเวลาของสถานที่แข่ง
- กลุ่ม 1 ใช้ Set A กลุ่ม 2 ใช้ Set B ไปเรื่อย ๆ โปรแกรมไม่รองรับหลายกลุ่มที่ใช้ set เดียวกัน
- Fewest Moves และ Multiple Blindfolded มีโฟลเดอร์แยกตาม attempt (`_a1`, `_a2`) และใช้ Set A เท่านั้น ถ้า attempt เดียวกันอยู่หลายห้อง ทุกห้องจะได้สำเนาของ PDF เดียวกัน พร้อมคำเตือน
- อักขระที่ใช้ในชื่อโฟลเดอร์ไม่ได้ เช่น `/` และ `:` ในชื่อสถานที่และชื่อห้อง จะเปลี่ยนเป็น `-` ถ้าห้องหรือสถานที่ชื่อ `BACKUP` จะเติม `_` ต่อท้าย เพื่อไม่ให้ปนกับโฟลเดอร์สำรอง

<a id="backup"></a>

## Scramble สำรอง

zip สำรองคือ zip ของ TNoodle อีกไฟล์ที่มี set เผื่อไว้ ใช้เมื่อ set หลักใช้ไม่ได้ หรือ extra scramble ของ set หลักหมด

**วิธีสร้าง**

- วิธีที่ง่ายที่สุดคือเลือกงานแข่งเดิมใน TNoodle แล้วสร้างอีกครั้ง รอบ format และจำนวน set จะถูกต้องเอง
- zip ที่กำหนดเองก็ใช้ได้ จะตั้งชื่อ รอบ และจำนวน set อย่างไรก็ได้ แต่ให้ใช้ format เดียวกับรอบจริง (set แบบ mean of 3 สั้นเกินไปสำหรับรอบ average of 5) และตั้งชื่อที่คุณจะจำได้ภายหลัง
- zip ทั้งสองไฟล์ต้องใช้รหัสผ่านเดียวกัน
- ตัดสินใจว่า zip ไหนเป็นตัวสำรองก่อนที่ใครจะเห็น scramble และห้ามใช้ zip จากงานแข่งก่อนหน้า

**สิ่งที่ได้**

โฟลเดอร์ `BACKUP` ในผลลัพธ์เดียวกัน ข้างในมีหนึ่งโฟลเดอร์ต่อหนึ่ง event ดู [ผลลัพธ์](#result) โฟลเดอร์นี้อยู่ข้างโฟลเดอร์ห้อง หรือข้างโฟลเดอร์สถานที่ถ้ามีหลายสถานที่

เลขรอบในชื่อไฟล์คือรอบใน zip สำรอง set สำรองใช้แทนรอบไหนก็ได้ของ event เดียวกัน passcode สำรองจะถูกคัดลอกไปพร้อมกับ passcode หลัก และ Scramble Desk แสดงไว้หลังปุ่ม **Backup** ในแต่ละรอบ

**ในวันแข่ง** (เป็นคำแนะนำ ไม่ใช่กฎของ WCA)

- เมื่อต้องให้ extra attempt ให้ใช้ E1 และ E2 ของ set หลักก่อน จากนั้น extra ครั้งที่ 3 ของผู้แข่งขัน (E3) ใช้ scramble ที่ 1 ของ set สำรอง E4 ใช้ scramble ที่ 2 ไปเรื่อย ๆ ส่วน Fewest Moves และ Multiple Blindfolded นั้น TNoodle ไม่ได้สร้าง E1 และ E2 ให้
- set สำรองหนึ่งชุดใช้กับกลุ่มเดียวเท่านั้น
- เขียนลงใบบันทึกผล (score sheet) เช่น `E3 = BACKUP R1 Set A #1` เพราะเครื่องหมายที่ติ๊กในมือถือแต่ละเครื่องไม่ได้แชร์ถึงกัน

**หลังวันแข่ง**

- เก็บ zip ทั้งสองไฟล์ไว้ตามเดิม ไฟล์ JSON อยู่ในโฟลเดอร์ `Interchange` ของแต่ละ zip
- ถ้าใช้ scramble สำรอง ให้เพิ่ม scramble เหล่านั้นลงในสำเนาของไฟล์ JSON จาก zip หลัก ในรอบและกลุ่มที่ใช้จริง แล้วอัปโหลดไฟล์นั้นไฟล์เดียวที่หน้า Upload Scrambles ของงานแข่ง
- ทำขั้นตอนนี้ก่อนอัปโหลดครั้งแรก เว็บ WCA จะข้ามไฟล์ที่มี `version` และ `generationDate` ตรงกับไฟล์ที่เคยอัปโหลด ถ้าอัปโหลดไฟล์ที่ยังไม่ได้แก้ไปแล้ว ให้ลบไฟล์นั้นบนเว็บก่อน ข้อสุดท้ายนี้มาจากการอ่านซอร์สโค้ดของเว็บ ยังไม่ได้ทดลองจริง

<a id="groups-change"></a>

## ถ้ากลุ่มเปลี่ยนภายหลัง

ผลลัพธ์ passcode ที่คัดลอกไว้ และไฟล์ล็อก จะไม่เปลี่ยนตามเอง

- **กลุ่มเพิ่ม:** กลุ่มใหม่แต่ละกลุ่มต้องมี scramble เพิ่มหนึ่ง set ถ้าใน zip มีอยู่แล้ว ให้จัดไฟล์อีกครั้งด้วย zip เดิม ถ้าไม่มี ให้ใช้ set สำรอง หรือสร้าง scramble ใหม่ใน TNoodle ตามจำนวน set ใหม่
- **กลุ่มลด:** ไม่ต้องทำอะไร set ท้าย ๆ จะไม่ถูกใช้

หลังจัดไฟล์อีกครั้ง ให้คัดลอก passcode หรือดาวน์โหลดไฟล์ล็อกใหม่ แล้วใน Scramble Desk กด **⋯** ตามด้วย **Add passcodes** มือถือจะเติมเฉพาะส่วนที่ขาด และยังจำ set ที่เปิดไปแล้ว

ถ้าสร้าง scramble ใหม่ใน TNoodle ทุก set จะเป็นชุดใหม่ทั้งหมด ให้ใส่เฉพาะ PDF ของกลุ่มใหม่ลงในคอมพิวเตอร์สำหรับ scramble หรือเปลี่ยน PDF ของทุก set ที่ยังไม่ได้เปิด แล้วกด **Replace … not opened yet** บนมือถือ PDF แต่ละไฟล์เปิดได้ด้วย passcode จาก zip เดียวกันเท่านั้น

## ใช้ผ่านเทอร์มินัล

```bash
./scramble-organizer -cli -zip "/path/to/scrambles.zip"
```

ถ้ามี zip สำรอง:

```bash
./scramble-organizer -cli -zip "/path/to/scrambles.zip" -backup "/path/to/backup.zip"
```

โปรแกรมจะถาม Competition ID และรหัสผ่านของ zip ถ้ามี ผลลัพธ์อยู่ในโฟลเดอร์ `scramble` ข้างตัวโปรแกรม ส่วน PDF สำรองอยู่ใน `scramble/BACKUP`

- **โหมดนี้บันทึก passcode ลงในคอมพิวเตอร์** ที่ `scramble/sortedPasscode.txt` ให้ย้ายไฟล์นั้นออกจากเครื่องก่อนให้ scrambler ใช้
- โฟลเดอร์ `scramble` ต้องว่างหรือยังไม่มีอยู่ ถ้ายังมีไฟล์จากครั้งก่อน โปรแกรมจะหยุดโดยไม่เปลี่ยนอะไร ให้ย้ายโฟลเดอร์เก่าลงถังขยะแล้วรันใหม่

| ตัวเลือก | ความหมาย |
|---|---|
| `-cli` | ทำงานในเทอร์มินัล แทนการเปิดหน้าเว็บ |
| `-zip <file>` | ใช้กับ `-cli`: zip ของ scramble ค่าเริ่มต้นคือ `<ชื่องานแข่ง>.zip` ข้างตัวโปรแกรม |
| `-backup <file>` | ใช้กับ `-cli`: zip ของ TNoodle อีกไฟล์ที่มี set สำรอง |
| `-port <number>` | พอร์ตของหน้าเว็บ ค่าเริ่มต้นคือ 8080 ถ้าไม่ว่างจะใช้พอร์ตอื่นที่ว่าง |
| `-no-browser` | ไม่ต้องเปิดหน้าเว็บให้อัตโนมัติ |

## เมื่อมีปัญหา

| ข้อความ | วิธีแก้ |
|---|---|
| Could not reach the WCA website | ตรวจอินเทอร์เน็ต โปรแกรมจะเลิกรอหลังผ่านไป 30 วินาที |
| Competition was not found | ตรวจ Competition ID |
| Zip file is not for this competition | ตรวจว่า zip กับ Competition ID เป็นของงานเดียวกัน ชื่อไฟล์ใน zip ต้องขึ้นต้นด้วยชื่อย่อหรือชื่อเต็มของงานตามเว็บ WCA โดยไม่ต้องมีเครื่องหมายกำกับอักษรก็ได้ เหมือนที่ TNoodle ทำ (`Cafe` แทน `Café`) |
| This version of the program does not know an event | ตารางแข่งบนเว็บ WCA มี event ที่โปรแกรมไม่รู้จัก ให้ใช้โปรแกรมรุ่นใหม่กว่า หรือเพิ่ม event ใน `organizer/const.go` โดยใช้ชื่อเดียวกับที่ TNoodle ตั้งให้ PDF แล้ว build ใหม่ |
| … is in the WCA schedule more than once (คำเตือน) | attempt ของ Fewest Moves หรือ Multiple Blindfolded อยู่หลายห้อง และทุกห้องใช้ scramble เดียวกัน ให้ตรวจว่าทุกห้องแข่งพร้อมกัน |
| `moving "… Scramble Set C.pdf"` … no such file | ตารางแข่งมีกลุ่มมากกว่าจำนวน set ใน zip ให้แก้ตารางแข่ง หรือสร้าง scramble ใหม่ |
| Scramble sets that match no group (คำเตือน) | zip มี set มากกว่าจำนวนกลุ่มในตารางแข่ง PDF ที่เกินจะไม่อยู่ในผลลัพธ์ |
| The zip password is incorrect | พิมพ์รหัสผ่านใหม่ ถ้าแน่ใจว่าถูกแล้ว zip อาจเสีย ให้คัดลอกใหม่จากที่ที่ TNoodle บันทึกไว้ |
| The backup zip holds the same scrambles | คุณเลือก zip เดียวกันสองครั้ง หรือเลือกสำเนาของไฟล์เดิม ให้สร้าง zip อีกไฟล์ใน TNoodle |
| The password does not open the backup zip | สร้าง zip สำรองใหม่ โดยใช้รหัสผ่านเดียวกับ zip หลัก |
| The passcode list is damaged, or incomplete (บนมือถือ) | มีข้อความเกินมาหรือหายไประหว่างทาง ให้กด **Copy passcodes** แล้ววางใหม่ หรือใช้ไฟล์ล็อก |
| The words do not fit this file (บนมือถือ) | คำเหล่านั้นเป็นของไฟล์อื่น ทุกครั้งที่จัดไฟล์จะได้คำชุดใหม่ และไฟล์ที่ส่งจากมือถือก็มีคำของตัวเอง ให้ใช้คำที่มากับไฟล์นี้ หรือดาวน์โหลดไฟล์ล็อกใหม่ |
| No backup sets for: … | zip สำรองไม่มี set ของ event เหล่านี้ Scramble Desk จะไม่แสดงปุ่ม Backup ให้ จนกว่าคุณจะเพิ่ม passcode สำรองของ event นั้นในมือถือ |
| This is not a passcode list (บนมือถือ) | บรรทัดแรกหายไป หรือคัดลอกอย่างอื่นมา ให้กด **Copy passcodes** แล้ววางใหม่ ไฟล์ล็อกใช้วิธีวางไม่ได้ ต้องกด **Open from a file** ถ้ายังไม่ได้ แสดงว่ามือถือยังใช้หน้าเว็บรุ่นเก่าที่อ่าน set สำรองไม่ได้ ให้เปิดหน้าเว็บตอนมีอินเทอร์เน็ตหนึ่งครั้ง ปิด แล้วเปิดใหม่ |

## สำหรับนักพัฒนา

ต้องใช้ Go 1.19 ขึ้นไป

```bash
go run ./cmd
```

```bash
go test ./...
```

Build สำหรับ macOS (Apple silicon) และ Windows:

```bash
GOOS=darwin GOARCH=arm64 go build -o executable/scramble-organizer ./cmd
```

```bash
GOOS=windows GOARCH=amd64 go build -o executable/scramble-organizer.exe ./cmd
```

สร้าง zip เดียวสำหรับแจก มีทั้งโปรแกรม Mac (Apple silicon และ Intel) และ Windows ให้รันบน Mac ที่มี command line tools ของ Xcode และตั้ง `version` ให้ตรงกับเลขใน `web/index.html`:

```bash
version=1.0 && build=$(mktemp -d) && out="$build/Scramble Organizer $version" && mkdir -p "$out/Mac" "$out/Windows" executable &&
GOOS=darwin GOARCH=arm64 go build -trimpath -o "$build/arm64" ./cmd &&
GOOS=darwin GOARCH=amd64 go build -trimpath -o "$build/amd64" ./cmd &&
GOOS=windows GOARCH=amd64 go build -trimpath -o "$out/Windows/scramble-organizer.exe" ./cmd &&
lipo -create -output "$out/Mac/scramble-organizer" "$build/arm64" "$build/amd64" &&
codesign --force --sign - "$out/Mac/scramble-organizer" &&
(cd "$build" && zip -rX "$OLDPWD/executable/scramble-organizer-$version.zip" "Scramble Organizer $version")
```

โฟลเดอร์ `executable/` ไม่ได้อยู่ใน git

ก่อนออกเวอร์ชันใหม่ทุกครั้ง ให้เพิ่มเลขเวอร์ชันข้างชื่อโปรแกรมใน `web/index.html` และติด git tag เลขเดียวกันที่ commit นั้น

| โฟลเดอร์ | เนื้อหา |
|---|---|
| `cmd/` | จุดเริ่มต้นของโปรแกรมและตัวเลือกต่าง ๆ |
| `organizer/` | อ่านตารางแข่งและ zip จัด PDF และทำรายการ passcode |
| `web/` | เว็บเซิร์ฟเวอร์ในเครื่องและหน้าเว็บ |

หน้าเว็บบนมือถือคือ Scramble Desk ซึ่งอยู่ใน repo ของตัวเอง [scramble-desk.github.io](https://github.com/scramble-desk/scramble-desk.github.io) และอ่านรายการ passcode กับไฟล์ล็อกที่โปรแกรมนี้สร้าง รวมถึงไฟล์ passcode ของ TNoodle ด้วย ถ้าเปลี่ยนรูปแบบของรายการหรือไฟล์ล็อก ให้อัปเดต `passcodes.txt`, `passcodes-backup.txt` และ `passcodes-locked.txt` ในโฟลเดอร์ `testdata` ของทั้งสอง repo (ใน repo นี้คือ `organizer/testdata/`) คำสั่ง `UPDATE_TESTDATA=1 go test ./organizer` จะสร้าง `passcodes-locked.txt` ใหม่ ถ้า WCA มี event ใหม่ ให้เพิ่มใน `organizer/const.go` ที่นี่ และใน `wcif.js` ที่ repo นั้น
