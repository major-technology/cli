---
name: office-files
description: Use when reading or editing a Word (.docx) or Excel (.xlsx) file, especially an existing one the user keeps in OneDrive, SharePoint or Google Drive. Excel in OneDrive for Business or SharePoint is edited in place through the Microsoft Graph workbook API; Word, and any file that must be downloaded, is edited with python-docx, openpyxl and lxml, keeping comments, tracked changes and formatting.
---

# Office files

Google Docs and Sheets files are not Office files: change them through their own connectors. This skill covers .docx and .xlsx files.

## Keep the context small

- Read only the ranges, sheets or paragraphs the request touches. For a downloaded file, dump it once to a text file with an index per paragraph, table cell or sheet row, then `grep` and `sed -n` that file. Never `Read` raw `document.xml` or sheet XML into the conversation.
- Put each edit in a script file and rerun it from the original, so a fix is a small change to the script, not a fresh rewrite.
- Change only what the request asks for. Read data beyond the files (other drive files, exports, databases) only when the request needs a figure or fact that the files don't hold.

## Excel in OneDrive for Business or SharePoint: edit in place

The Graph workbook API edits the live file. Excel recalculates formulas, charts, pivots, images and other people's edits stay intact, and each change lands in the file's version history. Use it by default for these files. It does not work for OneDrive personal (consumer) drives or for `.xls` files: download those instead.

Make the calls with the connector's `http_proxy_invoke` (or `http_proxy_get` for reads), or with its client in a script. Every path below starts with `/v1.0/drives/{drive-id}/items/{item-id}/workbook` (or `/v1.0/me/drive/items/{item-id}/workbook` for the signed-in user's own drive):

1. `POST .../createSession` with `{"persistChanges": true}`, then send its `id` as a `workbook-session-id` header on every later call. A session idles out after about 5 minutes and then answers `404`: create a new one.
2. Read what you need: `GET .../worksheets`, `GET .../worksheets/{name}/usedRange(valuesOnly=true)?$select=address,values,formulas`, or a fixed `range(address='A1:F40')`. For an Excel table: `GET .../tables/{name}/rows`.
3. Write: `PATCH .../worksheets/{name}/range(address='B4:D4')` with `values`, `formulas` or `numberFormat` as 2D arrays the size of the range. `null` leaves a cell as it is and `""` clears it. Add table rows with `POST .../tables/{name}/rows/add` and a sheet with `POST .../worksheets/add` `{"name": "..."}`.
4. `POST .../closeSession` when done.

Send one write at a time to a workbook and wait for it to succeed before the next. On `429` or `503`, wait for `Retry-After` and retry. Never write an unbounded range such as `A:B`, and read or write large ranges in blocks of a few thousand cells.

Download the workbook instead (next section) when the edit rewrites most of it or thousands of scattered cells, or when you need to analyse it across many sheets. There, one download is cheaper than hundreds of throttled calls. Upload it back to the same item afterwards.

## Excel, downloaded

- With `openpyxl.load_workbook(path)`, cell values, styles, merges, formulas, data validation and conditional formatting survive a save. Images, charts, shapes and pivot tables do not.
- For a workbook that has any of those, edit the sheet XML with lxml inside a copy of the zip, and rewrite only the changed parts.
- Excel doesn't recalculate on save, and no spreadsheet engine is installed. Write formulas, not computed values, and set `wb.calculation.fullCalcOnLoad = True` so Excel recalculates when the file is opened.
- `load_workbook(path, data_only=True)` reads cached values. Use it only for reading, never for a workbook you will save.

## Word

Graph has no API for editing a Word document's content in place. Download the file, edit it, and upload it back to the same item, so its link, sharing and version history stay. Check the item's `eTag` just before uploading: if it changed since your download, someone else edited the file, so start again from their version.

- `docx.Document(path)` keeps the XML it doesn't model, so comments, replies, tracked changes and styles survive a load and save.
- Edit text by changing `run.text`. Never assign `paragraph.text`, because it deletes every run, including comment anchors and tracked-change runs.
- Comments: `doc.comments` lists them (author, text). `doc.add_comment(runs, text=..., author=..., initials=...)` adds one.
- Tracked changes have no python-docx API. Find them with lxml on `paragraph._p`: `w:ins` holds inserted runs and `w:del` holds deleted ones, with `w:delText` in place of `w:t`. Treat accepted text as everything outside `w:del`.
- To insert a paragraph after another, deep-copy its `_p` element, then edit the copy's runs. The copy keeps its style and numbering.

## Libraries

Use `python-docx`, `openpyxl` and `lxml` for downloaded files; never write your own OOXML parser or zip-patching library. The Major orchestrator has them installed. Elsewhere, if `python3 -c 'import docx, openpyxl, lxml'` fails, run `pip install python-docx openpyxl lxml`.

## Verify

- In place: read the changed ranges back and check every value and formula you wrote.
- Downloaded: reopen the saved file with the same library and diff its text dump against the original's before you upload. Every change should appear in the diff, and nothing else should.
