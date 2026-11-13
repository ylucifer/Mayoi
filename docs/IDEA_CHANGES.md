# IDEA fork 的变更说明

> 上游的 `CHANGELOG.md`、`README.md`、`docs/SETTINGS.md` 是上游文档，本 fork 不修改它们的正文；
> 每个文件只在开头留一行指向本文件。本文件收集这个 fork 的变更说明，按上游文件分节。
> 约定见 [IDEA_PLAN.md](IDEA_PLAN.md) 的 §4.3。

## CHANGELOG.md

本节的条目就是本 fork 会写进 `CHANGELOG.md` 的内容；上游的 `Unreleased` 与各版本条目仍留在
`CHANGELOG.md` 里，没有搬过来。

### Unreleased

#### 界面与源码管理

- Source Control's sidebar becomes two tabs, **Changes** and **History**: the changes list their files alone, and the history lists the branch's commits with the files of the one chosen below them.
- Source Control lists the changes in two groups, Changed and Untracked, without staging: every file that differs from HEAD shows once, and a button switches the lists between flat and a tree of folders.
- Clicking a file of Source Control opens its diff alone in a tab of its own, against HEAD for the changes and against its parent for a commit's files.
- A file's diff in **Source Control** opens at its lines, without the header or commit message above them.
- A diff's toolbar grows to a 28-point band, IDEA's panel-toolbar height, with larger icons that take a click more easily.
- The tab menu of a diff offers **Copy Path** and **Copy Relative Path** for the one file the diff shows.
- Source Control marks the file whose diff the window shows, and switching tabs moves the mark with the tab.
- A border under a diff's toolbar parts it from the diff below, which used to blend into it.
- The commit message box and the branch and remote panels leave Source Control, which reads the work tree without changing it; commits stay in the **Git** menu.
- A chosen button on a tool window stripe keeps its icon visible, and lights in a tint of the theme's chosen color instead of a solid block.
- The chosen rows of the pickers, as Go to File, keep their text over the mark of the choice, which Islands Dark's solid chosen color used to cover.

#### 启动、窗口与桌面

- A `data` folder beside `Mayoi.exe` makes the app portable: the settings and window state stay beside it, not in the user profile.
- Starting Mayoi opens the welcome page instead of the last session's folders and tabs.
- A folder of the last session reopens with its tabs from the welcome page's recent folders.
- The welcome page lists only the recently opened folders, and only while no folder is open.
- Opening a file from the command line, as `mayoi main.go`, opens it alone instead of with the last session's windows.
- On Windows, double-clicking Mayoi.exe no longer opens a command line window.

#### 导航与快捷键

- **Go › Back** and **Go › Forward** return the caret through the jumps of navigation: definitions, Go to File, a line and symbols.
- Back takes `Ctrl+Alt+Left` and Forward `Ctrl+Alt+Right` on Windows and Linux, `⌘[` and `⌘]` on Mac, as IDEA's keymap has.
- On Mac, `⌘[` and `⌘]` no longer indent and outdent, which `Tab` and `⇧Tab` still do in the editor.
- On Windows and Linux, Go to File takes `Ctrl+Shift+N` and Find Action `Ctrl+Shift+A`, as IDEA's Windows keymap has.
- Replace takes `Ctrl+R`, Replace in Files `Ctrl+Shift+R` and Open Recent `Ctrl+E` on Windows and Linux.
- Delete Line takes `Ctrl+Y` and Close Editor `Ctrl+F4` on Windows and Linux, as IDEA's Windows keymap.
- New File takes `Alt+Insert`, the terminal `Alt+F12`, Commit `Ctrl+K` and Pull `Ctrl+T` on Windows and Linux.
- Copy Path takes `Ctrl+Shift+C` on Windows and Linux, `⌘⇧C` on Mac, as IDEA's copy-path key.
- Moving a line takes `Alt+Shift+Up` / `Alt+Shift+Down` and duplicating one `Ctrl+D`, `⌘D` on Mac, as IDEA has them.
- Inserting a line below also takes `Shift+Enter`, and Redo no longer takes `Ctrl+Y` on Windows and Linux.

#### 主题

- The new **Islands Dark** theme, after PyCharm's Islands: dark islands on a charcoal frame, always dark.

#### 索引与命令行

- A folder opened through a junction, as `mklink /j` makes, indexes its definitions instead of showing `Index unsupported`.
- A project's `.dart_tool` folder is left out of the file index and the definitions index, which keeps a Flutter project's walk from stalling on its build artifacts.
- `mayoi` says when the command socket a crashed app left cannot be removed, after briefly retrying.

### 0.18.0

