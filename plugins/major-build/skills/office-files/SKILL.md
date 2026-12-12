---
name: office-files
description: Use when reading or editing a Word (.docx) or Excel (.xlsx) file, especially an existing one the user keeps in OneDrive, SharePoint or Google Drive. How to edit it in place with python-docx, openpyxl and lxml, keeping comments, tracked changes and formatting.
---

# Office files

Use `python-docx`, `openpyxl` and `lxml`; never write your own OOXML parser or zip-patching library. The Major orchestrator has them installed. Elsewhere, if `python3 -c 'import docx, openpyxl, lxml'` fails, run `pip install python-docx openpyxl lxml`.

## Keep the context small

- Dump a document once to a text file with an index per paragraph, table cell or sheet row, then `grep` and `sed -n` that file. Never `Read` raw `document.xml` or sheet XML into the conversation.
- Put each edit in a script file and rerun it from the original download, so a fix is a small change to the script, not a fresh rewrite.
- Change only what the request asks for. Read data beyond the two files (other drive files, exports, databases) only when the request needs a figure or fact that the files don't hold.

## Word (.docx)

- `docx.Document(path)` keeps the XML it doesn't model, so comments, replies, tracked changes and styles survive a load and save.
- Edit text by changing `run.text`. Never assign `paragraph.text`, because it deletes every run, including comment anchors and tracked-change runs.
- Comments: `doc.comments` lists them (author, text). `doc.add_comment(runs, text=..., author=..., initials=...)` adds one.
- Tracked changes have no python-docx API. Find them with lxml on `paragraph._p`: `w:ins` holds inserted runs and `w:del` holds deleted ones, with `w:delText` in place of `w:t`. Treat accepted text as everything outside `w:del`.
- To insert a paragraph after another, deep-copy its `_p` element, then edit the copy's runs. The copy keeps its style and numbering.

## Excel (.xlsx)

- With `openpyxl.load_workbook(path)`, cell values, styles, merges, formulas, data validation and conditional formatting survive a save. Images, charts, shapes and pivot tables do not.
- For a workbook that has any of those, edit the sheet XML with lxml inside a copy of the zip, and rewrite only the changed parts.
- Excel doesn't recalculate on save, and no spreadsheet engine is installed. Write formulas, not computed values, and set `wb.calculation.fullCalcOnLoad = True` so Excel recalculates when the file is opened.
- `load_workbook(path, data_only=True)` reads cached values. Use it only for reading, never for a workbook you will save.

## Verify before you upload

Reopen the saved file with the same library and diff its text dump against the original's. Every change should appear in the diff, and nothing else should.
