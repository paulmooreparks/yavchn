# Domain migration

The production site is https://yavchn.com, with https://www.yavchn.com also available. The legacy https://yavchn.parkscomputing.com origin remains accessible so visitors can retrieve their browser data. Beta development uses a separate branch and deployment.

Visitors on the legacy hostname receive a dismissible sticky toast offering Start migration. It links to Settings, where visitors can download a versioned JSON snapshot of all localStorage entries before continuing to the import section on yavchn.com. Saving a backup is offered only on the legacy hostname, and every other hostname offers only the import, since a backup is useful only for leaving the old domain (Paul, 2026-10-04). The import processes the file locally, validates its format and string values, and reports how many existing entries it will replace before the visitor chooses Import browser data. Matching keys are replaced as whole values; other keys remain. Failed writes restore the previous values where browser storage permits, and the interface reports any restoration failure. A successful import navigates immediately to the feed so mounted applets cannot overwrite restored state from memory.

A backup always restores this browser's anonymous storage, even when the visitor is signed in. Account data changes only through the Account applet's explicit import, as `docs/USER-ACCOUNTS.md` requires. When a signed-in visitor completes a file import, the confirmation says the account does not include the data yet and links to the Account applet, where the visitor can add it.

The original browser storage is preserved. Backups include their origin and export time, contain no cookies, and never leave the visitor's device through this flow. The two HttpOnly preferences for browsing view and reader placement must be set again. Each hostname has separate browser storage, so the migration links consistently use yavchn.com. This feature follows the cross-project principles in `C:\Users\paul\OneDrive\Documents\Architectural Principles.md`.

# Reader windows

Reader windows have stable instance keys such as `reader-1`. The `r.<window-key>` query parameter names the article displayed in that instance. PUDL continues to own placement, minimization and stacking. Reload and browser history restore both the arrangement and each instance's article. Existing article-key URLs remain supported.

The Window menu starts with New reader window, which opens an empty floating reader. Applets follows Go and precedes Feed. The active reader's Story menu offers Open in new reader window, which creates a separate reader containing that article.

Sidebar navigation uses the most recently active undocked reader for the article's source, preferring a visible reader and otherwise restoring a minimized reader. An empty reader can take any source and acquires that source when an article is selected. Navigation creates a reader when none qualifies. Switching between HN and Lobsters therefore preserves a reader for each site by default. Docking protects an article from sidebar navigation. Minimizing a reader does not prevent reuse; the mobile Stories action minimizes readers to reveal the feed. Next story remains an explicit action on its own reader, including docked readers; it can change the reader's source when navigating a mixed list.

Each instance remembers its position within each article independently. Reader assignments are carried across list changes. Closing a reader removes its assignment from the current URL. The server renders empty readers and article assignments without JavaScript; links to create readers preserve the current list and windows.

The bundled PUDL regions script recognizes YAVCHN's `r.` parameters as persistent desktop state. Collapsed segment-menu links within regions use the same navigation as their desktop counterparts, preserving open readers when the source changes on mobile. The bundled windows script drops assignments for closed windows when writing its URL. These host integration changes must be retained when updating PUDL.

The cross-project principles remain defined in `C:\Users\paul\OneDrive\Documents\Architectural Principles.md`.

Reader title bars show the source favicon before the article title. The source name is available to screen readers without visible site text. Task-bar entries repeat the icon and label, including minimized readers. The source selector immediately to the right of the menus shows each site's favicon beside its name, a pin glyph beside Pinned, and a search glyph beside Find. The narrow-screen selector keeps these icons. These are local copies of the icons declared by the sites: HN's `https://news.ycombinator.com/y18.svg` and Lobsters' `https://lobste.rs/touch-icon-144.png`. Empty readers have no source marker. The marker follows the displayed article across navigation and browser history.

## Feed refresh

The Feed menu sits between Applets and View. Its Refresh the feed command uses the same action as the looped-arrow toolbar button and is disabled when no feed is available or a refresh is running. The looped-arrow button at the start of the feed toolbar refreshes the current HN or Lobsters list, including the current list tab, page, or HN search. PUDL's host extension `pudlRegions.reload()` revalidates and replaces the current regions without replacing reader windows or adding history. Navigation cancels an outstanding refresh. Failure leaves the previous feed in place and exposes a retry message. The request uses `Cache-Control: no-cache`; source feeds refetch their IDs and refresh or invalidate their item summaries. A refresh replaces any pages appended by infinite scrolling with the page named in the URL.

## Archive lookup after reader failures

The reader preserves upstream HTTP status codes and displays them when extraction fails. Responses 401, 403, 404, 410 and 451 offer a secondary "Look for an archived copy" link alongside "Open the article". The link opens the Internet Archive Wayback calendar for the original article URL. It does not assert that a capture exists or submit the page for archiving. Other failures retain the original-page action alone. Archive URLs preserve the article query but omit credentials and fragments.

