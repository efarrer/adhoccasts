# BUGS.md — adhoccasts

Active bugs discovered during codebase audit (2026-12-05).

## Active Bugs

| Bug ID | Severity | Status | Component | Title |
|---|---|---|---|---|
| BUG-001 | High | OPEN | `handler/rss.go:66,75-78,137-140` | Nested <guid> XML element emitted for every RSS episode |
| BUG-002 | Medium | OPEN | `handler/rss.go:180-201; filesystem/filesystem.go:80-89` | Missing .xml directories and static .xml files return HTTP 500 instead of 404/file server fallback |
| BUG-003 | Medium | OPEN | `handler/rss.go:164-185` | Rsser.Wrap strips parent path segments with path.Base and serves rootDir at /.xml |
| BUG-004 | Medium | OPEN | `handler/rss.go:65,69-73,144-154` | Empty <enclosure> element still serialized for .feed items |
| BUG-005 | Low | OPEN | `handler/rss.go:19-21,112` | Channel lastBuildDate uses non-RFC822 date format |

## Details

### BUG-001: Nested <guid> XML element emitted for every RSS episode
- **Component:** `handler/rss.go:66,75-78,137-140`
- **Severity:** High
- **Status:** OPEN
- **Description:** Item.Guid has struct tag `xml:"guid"` and Guid.Value also has struct tag `xml:"guid"` instead of `xml:",chardata"`. When encoding/xml serializes an Item in Rsser.Wrap, it emits a nested `<guid isPermaLink="true"><guid>...</guid></guid>` instead of `<guid isPermaLink="true">...</guid>`. TestRsser_HandlesFunkyNames only compares Go structs and never exercises XML serialization, so this went undetected.
- **Impact:** Every generated RSS feed item has malformed nested `<guid>` XML, causing podcast clients and RSS parsers to read an empty `<guid>` element text or fail episode identification/deduplication.
- **Suggested Fix:** Change `Guid.Value`'s tag in `handler/rss.go:77` from `` `xml:"guid"` `` to `` `xml:",chardata"` ``, and add an XML marshaling test in `handler/rss_test.go`.

### BUG-002: Missing .xml directories and static .xml files return HTTP 500 instead of 404/file server fallback
- **Component:** `handler/rss.go:180-201; filesystem/filesystem.go:80-89`
- **Severity:** Medium
- **Status:** OPEN
- **Description:** Rsser.Wrap calls `rsser.fs.IsDirectory(fullDir)` and treats any non-nil error as an HTTP 500 (`httpError(w, http.StatusInternalServerError, "Invalid podcast", err)`). Because `filesystem.IsDirectory` wraps `os.Stat`, any nonexistent directory returns `false, *fs.PathError` wrapping `os.ErrNotExist`. As a result, `handler.ServeHTTP(w, r)` at line 201 is never reached for nonexistent `.xml` URLs or real static `.xml` files whose stem is not an existing directory.
- **Impact:** Requests for missing `.xml` URLs (e.g., `/missing.xml`) or static `.xml` files fail with HTTP 500 Internal Server Error instead of returning 404 Not Found or serving the static file.
- **Suggested Fix:** In `handler/rss.go:181`, check `errors.Is(err, fs.ErrNotExist)` (or `os.IsNotExist(err)`) and fall through to `handler.ServeHTTP(w, r)` instead of returning 500.

### BUG-003: Rsser.Wrap strips parent path segments with path.Base and serves rootDir at /.xml
- **Component:** `handler/rss.go:164-185`
- **Severity:** Medium
- **Status:** OPEN
- **Description:** Rsser.Wrap extracts `basePath := path.Base(r.URL.Path)`, discarding all parent directory segments in the URL path. Consequently, nested requests like `/subdir/show.xml` look up `<rootDir>/show` instead of treating it as a nested path (hijacking static `.xml` files in subdirectories if a top-level podcast folder has the same name). In addition, `/.xml` produces `basePath == ".xml"` and `dirPath == ""`, resolving `fullDir` to `rsser.rootDir` and bypassing the `if basePath == "/"` guard.
- **Impact:** Nested `.xml` file requests can be hijacked by top-level directory names, and `/.xml` exposes an unintended RSS feed of `rootDir` itself.
- **Suggested Fix:** Parse `r.URL.Path` directly without `path.Base` (only matching top-level `/<name>.xml` with a non-empty `<name>` and no extra path segments), or resolve the full relative path under `rsser.rootDir` safely.

### BUG-004: Empty <enclosure> element still serialized for .feed items
- **Component:** `handler/rss.go:65,69-73,144-154`
- **Severity:** Medium
- **Status:** OPEN
- **Description:** For `.feed` files, `Rsser.Render` clears the enclosure via `item.Enclosure = Enclosure{}` (`// No enclosure for pure feeds`). However, `Item.Enclosure` is a non-pointer `Enclosure` struct without `omitempty`, and its fields (`Url`, `Length`, `Type`) also lack `omitempty`, so `encoding/xml` still serializes `<enclosure url="" length="0" type=""></enclosure>`.
- **Impact:** Pure `.feed` RSS items emit invalid empty `<enclosure url="" length="0" type="">` elements in the XML output.
- **Suggested Fix:** Make `Item.Enclosure` a pointer `*Enclosure` with `xml:"enclosure,omitempty"` and set `item.Enclosure = nil` for `.feed` items.

### BUG-005: Channel lastBuildDate uses non-RFC822 date format
- **Component:** `handler/rss.go:19-21,112`
- **Severity:** Low
- **Status:** OPEN
- **Description:** `Channel.LastBuildDate` formats `time.Now()` with `timeFormat = "Mon Jan 2 15:04:05 -0700 MST 2006"` instead of `time.RFC1123Z` (`"Mon, 02 Jan 2006 15:04:05 -0700"`), which `Item.PubDate` uses on line 131. That custom layout omits the comma after the weekday, puts month before day and year at the end, and includes both numeric offset and zone abbreviation.
- **Impact:** `<lastBuildDate>` in generated RSS 2.0 feeds is not valid RFC 822 / RFC 1123Z, causing strict RSS validators and feed parsers to reject or fail to parse the channel build date.
- **Suggested Fix:** Use `time.RFC1123Z` for `Channel.LastBuildDate` in `handler/rss.go:112` (matching `Item.PubDate`) and remove the unused `timeFormat` constant.