这些是本 fork 的累积改动，原先被加在上游 `0.18.0` 节的顶部；它们不属于上游的 `0.18.0` 发布说明，
因此搬到这里。

- In the explorer, a `.js` file beside a `.ts` or `.tsx` of the same name folds under it, hidden until its row opens.
- Revealing a folded file in the explorer, as by opening it, opens the row it folds under.
- A `Ctrl`-click, `Cmd` on Mac, on a word of a code file jumps to where it is declared, in its file or across the project: functions, methods, types, and of Go, JavaScript, TypeScript, Python and Rust also the variables, constants and fields.
- While the `Ctrl` keys are held, a word the pointer is on that has a declaration underlines in the theme's accent, and the pointer turns to a hand.
- The status bar keeps the definitions index in view: `Indexing N files…` while it walks the project, the memory it holds once done, or `Index unsupported` when the project has no files it reads.
- The index gives the parser's arenas back after each batch of files, which keeps a walked project from holding hundreds of megabytes the collector cannot reach.
- When declarations share a name, the one nearest wins, and one in TypeScript outranks the one in JavaScript beside it.
- A jump lands with the name selected and its line lit.
- A `Ctrl`-click on a note still follows wiki links as `Cmd`-click did.
- The window is laid out as IDEA's new UI is: a main toolbar, a tool window stripe at each side and a 30-point status bar.
- The main toolbar holds the menu, the project and its branch at the left, a search box at the middle and commands, settings and theme at the right.
- The toolbar's switch at the top right turns a project's files writable; by default Mayoi opens read-only for review.
- A read-only project takes no typing, replacing, or making, renaming or deleting of files, while finding, the diffs and Git still work.
- The explorer, the search and the source control open from the left stripe's buttons, as IDEA's stripes lay them out.
- The terminal's entry sits at the foot of the stripe of the side it docks at, past a divider, as IDEA's bottom tool windows do.
- The sidebar's header is a tool window's title, and its view switches are the stripe's buttons.

## README.md

上游 README 的正文不动。本 fork 想在 README 里体现的内容如下。

### Themes

上游的 Themes 一行没有 Islands Dark。本 fork 的写法：

> **Themes:** light and dark, The Matrix with digital rain and the White Rabbit, Islands Dark, Purple Gold, the
> Halloween themes Jack-o'-Lantern, Witch's Brew and Blood Moon, and Claude, Qoder, Grok Bot and Cursor, each in
> light and dark

### macOS 快捷键表

上游的快捷键表是本 fork 改动最多的部分之一。相对上游，本 fork 的写法：

| Shortcut | Action |
|---|---|
| ⌘F / ⌘R / ⌘G | Find / replace / next match |
| ⇧⌘F / ⇧⌘R | Find in files / replace in files |
| ⌘K / ⌘T / ⇧⌘C | Commit / pull / copy path |
| ⇧⌥↑ / ⇧⌥↓, ⌘D | Move line up / down, duplicate a line |
| ⇧⌘K / ⌘↵, ⇧↵ / ⇧⌘↵ | Delete line / insert line below / insert line above |

Windows 与 Linux 的 IDEA 键位（`Ctrl+Shift+N`、`Ctrl+Shift+A`、`Ctrl+R`、`Ctrl+E` 等）只在
Windows / Linux 生效，因此不写进这张 macOS 表。

## docs/SETTINGS.md

上游 `docs/SETTINGS.md` 的正文不动。本 fork 新增了 `writable`，如果写进上游文档，会是下面这些内容：

### 设置表

在 `autoSave` 一行之后加：

| Setting | Default | Values | Where |
|---|---|---|---|
| `writable` | `false` | `true`, `false` | The toolbar's writable switch, at the top right |

### 设置说明

- **`writable`** is what lets you edit the files of a project by hand. It is off, so Mayoi opens read-only for
  reading and review: typing, undo and redo, replacing, and making, renaming or deleting files in the tree do
  nothing, while finding, jumping, the diffs and Git all work. The switch at the right of the main toolbar turns
  it on for the folder, writing it to the folder's `.mayoi/settings.json`.

### 文件夹自己的设置

文件夹可覆盖的设置列表加上 `writable`：

> A folder can set these: `autoSave`, `writable`, `wordWrap`, `markdownPreview`, `previewMermaid`, `previewMath`,
> `terminalCopyOnSelect`, `diffHighlight`, `diffWhitespace`, `diffContext`, `diffCrossFiles`, `mergeAutoApply`,
> `blame`, `aiModel`, `vim` and `vimCtrlKeys`.

### 设置同步

本 fork 把 `writable` 加进了不同步的键：它是项目自己的，跟着项目文件夹走，不跟着账号走。上游原有的
`scmRepositoryOpen`、`scmRemotes` 等不同步项不变。