The calendar URL format is documented in the [Internet Archive Wayback CDX documentation](https://github.com/internetarchive/wayback/blob/master/wayback-cdx-server/README.md#filtering).

The article toolbar places Open original before Refresh, with Next story at the far right. Next story retains its position when a story has no external article.

## Window and Classic views

Window and Classic are explicit browsing views, independent of viewport width. Feed URLs accept `view=window` or `view=classic`. An explicit view takes priority over the browser preference. An address that names open windows implies Window when no view is specified. Other feed addresses use the saved preference, defaulting to Window. Standalone story and applet routes always render Classic pages, including shared links opened by someone whose preference is Window.

View menu choices submit to `POST /settings/view`, save the preference in the browser's `yavchn-view` cookie, and navigate to the selected view. Switching from a window to Classic keeps the active article or applet as a page. Switching a standalone page to Window opens that content in the desktop. One-off Open as a page and Open in a window links do not modify the preference. Classic feeds use the full content width, navigate to story pages, and provide a return link from each story to its source feed.

Menu visibility uses a server-rendered page context, borrowing Parks Computing's server-side `when` filtering approach without introducing its configuration format. Standalone pages omit Feed, Window, and the story-list visibility command. Classic feeds retain Feed controls. Theme and Domain filters apply across views; Applets links open standalone pages outside the desktop. Story pages omit Next story and Close. Discussion commands are disabled without comments, and article refresh is disabled while fetching. Keyboard shortcuts use the same contextual restrictions as menu commands. No window or classic mode is inferred from screen width.

The feed selector and its matching Feed menu entries appear only on stories views, including Classic feeds, Pinned, and Find. Standalone Classic article and applet pages omit both the selector and its divider. Articles retain their Back to stories link.

The top bar exposes a Windowed / Classic segmented selector immediately before the feed selector. It remains available on standalone pages and submits the same preference forms as the View menu. At narrow widths it uses the existing segmented-control dropdown. The visible mode name is Windowed; URL and cookie values remain `window`.

The view selector pairs Windowed with overlapping window outlines and Classic with a single window outline. The glyphs follow the text color and appear in both the full selector and its mobile dropdown, which retains a separate selection tick.

## Settings

YAVCHN > Settings opens the `settings` window on the desktop and navigates to `/settings` in Classic view. The same template provides default browsing view, theme, default comment order, and blocked domains. Preferences are scoped to the current browser. Settings reuses the existing theme and sort APIs, view cookie, and domain-filter storage; it does not keep a second set of preferences. The domain editor is shared with View > Domain filters, and both editors refresh together.

Default browsing view, comment order, and theme use PUDL segmented buttons with `aria-pressed` selection state. All choices remain visible at narrow widths. Changes apply immediately. Updating the default browsing view saves the cookie through the existing POST endpoint without navigating away or changing the current workspace. The view selector and View menu continue to switch the current view and save the default together. A failed default-view save restores the prior selection and displays a retry message. Without JavaScript, the default-view form still submits normally; controls requiring browser storage are disabled with an explanation. Settings does not expose automatically saved window placement or reading progress as preferences.

The Settings window is an ordinary PUDL window that opens floating at the same default size as the Account window, and the reader can resize, maximize, snap and dock it. It was sized to its content until 2026-10-22, when Paul asked for it to be resizable; its content scrolls inside the window when the window is smaller than the content.

## Menu adoption in PUDL 0.40.0

The site menu order is YAVCHN, Go, Applets, Feed, View, Window, Help. Each menu declares a stable PUDL ID. Feed remains a separate site menu by user decision, overriding the adoption guide's suggestion to move its destinations into Go. It holds Hacker News and Lobsters; Pinned stories, Collections, and Notes; Find the discussions of a link; and Refresh the feed, each group set off by a separator, with the existing stories-view visibility rules. Go contains clearly labeled external source-site links and the active reader's navigation contribution.

The identity menu provides Home and About YAVCHN, then Settings, then Account, each group set off by a separator so account commands stay apart, as PUDL asks. About stays in the identity menu, as on a Mac, where the menu bar's pattern comes from (Paul, 2026-10-04). About contains the repository link. New reader window starts the Window menu, ahead of PUDL's generated window commands. The Window menu uses PUDL's generated active-window controls, bulk actions, and open-window list; the handwritten management entries are removed. Help contains site and keyboard help; external navigation moves to Go. Help ends with the Privacy policy and the Terms of use, after a separator, and the About box links to both. They stay out of the identity menu, which PUDL keeps for the site's own commands, and Help is where a reader looks for information about the site (2026-10-05). Each opens as a window with only the identity menu, like Settings, and a link to one from a dialog closes the dialog so the window is in view.

Reader provides Open as a page, Copy story link, and Close window where supported. The reader's toolbar also has a pin toggle after Add note (Paul, 2026-10-11), a square button with the row's pin glyph that latches in while the story it shows is pinned, kept in step with the story's row. Open original and the article's refresh stand in the toolbar too, left of Next story (Paul, 2026-10-14), and the three wrap together as one group on a narrow reader; the article's bar keeps the site's name and, without script, Open original. Story keeps pinning, original/source links, Refresh the article, hiding, and blocking a domain across all feeds. Discussion keeps sorting and thread expansion. Next story and comment navigation move into Go under Reader. Sharing and closing are removed from Story. Replies separates identity commands from Watch operations. Hiring separates identity commands from its Search operations. The server-rendered profile and lookup views, Settings, and the legal pages have no working commands, so they are not applets, and PUDL gives each window the identity menu every window has. Account's working menu is Sign in when signed out, with each way in the panel offers, and Manage when signed in.

Since PUDL 0.68 the story applet declares its commands once, in a PUDL command table (`commandTable()` in `static/story.js`, 2026-10-20): the three panes as a choice, the pin, refresh, opening the original, the source site or a new reader, hiding and blocking, the comment sorts as a choice, collapsing and expanding, and the story and comment navigation. The Story and Discussion menus and the Go and View contributions list those commands by id, so a command's words, state, glyph and reason for being disabled are the same in every place, and `pudlCommands.list()` gives an agent all of them as data. The reader's toolbar is a PUDL toolbar of three groups, Panes, Story and Article, and one Tab stop along which the arrow keys move; its pane selector, pin and refresh are drawn from the commands. The note stays library.js's disclosure button, and Open original, Previous and Next stay links, since they go somewhere. Previous and Next (Paul, 2026-10-20) step to the row above or below in the list, as [ and ] do, and draw PUDL's back chevron and its mirror, so they read apart from the comments' up and down arrows; a narrow reader shows their glyphs alone, with the story in the tooltip. The toolbar does not fold: on a phone, PUDL's folding would put the pane choice or the story steps behind a menu, so a narrow reader wraps its groups instead, with the article's group at the right. Applet actions are not used yet.

Explicit applet identity menus use the documented window command API for supported page, sharing, and close operations. Standalone pages offer sharing without window-close commands. PUDL owns contribution routing and target lifetime. A reader calls the documented menu refresh API after replacing its article because its menu inventory changes within the same applet instance. YAVCHN patches no PUDL script. An applet window's taskbar glyph is PUDL's, from `data-win-glyph` on the window, and a reader's tab adds its site badge beside the parts of the tab PUDL draws without replacing them; since 0.69.3 PUDL keeps a tab's parts and updates them in place, so a host that replaced them lost its icon at the next update (2026-10-21).

Script and stylesheet URLs carry a hash of the embedded static asset set. Lazy applet scripts use the same version, so a deployment cannot combine cached scripts from the previous release with the new shell. The version is computed when templates are parsed and changes automatically with asset contents.

## Mobile review and PUDL handoff

The consolidated [PUDL proposal](PUDL-PROPOSAL.md) is ready for handoff. The original reports below explain the review; the accepted implementation and handoff distinguish completed site changes from pending shared-runtime work.

1. The mobile Window menu cuts off its open-window entries beneath the Open windows heading. Auto-hiding scrollbars leave no persistent indication of overflow. PUDL currently caps menu panels at 32rem. The proposed shared fix is to use the available viewport height on phones and provide persistent directional cues whenever more menu content exists above or below.
2. The article/discussion splitter is difficult to drag with a finger, and keeping both panes visible wastes scarce reading space on phones. The proposed YAVCHN control is an Article / Discussion / Split selector, with matching mutually exclusive commands in View under Reader. Single-pane modes use the reader's full content height and keep the selector accessible. Switching preserves both scroll positions, the loaded content, and the previous split ratio. The choice belongs to each reader instance and should be addressable in its URL state. The initial mobile mode remains undecided. PUDL should provide a larger touch target for splitters and, if its current public API cannot support this cleanly, a documented way to show either pane or both while retaining the split ratio. Those generic capabilities belong in the later PUDL proposal; the article/discussion labels and menu contributions belong in YAVCHN.
3. The taskbar is inside the detail area, so returning to the story list on a phone hides access to open windows. The recommendation is a full-width taskbar at the bottom of the Windowed workspace on both desktop and mobile, outside the sidebar/detail visibility switch. Both panes reserve space above it rather than letting it cover content. It remains available while browsing stories, including when readers are minimized; selecting a window restores it and switches to the detail view on phones. Classic pages do not acquire a taskbar because they have no window workspace. YAVCHN owns the layout change; the PUDL proposal should identify any missing documented support for a workspace-level taskbar independent of the detail pane.

### Proposed responsive reader layout

This layout was implemented and refined during local review. PUDL's raised buttons, recessed segmented selectors, flat informational text, and scoped menus remain the control grammar. Responsive layout changes presentation without switching the user's Windowed or Classic preference.

The reader has one identity row and one primary toolbar. On a narrow screen, the identity row combines the source favicon, the truncated story title, and access to window actions. The separate Stories strip disappears. Desktop readers retain their normal draggable title bar and window buttons; compact readers move secondary window actions into the existing window menu through supported PUDL capabilities. The full title remains available in the content and accessible name.

The primary toolbar contains an Article / Discussion / Split segmented selector and Next story at a stable right-hand position. The selector remains visible in every pane mode and never collapses into a dropdown. Next story is disabled at the end of a list and absent on standalone pages without list navigation. In single-pane mode the divider and the other pane's header disappear. Changing panes preserves loaded content, scroll positions, and split proportions. The proposed initial choice for a newly opened reader is Article on narrow screens and Split where both panes have useful room. Text-only submissions retain their post text in Article; a submission without an article or post body initially shows Discussion. An explicit or restored choice takes precedence, and resizing an existing reader does not silently change its mode. This default was accepted during review.

Open original becomes a link near the article title in the scrolling content rather than a permanent toolbar row. Article refresh remains in Story, with a direct retry action on load failure. Discussion metadata, its source-site link, and comment ordering occupy a compact header inside the discussion's scroll area. Comment ordering also remains in Discussion. Split mode uses the same content headers without repeating a separate ARTICLE or DISCUSSION command bar. The pane selector supplies those labels. No separate hide-discussion toggle is added because Article already expresses that state.

The shell keeps the menu and feed selector visible on phones. If horizontal space is insufficient, the secondary Windowed/Classic toolbar selector yields to its existing View menu commands before primary reading controls are compressed. Wider layouts retain it. The feed toolbar places refresh beside search and keeps list-category selection on a second row only when needed. The full-width taskbar remains outside both scrollable panes in Windowed mode, with a compact visible window count or overflow control when all window entries cannot fit. Safe-area insets and the on-screen keyboard must not conceal window navigation or the focused input.

Layout decisions should use the reader's available width, including narrow desktop windows, rather than device detection. Touch targets should aim for at least 44 CSS pixels without making all visual glyphs that large. A thicker visible splitter and a larger hit area must not overlap adjacent links or steal ordinary content scrolling. The intermediate layout retains optional controls only where they fit; it does not wrap window chrome into extra rows. Validation should cover 320, 390, and 768 CSS-pixel widths, narrow floating windows on a wide desktop, landscape phones, enlarged text, and keyboard-only operation.

YAVCHN owns the action priorities, reader toolbar, metadata placement, URL state, and feed/taskbar layout. The eventual PUDL proposal should cover menu overflow affordances, touch splitter geometry, supported single-pane presentation, and any missing public hooks for compact window chrome or taskbar placement. Shared runtime changes must be delivered by PUDL rather than copied into the site's vendor files.


### Control audit and accepted implementation

The responsive layout was accepted after local review on port 8080. No control in the supplied desktop screenshot is discarded. The mockup's simplified feed and window menus are not carried into the application. Every existing control kept a place in the responsive layout, as Table 1 shows.

**Table 1** *Responsive Treatment of Existing Controls*

| Existing control or information | Responsive treatment |
| --- | --- |
| Site menu glyph, YAVCHN, Go, Applets, Feed, View, Window, Help | Retained with PUDL's existing collapsed menu behavior. |
| Reader, Story, Discussion menus | Retained; View also receives the active reader's three pane choices. |
| Windowed / Classic selector | Retained above 420px; both choices remain in View at narrower widths. |
| Hacker News, Lobsters, Pinned count, Find | Retained in the real feed selector and Feed menu. |
| Feed refresh, Hottest / Active / Newest and source-specific categories | Retained. Search and its submit button remain available on feeds that support search. |
| Story-row pin, read marker, title, rank, host, points, author, age, comment count | Retained. Text continues to wrap rather than hiding story titles. |
| Story-row hide and opening another reader | Hide sits below pin on the right. Opening another reader for the active article moves to the Story menu. Hidden-story recovery remains below the list. |
| Sidebar divider | Retained at wide widths; mobile still uses the full-width story list. |
| Window source favicon, title, active-window indication | Retained; narrow titles truncate visually while retaining their accessible names. |
| Window menu, open as page, minimize, maximize/restore, close | All remain in the window menu. Wide readers retain the title-bar buttons; compact readers show the menu button. |
| Stories navigation | Available from the sidebar toggle at the left end of the taskbar. |
| Article label and source domain | The pane selector replaces the repeated label. The domain remains in the article's scrolling metadata row. |
| Open original and article refresh | Retained beside the domain inside the article scroll area, and in Story. Reader failure and archive lookup actions remain in the article content. |
| Next story | Kept at the fixed right edge of the new reading toolbar. It remains visible but disabled when no next story exists; standalone pages omit it. Go retains its navigation command. |
| Article/discussion splitter | Available in Split mode, with an 18px non-overlapping target at every viewport size and for every pointer type. Keyboard resizing remains supported. |
| Discussion count, points, author/profile link, age | Retained inside the discussion's scrolling header, wrapping on narrow readers. |
| Best / Newest / Oldest and source discussion link | Retained inside that header and in the existing menus. |
| Comment collapse controls, author links, ages, permalinks and nested replies | Retained. Comment navigation reveals Discussion if Article alone was visible. |
| Taskbar window buttons, source icons and titles | Retained in a full-width workspace row, visible from the mobile story list. Overflow arrows provide access without relying on transient scrollbars. |
| Taskbar minimize all / restore all and close all | Retained, including the existing state-dependent minimize/restore choice. Window also retains these commands. |

Each reader preserves its pane selection and split ratio through article changes. Browser-local continuity stores those values alongside independent article and discussion scroll positions. Open as a page and Copy story link include the chosen pane and ratio in the story URL; standalone pages read those parameters. Workspace window layout and article assignments continue to use their existing URL representation. Resizing does not change an explicit pane choice. Without JavaScript, both panes and their original/source links remain available.

This implementation uses public PUDL markup, window commands, split properties and events. No vendor files are changed. The outstanding upstream proposal still includes menu height and overflow cues, and should evaluate standard compact chrome and touch-target conventions using this local implementation as evidence.

The accepted layout retains its current control styling. Sidebar controls remain at normal contrast on idle rows. Pin sits above hide in a right-side column with equal 28px buttons and an 8px gap on mobile and desktop. Per-row open-in-window buttons are removed. Story > Open in new reader window duplicates the active article into a separate reader; Window > New reader window still creates an empty reader. Pinned stories retain their orange pressed state, and each action has an accessible label and tooltip. All segmented selectors and their compact menu buttons use PUDL's standard component styling, including feed filters, reader panes, comment ordering, and Settings. Each selector retains its existing dimensions.

Menu bars and selector tracks follow the active theme. Light mode uses a light gray background with dark text; dark mode uses a slightly darker graphite background. The palettes are not exchanged between modes. Raised selected states and control dimensions remain unchanged.

The editable base palettes are exported in `src/static/yavchn-theme.css` for PUDL Theme Studio. Studio edits those palette tokens. PUDL derives menu and selector styling from them, matching the Studio previews; the site supplies layout and sizing.

The Theme Studio comparison supersedes the custom selector tracks and derived top-bar overrides. Those overrides have been removed so the exported palette produces the same standard PUDL control appearance in YAVCHN.

In light mode, the top bar uses the Settings surface color behind its selectors so their recessed tracks remain distinct. This background adjustment does not change selector colors or the dark-mode top bar.

Menu-bar groups use the selector track background (`--recess-bg`) with PUDL raised borders and shadows in both themes. The border replaces one pixel of padding to preserve their size. Menu items, open-menu states, and dropdown panels keep their existing styling.

The taskbar begins with a sidebar glyph button. On wide layouts it shares the View menu and F-key sidebar visibility setting. At widths of 640px or less it switches between the list and reader workspace using PUDL window minimization and restoration, preserving mounted readers and restoring the previously visible windows with the active one last. Previously minimized windows stay minimized. The glyph shows a filled sidebar when visible and an outline when hidden; its tooltip and accessible state describe the current action. The mobile title-bar back link is removed. With no open windows on mobile, the toggle remains disabled until a reader is opened.

Narrow readers must expose only maximized and minimized placement states, with Restore to floating disabled. PUDL 0.40.0 has no documented host capability restriction covering its menus, gestures, and script actions. That runtime support remains pending; the larger 20px window-menu chevron is implemented locally.

The site menu, feed toolbar, and story text share a left inset of 12px on wide layouts and 8px at phone widths. The shared inset replaces the larger toolbar margins and aligns story entries with the controls above them.

The sidebar divider is 18px wide. Collapsing the sidebar retains a gripped edge rail; dragging outward reopens it, and Enter, Space, or the outward arrow key also opens it. Wide layouts resize through the drag and remember the resulting width. Narrow layouts switch back to the full-width list. The taskbar toggle remains available.

## PUDL 0.41.0 adoption

The vendored distribution is updated from tag v0.41.0, retaining existing host patches for region refresh, reader assignments, and mobile feed navigation. Reader windows opt into its maximized-only narrow policy, which preserves requested placement in the URL and restores it when the workspace widens. Applet windows opt in too (Paul, 2026-12-07), since one opened from an address at phone width otherwise kept its 360px minimum, ran past the screen's right edge, and wrote a wider placement into the address; Account is left out, because it sizes itself to its content and PUDL does not maximize such a window. PUDL now controls placement restrictions and menu overflow cues. Reader pane selection uses the mounted single-pane contract, and the 18px article divider and raised menu groups use component tokens. The existing sidebar-collapse work is unchanged.

## PUDL 0.42.0 menu styling

PUDL supplies the raised menu groups and light-theme topbar surface. YAVCHN no longer overrides those styles. The responsive workspace adoption and existing host patches remain in place.

New article windows default to floating. Settings offers Floating and Maximized as a browser preference stored in a cookie so server-rendered readers and JavaScript-created readers agree. Explicit URL placement takes precedence, existing readers retain their placement, and narrow-screen maximization remains a presentation policy.

## PUDL 0.43.0 persistent sidebar

Windowed layouts use PUDL's persistent master-detail handle, including its default target (12px for a fine pointer and 20px for a finger since PUDL 0.54.0), keyboard controls, focus transfer, and canceled-drag rollback. The former separate reopen rail and host drag handlers are removed. Requested width and desktop collapse retain their existing browser preferences. Narrow pane requests go through the existing window-manager policy and URL state; PUDL's sidebar does not independently change the pane. Classic view keeps its full-width list.

The browsing-view selector remains visible at phone widths. Classic articles place a Stories button with the sidebar glyph in the topbar. The separate article navigation row and Open in a window command are removed; selecting Windowed opens the current article in the window workspace and saves that browsing preference.

## PUDL 0.50.0 and 0.51.0 adoption

PUDL 0.50.0 and 0.51.0 took in everything in `PUDL-PROPOSAL.md`, so YAVCHN copies PUDL's release files unchanged and keeps no patches or copies of its own (2026-10-05). The window layer declares the reader's article parameter with `data-win-params="r"`, and the feed refresh uses `pudlRegions.reload()`. The stored lists' filter menus are PUDL's `data-filter-menu` panels of `.menu-check` rows. Settings and Account are PUDL settings panels of plain cards. The Note button is a `.btn.disclosure`. A passing confirmation from the Account window is a hidden `.toast` in its content, which PUDL moves into the toast region, while the Classic account page renders it in a toast region. The account's status item shows the reader's picture or PUDL's account glyph, and PUDL draws the status area like the menu bar's groups.

## Story list side and peek

The Windowed story list can stand on either side (Paul, 2026-10-05). View > Story list on the right and the Story list card in Settings choose it, and the choice is a cookie, `yavchn-sidebar-side`, like the browsing view, so the server draws `data-md-side="end"` before the first paint. Script moves the list at once and saves the choice; without script each control is a form that saves and reloads. The Classic list fills the page, so it has no side. While the Windowed list is hidden, PUDL's peek (`data-md-peek`) shows it over the windows from its handle, and it is always on.

## PUDL 0.74.0 audit

On 2026-10-22 every control YAVCHN draws itself was checked against PUDL 0.74.0, and the ones PUDL now covers were replaced. The story rows' pin and hide, the feed refresh, the Saved and Find source marks, the reader's pin and refresh, Previous and Next, and the taskbar's scroll keys hold PUDL's glyphs as `.glyph` children, so they keep their colour in high-contrast mode; YAVCHN's own pin, pinned and refresh glyphs are gone, and a pinned story's pin is PUDL's latched icon button in the accent colour. Next takes PUDL's forward glyph rather than a mirrored back. The "new" marks on comments and replies are PUDL accent badges. A comment's collapse control is PUDL's raised card toggle, a button whose `aria-expanded` follows the comment. The account page's picture is PUDL's largest avatar, 64px, showing the account's initial when there is no picture or it fails. A discussion with no comments shows PUDL's empty state, the welcome cards use PUDL's card title and description, and Delete this collection is a danger row. A reader window carries PUDL's running mark in the taskbar while its article and discussion load. YAVCHN's remaining mask glyphs, the read tick, the note mark and the source switch's marks, are painted in the system's colours in high-contrast mode, as PUDL paints its own.

The lookup bar keeps its own row, since its fields stretch to one height, which PUDL's row does not do.

## PUDL 0.79.0 adoption

This was planned on 2026-10-23 from PUDL's upgrade brief and carried out the same day, once 0.79.0 was tagged, and checked on beta from 1500px down to 390px wide in both themes.

The window bar is PUDL's taskbar. YAVCHN's `div.win-bar` already had the shape PUDL expects, so the markup stayed and the code behind it went. Close all is `data-win-close-all`, and YAVCHN's close-all handler and its `aria-disabled` upkeep in `desktop.js` are gone. PUDL's Close all skips child windows, as YAVCHN's did. The bar's layout, the dock's scrolling, the minimize-all and restore-all swap and the bar's narrow sizes were deleted from `style.css`; the `.reader-site` badge rules stay. The three links lost their inline SVGs, so PUDL draws its `minimize-all`, `restore-all` and `close-all` glyphs. Since PUDL 0.81.2 a taskbar short of room no longer scrolls: its window buttons shrink, then the ones that still do not fit go into PUDL's "N more" menu, the front window's button staying. YAVCHN's scroll keys either side of the dock and its narrowest tab width were deleted then (2026-10-23).

The taskbar's right-click menu is on, since a window's menu on its tab is what a reader expects from a taskbar, and the reader badge sits well with PUDL's accent ring in both themes. YAVCHN's own context menus are not affected, because the story-row and comment handlers only answer for their own elements.

At 640px and below the window menu button is PUDL's, a window glyph and a caret. YAVCHN's chevron replacement for story windows is gone, and the button keeps a 40px touch target through `min-width` so the caret is not clipped. The rule that moves the button to the end of the title bar stays.

Delete my account and Block a site across all feeds are marked `danger: true`, in the Account applet, the Story menu and the row menu. Delete my account cannot be undone. Blocking a site changes every feed at once, and it can only be undone from Settings, so it gets the warning too. Hide this story is not marked: it is the everyday dismissal on every row, Show the hidden stories brings it back, and a red row for it would dull the warning on the two commands that need one.

The menu titles get glyphs: Go `home`, Applets `app`, Feed `list`, View `eye`, Window `window` and Help `info`, through `data-menu-glyph` on each title's `<li>`. Title glyphs are a preview, but they are a few attributes in one template and nothing outside YAVCHN depends on them, so a later change to the markup costs one edit. They let the menu bar fold to glyphs before it collapses into one menu. Classic at 390px now shows every title as its glyph, and the bar collapses only below that; at 640px in the Windowed view the titles are glyphs on the topbar's first row and the source switch takes the second, where 0.78 had collapsed the bar to fit everything on one row. The topbar already took two rows at 900px, so I kept this.

Three of the brief's suggestions are left out of this upgrade. The ribbon is a preview that adds a row of tools under the topbar, and in a reader that row is taken from the article, so I would only try it if a reader asks for it. No applet needs to be resident, because the story applet's menus belong to the reader in front. The folding reader toolbar is a separate decision from the upgrade. Folding was ruled out because it hid the pane choice and Previous and Next on a phone; with 0.79's priorities those could stay out while Add note, Pin, Open original and Refresh fold into More, which might beat today's wrapping at 390px. I will try that on beta after the upgrade ships and bring screenshots before changing anything.

## PUDL 0.80.0 and 0.81.0 adoption

The blocked-domains list in the Domain filters dialog and in Settings is a PUDL token field (2026-10-23). Until 0.80.0 PUDL had no documented way for a script to change a token field's values, which the list needs when the Story menu blocks a site or another tab changes it, and none to refuse a value that is not a domain; PUDL added both, shaped to this list. Storage is the list. Each field shows it through `pudlCombo.tokens(input).set()`, a reader's edit in one field is saved and set into the others, and since a script's `set()` fires no change event the fields never echo each other. `pudl:token-check` cleans every value, typed, pasted or read from storage, down to its domain with the same `normalize()` as before, so a pasted link blocks its site, and refuses anything that is not a domain with PUDL's form error under the field. YAVCHN's own list, its Block and Unblock buttons and their styles are gone.

A long press opens the story-row and comment menus on any touch screen, iOS included, since 0.81.0; lifting the finger does not follow the row's link. Each comment's header ends in PUDL's actions button, after the link to the source, which opens the comment's menu and shows on the header under the pointer or with focus (Paul, 2026-10-23). The menu marks the whole comment, so YAVCHN keeps the button shown and pressed in while the menu is open, as PUDL does for a marked row. The story rows have no actions button, because their pin and hide buttons already fill the column it would stand in.

## PUDL 0.85.0 adoption

YAVCHN vendors PUDL 0.85.0 unchanged (2026-10-25). The upgrade includes the menu lifecycle and narrow taskbar fixes released since 0.81.2. Annotations, shared-dock splits and outline resizing remain disabled; adopting them requires a separate design for YAVCHN's behavior. Existing notes continue using YAVCHN's storage and controls.

## PUDL 0.89.0 adoption

YAVCHN vendors PUDL 0.89.0 unchanged (2026-10-26), replacing the pending 0.85.0 distribution update. Taskbar reordering remains disabled, and YAVCHN does not add title-bar status chips or load the optional native-window adapter. This upgrade preserves the current taskbar order and window controls.

## PUDL 0.97.8 adoption

YAVCHN vendors PUDL 0.97.8 unchanged (2026-11-04) and takes up five of its features, which Paul chose after reading what the releases since 0.89.5 added.

A reader window gives PUDL its site's picture with `data-win-icon`, the HN or Lobsters icon, and PUDL draws it on the window's taskbar button, its dock tab, a stack's rows, the switcher and the Window menu (0.96.3). The badge YAVCHN used to insert into each taskbar button, and the rule hiding PUDL's glyph behind it, are gone; the site's mark in the reader's title bar stays YAVCHN's, since PUDL draws no picture there, and it still gives a screen reader the site before the title. The server writes the picture for the first page, and `readers.js` follows a reader that moves to the other site.

The taskbar stacks a site's readers when it runs short of room (0.95.0). Each reader belongs to the group of its site, `hn` or `lobsters`, labelled Hacker News or Lobsters, and the window layer asks for `data-win-taskbar-stacks="full"`, so the taskbar keeps a button for each window while they fit and stacks every site's readers together only when separate buttons would need the More menu. Applet windows, Settings and Account among them, belong to no group and keep their own buttons. A stack shows PUDL's window glyph, since a group takes a glyph and no picture.

Hiding a story, from its row, its menu or the Story menu, raises a toast with Undo (0.90.0), and so does blocking a site from a menu. A toast with an action stays until it is dismissed, so stories hidden while one shows join it, its words count them, and its Undo brings them all back; a site blocked from a menu has a toast of its own. Show the hidden stories, below the list, and the Blocked domains list in Settings remain the lasting ways back, as PUDL asks. A change made in the Blocked domains field itself raises no toast, since the reader can see it and undo it there.

Settings offers PUDL's styles and its companion colour themes (0.95.0, 0.96.0). Style lists every skin PUDL's catalogue, `pudl-skins.json`, marks admitted, Standard first, so a PUDL release that adds or withdraws one changes the list with no edit to YAVCHN; the server reads the catalogue at startup and refuses to start if an admitted skin's stylesheet is missing. Colours offers Standard, Bevel, Gel and Glaze, and any colours go with any style. Every admitted skin and colour theme is loaded on every page, about 31KB minified in all, because each applies only while the root selects it, so switching needs no request; `pudl-skins.js` runs as a plain script once they have loaded, registers the skins and applies the reader's saved style before the first paint. PUDL keeps the style under `pudl-skin`; YAVCHN keeps the colours under `yavchn-palette`, as PUDL leaves that to the host, and the head script applies them before the first paint. Both stay in the browser, as the light and dark theme does, and are not part of the account. On a phone each choice folds into a pop-up button (`data-seg-menu`). View > Style and View > Colours, after View > Theme, offer the same choices as radio rows, and each follows a change made in the other (Paul, 2026-11-04). The colours' storage and the menu's ticks live in `desktop.js` beside the theme's, and Settings uses them.

Pinned, and a collection shown alone, have a fifth order, Your order, at `?sort=own`, whose Arrange button turns on PUDL's reorderable list (0.97.0); each row gains a grip that is dragged, or moved with the arrow keys, Home and End, and Done or Escape ends it. Each move is saved as PUDL makes it, as an `order` on the story's pin or collected entry, numbered from 1, which the account keeps and checks like the entry's other fields. Stories never arranged come first, newest first, so a story pinned or added since stands at the top. With a filter on, the stories shown move among the places they hold in the whole list, and the others keep theirs. A view of several collections has no single order to keep, and Notes have none, so neither offers it. While stories are arranged, each row's pin and hide buttons are hidden so a press meant for the grip never removes a story.

## PUDL 0.114.2 update

YAVCHN vendors PUDL 0.114.2 unchanged (2026-12-03), copied from the published release after its archive's checksum was verified. This update changes no YAVCHN markup, script or stylesheet, and it takes up none of the features released since 0.97.8. The launcher, the Start menu, pinned taskbar destinations and the settling script arrive in the folder and no page loads them; adopting any of them needs its own design.

Two things change for a reader without any edit here. Style in Settings and View > Style gain Alloy Bold, because PUDL's catalogue now admits it and YAVCHN lists every admitted skin. A narrow taskbar folds the labels of inactive windows down to their glyphs before it moves any window into the More menu (0.105.0), where before every window that did not fit went straight to the menu.

## Contributor content requests

Contributor removal requests use persistent, source-scoped author and item exclusions, loaded before upstream background fetching. The first supported source is Hacker News. Exclusions cover direct readers, discussions, profiles, replies and search; omitted comment parents do not remove other authors' replies. Removed direct resources return 410 and noindex. HN source documents use the source adapter instead of the generic article extractor. Operator commands, restart requirements, restore safeguards and remaining policy decisions are recorded in [Content removal requests](docs/CONTENT-REQUESTS.md).

## Removal register

This design was agreed on 2026-11-25, after production moved to Linode and a removal request needed Paul to paste commands into an SSH session. It replaces the database exclusion tables and the `takedown add` and `remove` commands as the way removals are made.

Every removal YAVCHN keeps is a line in one file, the removal register, in a private repository on Paul's Gitea (git.parkscomputing.com). The register is the only source of truth. Beta and production both read it, so a removal applies everywhere at once, and because it lives outside the database, restoring a backup can never bring removed content back. Git history records when each line was added and by whose approval. Commit messages and the file hold only identifiers, never the requester's name, address or correspondence, which stay in Paul's private records as the removal procedure already requires.

YAVCHN removes content and never edits it (Paul, 2026-11-25). A comment or story holding personal data is removed whole; there is no partial redaction. Five kinds of line cover every request in the removal procedure, from one comment to a whole site (Table 2).

**Table 2** *Kinds of Line in the Removal Register*

| Kind | Value | Removes |
| --- | --- | --- |
| `item` | A source and the item's ID, such as `hn 12345` or `lobsters abc123` | One story or comment, wherever it would appear |
| `author` | A source and an account name | Everything that account wrote, its profile and its replies |
| `article` | An article's address | The reader's copy of one article |
| `host` | A host | The reader's copies of a whole site and its subdomains |
| `cached` | A cache key from the audit command | The one stored article copy behind that key, for an address that should not be copied into a file |

Item and author lines cover Hacker News and Lobsters, so Lobsters gains the gates Hacker News already has: its stories, comments, profiles and search results honour them, and a removed page returns 410 with `noindex` (Paul, 2026-11-25).

YAVCHN fetches the register itself, through Gitea's documented API with a read-only token held in each instance's private environment file, at startup and every five minutes. A new version applies without a restart: YAVCHN swaps in the new set of removals at once, clears its in-memory copies of upstream items, threads and profiles, and deletes the stored article copies a new `article`, `host` or `cached` line covers. The last version applied is kept in the database, so an instance that starts while Gitea is unreachable still honours every removal it knew. A version with any line YAVCHN cannot read is refused whole and logged, and the previous version stays in force, so a typo can never lift a removal. Removing a line restores the content, which is how a requester's change of mind is handled.

Changes come as pull requests. Claude drafts each one, with the lines to add or remove and a commit message that says only what kind of request it answers, and Paul approves it by merging; Claude never merges, though the session's Gitea account could. Once merged, the change reaches both sites within five minutes, after which Claude checks the public pages and drafts the reply. The command line keeps `list`, which prints the register in force, and the audit commands, which only read.

Moving to the register needs a one-off export of the exclusions already in production's database into the first version of the file, before the database tables are retired.

## Forbidden terms

This repository is public and YAVCHN handles removal requests, so three kinds of value must never be committed here: the removal register's identifiers, anything from a requester's correspondence, and the hosting values in the private hosting handoff. `check.ps1` enforces that before every push, and a tracked pre-push hook runs it (Paul, through the Web Team Lead, 2026-11-30). Turn the hook on once in each clone with `git config core.hooksPath hooks`.

The check reads a private list, one Go regular expression per line, from the file the environment variable `YAVCHN_FORBIDDEN_TERMS` gives, which on Paul's workstation is `~/.yavchn/forbidden-terms.txt`. Nobody edits that file. `tools/termlist` rewrites it on every run from the three private sources in Table 3, after fetching the register's repository, and it stops if the fetch fails, because a stale list would pass quietly.

**Table 3** *Sources of the Forbidden-Terms List*

| Source | Where it is kept | What it gives |
| --- | --- | --- |
| Removal register | A local clone of the private register repository, beside this one | Every identifier in every line the register has ever held, on every branch |
| Infrastructure terms | `infrastructure-terms.txt` in that same repository | The production server's address, the Cloudflare account and tunnel IDs, the SSH key's fingerprint and the production image's ID |
| Requester terms | `requester-terms.txt` beside the list, on the workstation only | Names, addresses and words from correspondence, which Paul adds by hand |

*Note.* Reading every branch and the whole history covers a removal that is still waiting for Paul's approval and one that was later lifted. Requester terms stay out of the register's repository because production's read-only token can read everything in it. The register's hosts and article addresses are listed; `-addresses=false` leaves them out.

The check then does two things. `TestNoForbiddenTermsInTrackedFiles` matches the list against every tracked file's path and text, with no path exempt. `tools/termscan` matches it against the message of every commit the push would publish and against every line those commits add, because the test cannot see a commit message or a term that one commit added and a later one removed. It does not read the lines a commit removes. Each of those was added either by a commit in the same push, where it is reported, or by one that is already public, and reading them would block the very commit that takes a term out. Both report the file, the line and the number of the list's entry, and never the matched words.

A plain `go test` prints only `ok` when the test skips for want of the variable, so the test alone proves nothing. `check.ps1` refuses to run without the variable and fails unless the test's own PASS line is present. When a commit that is not yet public has a hit, rewrite that commit before pushing.

The old Cloudflare tunnel's ID was published in this repository's history on 26 May 2026 and stayed in `docs/USER-ACCOUNTS.md` until 30 November 2026. Paul decided to remove it from the file and leave the history alone. A scan of the whole history (`go run ./tools/termscan -- --all`) therefore reports it in the two commits that added it, and the check before a push does not.

## Installable web app

The shared page head links a web app manifest with a stable root identity, root scope, and standalone display. Launching at the root respects the existing browsing preference. PNG install icons derive from the existing logo, with a separate Apple touch icon. Installation uses the browser's native controls. No service worker intercepts requests or caches user-specific HTML; feeds and articles continue using the existing network and server-cache behavior. The app does not promise offline reading. This follows the current [installation requirements](https://developer.mozilla.org/en-US/docs/Web/Progressive_web_apps/Guides/Making_PWAs_installable).

# Command labels

YAVCHN follows PUDL's menu guidance for ellipses, which matches the core of Apple's and Microsoft's: a command's label ends in an ellipsis only when the command needs more input before its operation proceeds (Paul, 2026-10-04). New collection, Rename this collection, Look up a user, Add a note, and Watch another user ask for a name or text, and Delete this collection and Delete my account ask for confirmation, so they carry one. Settings, Account, Blocked domains across feeds, and Keyboard and help only show a window or dialog, so they do not.
