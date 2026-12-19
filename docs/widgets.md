# Widgets

This page lists every widget Ebiten UI offers, says what each is for, and names the demo that shows it. It also explains how to give widgets your own look, one widget at a time or all at once with a theme.

## Trying the demos

Every widget has a small program showing it in `_examples/widget_demos`. From the `_examples` folder, run one with:

```
go run ./widget_demos/<folder>
```

The folder for each widget is named below, after "Demo". `go run ./demo` shows many widgets together.

A demo for the browser, `text_input_web`, builds for WebAssembly only: serve it with [wasmserve](https://github.com/hajimehoshi/wasmserve) and open the address it prints:

```
go run github.com/hajimehoshi/wasmserve@latest -http=:6262 ./widget_demos/text_input_web
```

The `touch` demo runs with `go run` too; to try it with a finger, serve it the same way and open it on a phone on the same network.

## Making a widget

Each widget is made with a `New` function and options, and goes into a container, which lays it out:

```go
button := widget.NewButton(
	widget.ButtonOpts.Text("Play", face, &widget.ButtonTextColor{Idle: color.White}),
	widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { startGame() }),
)
root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
root.AddChild(button)
ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true, ManageCursor: true}
```

The game calls `ui.Update()` from its `Update` and `ui.Draw(screen)` from its `Draw`. Widgets act on the player's input and fire their events in the update, at the game's ticks, an event without handlers costing nothing, and only draw in the draw: a game that draws only frames showing something new, or that runs late and updates twice before a draw, misses nothing. `KeyFocus` gives the interface the keyboard, typed text and the gamepads, which it navigates by; `ManageCursor` lets it set the system's cursor. Both are off until the game turns them on, as a game with two interfaces gives them to one. The package documentation lists every option.

A widget works as soon as it is made: what the game sets before its first frame, such as a tab book's tab, a list scrolled to an entry or a table's column widths, shows from that frame, with the look its options give until its interface's theme reaches it.

A widget of your own reads its interface's input through its widget, `GetWidget().Input()`: the pointer, the keys, the fingers, as its interface saw them this frame, in its `Update`. The widgets it is made of go into a container of its own, which puts them in its tree, so they read the same interface. To take input above other widgets, it adds its own input layer as its interface sets them up, in `SetupInputLayer(layers *input.Layers)`, with `layers.Add`.

## Giving widgets your own look

A widget takes its look from three places, in this order:

1. **Its own options**, such as `ButtonOpts.Image` or `CarouselOpts.ArrowGraphics`. These win over everything else, so one widget can look different from the rest.
2. **The theme** the interface uses (`UI.PrimaryTheme`), for whatever the widget's options leave out. One theme styles every widget the same way.
3. **Defaults**, which a few widgets have for anything neither gives: the loading indicator, the carousel and the canvas draw plain white parts. Others need a theme or options, and say what is missing when they are first laid out.

The three merge field by field, every widget the same way: a widget given one of a button's images, or only its hover text color, takes the others from the theme, and the theme, which every widget of the interface shares, stays as it is. A list given entry colors shows them without the theme's entry images.

### Images

Backgrounds, borders and button faces are nine-slices: images that stretch to any size while keeping their corners and edges as they are.

- `image.NewNineSliceColor(c)` is a plain color.
- `image.NewBorderedNineSliceColor(fill, border, width)` adds a border.
- `image.NewNineSliceRounded(fill, radius, border, width)` rounds the corners.
- `image.NewNineSlice(img, widths, heights)` cuts an image of your own into nine parts: the corners stay, the edges and the middle stretch.

Icons are `GraphicImage`s: an image for each state a widget can be in (`Idle`, `Hover`, `Pressed`, `Disabled`). Buttons, graphics and the carousel's arrows take them. Where a widget draws a small icon or marker itself, an option replaces it with your image: the carousel's arrows and dots, the loading spinner's dots or a spinning icon of your own, the color picker's marker and swatch frames.

### Your own theme

A theme is a `widget.Theme`: one set of looks for each kind of widget (`ButtonTheme`, `ListTheme`, `CarouselTheme`, and so on), and a default face and text color. The simplest way to make your own is to start from a basic theme and change what you want:

```go
theme := themes.GetBasicDarkTheme() // a new theme on every call: yours to change
theme.ButtonTheme.Image = &widget.ButtonImage{
	Idle:    image.NewNineSlice(buttonIdle, [3]int{8, 32, 8}, [3]int{8, 16, 8}),
	Hover:   image.NewNineSlice(buttonHover, [3]int{8, 32, 8}, [3]int{8, 16, 8}),
	Pressed: image.NewNineSlice(buttonPressed, [3]int{8, 32, 8}, [3]int{8, 16, 8}),
}
theme.CarouselTheme.PrevGraphic = &widget.GraphicImage{Idle: leftIcon}
theme.CarouselTheme.NextGraphic = &widget.GraphicImage{Idle: rightIcon}
ui := &ebitenui.UI{Container: root, PrimaryTheme: theme}
```

- `themes.GetBasicDarkTheme()` and `GetBasicLightTheme()` give the two basic themes: one theme in two palettes, so every widget the one styles the other styles too.
- `GetBasicDarkThemeWith(themes.Rounded(6), themes.Borders(2))` gives them with rounded corners and borders.
- To follow the system's light or dark mode, give the UI both themes: `ui.DarkTheme` and `ui.LightTheme`. It switches its `PrimaryTheme` between them as the mode changes, checking twice a second.
- A theme can also be written from nothing, as a `&widget.Theme{...}` with the parts your interface uses.

Change a theme before building the interface. To switch themes later, such as from a settings menu, set `UI.PrimaryTheme` to a different theme; the interface takes it on its next update. Windows take the interface's theme unless given their own; a window is given it as it is added, or before, with `ui.ThemeWindow(w)`, to measure it and place it before adding it. Each interface has its own theme: two interfaces side by side can look different. One widget can have a theme of its own with `GetWidget().SetTheme(theme)`.

Demo: `theming`.

## The interface

**`ebitenui.UI`** is the root of an interface. Besides the root container, it holds the windows, the theme, and which widget has the focus. It also turns keys and gamepads into navigation (`GamepadFocus`, `BackHandler`), by its `Bindings`; as they navigate, the pointer's hover goes until the mouse moves, so only the focus shows. It knows the device the player last used, the keyboard and mouse or a gamepad (`Input().LastDevice()`), and the gamepads connected (`Input().Pads()`): `DeviceHandler` and `GamepadsHandler` tell the game as they change, so its own hints and controls follow the device in hand, as the interface's prompts do by themselves.

A few of its methods help with special cases:
- `Changed` tells a game that draws only frames showing something new when widgets changed the picture by themselves.
- `Layout(width, height)` lays the interface out without drawing it, so the game can place things by its widgets before the first frame.
- `ScreenTransform` makes the pointer work on an interface drawn scaled or moved, such as a pixel-art interface drawn small and enlarged.
- `Input()` is what the interface made of the devices this frame, for the game too: `Hovered()` tells whether the pointer is on one of its widgets, so the game passes clicks to its world only when not, `Typing()` whether the keys typed are a text input's, so the game keeps its own keys off meanwhile, and `Input().CursorShape()` the cursor its widgets wish. `widget.TakesPointerAt` tells it of a widget and a point: whether it, or a widget it holds, acts on the pointer or draws a box there.
- `UpdateFrom(snapshot)` updates an interface from devices read once, `input.Snapshot.Read()`, for a game with several interfaces: each sees every press once.

Each interface owns what its widgets share: its theme, its settings (`DoubleClick`, `TextCache`, `KeyFocus`), its input (what was just pressed, hover, the cursor's shape it wishes, its input layers), the events they fire, which it handles at the end of its update, the changes `Changed` reports, the text cache's pages and the popups drawn on top. A widget finds them through the container or window at the top of its tree, so two interfaces side by side keep apart, a widget moved into another interface takes that one's, and a widget in none, not added yet or removed, shares nothing until it is added, but its events: those of a widget removed go to the interface it left, those of one not added yet to the interface it joins. The devices, the mouse, keyboard, gamepads and touch screen, are the process's: interfaces update one after another on the game's goroutine, as Ebitengine runs them; updating interfaces at once on several goroutines isn't supported.

Demos: `demo`, `focus`, `touch`.

**`Container`** holds widgets and lays them out, on an optional background. **`Panel`** is a container drawn on the theme's panel background. Demo: `basic_container`.

## Layouts

A container's layout decides where its widgets go. Each widget can say how it wants to be placed with `widget.Opts.LayoutData`.

- **`RowLayout`** puts widgets in a row or a column, with spacing between them, each at its preferred size along it: widgets that need more room than the row has run past its end. A widget can stretch across, fill the room the others leave along the row, shrinking to it or growing, as a scroll container does to scroll its content, or be held to a maximum size. Demo: `layouts`.
- **`GridLayout`** puts widgets in columns and rows. Each column or row can keep its size, stretch, or take a share of the space by weight; one that stretches or has a weight gets no less than its widgets need while the space holds every one's. Demo: `layouts`.
- **`AnchorLayout`** pins widgets to a corner, an edge or the middle, optionally stretched and held to a maximum size. Demo: `layouts`.
- **`StackedLayout`** stacks widgets on top of each other, all as big as the biggest. Demo: `layouts`.

## Text and images

- **`Text`** shows text in a face and a color, wrapped at a width if you give one. It can show colored words and clickable links written in BBCode, a color or a link going on over lines until its tag ends it and ending with the label, other tags shown as written unless stripped; and a shadow. The keys and a gamepad reach each link, framed while it holds the focus, and Enter, Space or a gamepad's Activate follows it as a click does. Its padding sits around its lines, its position placing them in the room left. A line too long for its room can end where it fits with "…" ("..." in a face without it), showing whole in a tooltip while hovered, scroll as a marquee to its end and back, waiting while hidden or while the game's window is unfocused, or wrap onto more lines at its room, the text growing as tall as they are (`TextOpts.Overflow`); labels and buttons take it too. With the interface's `TextCache` on, its texts are drawn from images of themselves, which is faster for text that rarely changes. `SetLabel` lays a new label out in the frame it is set, even from a handler or after the interface's update; a `Label` set in place after the text updates is laid out the next frame. A label your game rebuilds each frame, such as a clock or a readout, can be built in a byte buffer you keep and set with `SetLabelBytes`, which makes a new string only when the text changes. Demos: `text`, `cursor`.
- **`Label`** is a text with its own color for when it is disabled, as buttons and check boxes use; its links take the focus as a text's do, and `SetLabel` lays it out as a text's does. Demo: `text`.
- **`Prompt`** shows an input and what it does, as games show over the world: "[F] Pay respects", a cap with the key's or the gamepad button's name in it before a text, on no background, or on one of its look's for a menu or a hint bar. Given both, it shows the one of the device the player last used. It tells when its input is pressed, or with a hold, once held long enough, a ring filling around the cap meanwhile; a click or a tap on it is its input pressed, and with a hold, the mouse or a finger held on it fills the ring. Disabled, it takes nothing and shows in its look's disabled colors. With `RingRoom` in its look, one without a hold keeps the ring's room too, so prompts in a column or a bar line up. `SetText`, `SetKey` and `SetButton` change its text and its controls, as a game's controls are bound anew. Demo: `prompt`.
- **`Graphic`** shows an image, a stretchable nine-slice, an animated GIF, or an image for each state (idle, hovered, pressed, disabled). Demos: `graphic_gif`, `button`.
- **`TextArea`** shows text too long for its space in a scroll pane, wrapped at its width. With `MaxLines` it keeps only its last lines, like a log, and its scroll modes keep it at the start or the end as the text changes. Its links take the focus as a text's do, the view scrolling to show each, its scrollbars after them; with no link, it takes the focus itself while its text overflows, and the keys scroll it. Demo: `text_area`.

## Buttons and choices

- **`Button`** is pressed with the mouse, a finger, Enter or Space, or a gamepad's A button. It can show text, an icon or both, the icon after the text or before it, and can stay pressed as a toggle. It can call the player's eye, as to a reward to claim, with a pulsing border, its text turning a color and back, or a band of light sweeping across (`ButtonAttention`), in its theme's `AttentionColor`, moving at the game's tick rate and waiting while hidden or disabled. Demo: `button`.
- **`Checkbox`** is checked or unchecked, optionally with a third, greyed state, and a label. Demo: `checkbox`.
- **`RadioGroup`** makes a set of buttons or check boxes where only one is chosen at a time. It is a helper rather than a widget you place. Demo: `radio_group`.
- **`Slider`** picks a number between a minimum and a maximum, by dragging its handle, with the keys, the wheel or clicks on its track, which held page on until the handle reaches the pointer. It can be horizontal or vertical, and inverted. It can show marks at chosen values along its track, each labeled or not, its labels under it or at its side, and keep to them: dragged, it takes the nearest mark, and its keys, clicks and the wheel move it to the next. Demo: `slider`.
- **`Knob`** picks a number by turning, as a dial does: dragged up or right it turns up, down or left down, its whole range in 200 pixels, a click turning it nothing, or it points where the pointer is as it is dragged around it (`KnobDragCircular`), and the wheel and Left and Right while focused turn it a step. Its indicator points from -135 degrees to 135, an arc around it filling up to its value. Its face, indicator and arcs come from its theme, or it draws its own once. Demo: `knob`.
- **`ColorPicker`** picks a color on a wheel of hues with a brightness slider, or on a square with a hue slider, and can offer preset swatches. A press shows the color under it; a drag tells each new color it picks (`Dragging`), and its end tells the color picked, once. The keys and gamepads reach the wheel or the square, the slider and each swatch: the directions move the marker a step along its row or column, repeating while held, up to the edge, where a gamepad's move the focus on, and Enter or A picks a swatch. The part holding the focus is framed in white over black, or by the game's `FocusFrame`. Demo: `color_picker`.

## Typing

- **`TextInput`** is a line of text the player types. It supports selecting with the mouse, Shift and a double click, a placeholder, checking what is typed, hidden text for passwords, and the platform's input method for languages like Chinese or Japanese. With `Multiline` it takes several lines, wrapped at its width, which scroll in a scroll pane: the wheel, a finger and a scrollbar shown while they overflow it, and the caret as it moves. `CursorPosition` and `SetCursorPosition` read and place the caret, and `Select` selects part of the text. Demo: `text_input`.
- **`SearchBar`** is a field to search with: a magnifier, the text, and a button to clear it. It tells you the search once the player pauses typing, so a list or a table filters once per search, and Back clears it. It matches a text holding the search, of any case; toggles after the text, "Aa" and ".*", have it match the case or read it as a regular expression, and `Matches` tells whether a text matches, so a filter is one call. Demo: `table`.
- **`OnScreenKeyboard`** is a keyboard of buttons for typing with a gamepad on a platform without a keyboard of its own; the interface opens it for a focused text input. Demo: `focus`.

## Lists and choosers

- **`List`** shows entries to choose from in a scroll pane. It only keeps widgets for the rows in view, so it handles thousands of entries. Entries can be text, rows of any widget all the same height, or a widget each of its own height. A filter shows only the entries it keeps, as a search does (`SetFilter`). The keys and a gamepad move through a list of text or rows as one stop, choosing its entries; through the widgets in its entries' own widgets (`EntryWidgetFunc`) one by one, the list scrolling to each. `FocusedEntry` tells the game the entry the keys are on. Demo: `list`.
- **`Table`** shows rows of data in columns under a header, like a spreadsheet, and handles thousands of rows. Each column formats its cells your way, such as numbers in scientific notation or dates. A click on a column's header sorts by it, again the other way, and Shift and a click sorts by one more column; only a sortable column's header lights up as hovered. Dragging a header's edge resizes a column, a finger from further off than the mouse, the table keeping its width: its rows scroll sideways once the columns are wider than it. A click chooses a row and a double click or a double tap activates it, such as to open it; `SetSelectedRow` chooses one from code. With the keys or a gamepad, Enter or A chooses the row they are on and again activates it, Up from the first row reaches the header, and Down goes back: Left and Right choose a column, Enter or A sorts by it, Shift+Enter or X adds it to the sort, and Ctrl+Left and Ctrl+Right or the shoulders resize it; `HeaderFocus` and `FocusedRow` tell the game where the keys are, for its hints. A header or a cell cut short, ending with "…" as a text does, shows whole in a tooltip while hovered. A filter, fed by a search bar, shows only the rows it keeps. With a rank column and a highlighted row it makes a leaderboard; `ScrollToRow` scrolls to a row, as a leaderboard opens on the player's. Demo: `table`.
- **`ListComboButton`** shows the chosen entry on a button that opens a list to choose another. The list opens at least as wide as the button, as wide as its entries with `ComboWidthContent`, or at a width you give (`ContentWidth`); its entries fill it while they fit, no room kept for the scrollbar. `SetEntries` gives it new entries: the one selected stays while among them, else the first is selected. Down, Up, Enter or a gamepad's A open the list; the directions move through it, and Enter or A chooses, closing it. `FocusedEntry` tells the game the entry the open list's keys are on. Demo: `combo_box`.
- **`ComboButton`** is a button that opens any content under it, at least as wide as the button unless `ContentWidth` says otherwise; the content is drawn in the interface's theme. A click outside it closes it; `SetContentVisible` opens or closes it from the game. Keys and gamepads reach its button, which Enter or A presses and Down and Up open, and then what the content holds; Back closes it, the focus going back to the button. **`SelectComboButton`** shows the entry your game chooses (`SetSelectedEntry`) on its button and tells of the change, for content that offers choices. Demo: `combo_box`.

## Pages and scrolling

- **`ScrollPane`** shows content bigger than its space with scrollbars, scrolled up and down and sideways by the scrollbars, the wheel, a finger, dragging, the game, and the focus, which it scrolls into view. PageUp and PageDown scroll the pane holding the focused widget a page, and so does a gamepad's right stick with `GamepadFocus`, as far as it is pushed. With nothing inside that takes the focus, the view takes it in place of the scrollbars while the content overflows, shown by its `Focused` image: the directions scroll it a wheel notch, and at its end a gamepad's move the focus on. Each way's scrollbar follows a policy: `ScrollbarAuto`, the default, shows it only while the content overflows that way, keeping its room while hidden so nothing moves; `ScrollbarAlways` always shows it; `ScrollbarNever` shows none and keeps no room, and the content still scrolls that way; `ScrollbarAutoReflow` shows it while the content overflows and gives its room to the view while it fits, for content as tall at any width, such as a list's rows. The view can be capped in height. As the content changes size, what shows stays in place, and content scrolled to its end stays at its end, as a log does. Lists and text areas scroll in one. Use it for a settings page or any column of controls that may not fit.
- **`ScrollContainer`** is the view a scroll pane scrolls, without scrollbars: content bigger than its space, clipped to it, scrolled by its `ScrollTop` and `ScrollLeft`, `ScrollBy`, a finger, dragging the mouse with `DragToScroll`, and the keys while it holds the focus, as a scroll pane's view does. Demo: `scroll_container`.
- **`FlipBook`** shows one page of several at a time; the game switches between them. Demo: `flip_book`.
- **`TabBook`** shows pages behind a row of tabs, or a column beside them (`TabPosition`). A row wider than the tab book scrolls between two arrows, by them, the wheel, and to the tab shown or focused. While it holds the focus, a gamepad's shoulder buttons, Ctrl+Tab and Ctrl+Shift+Tab, and Ctrl+PageDown and Ctrl+PageUp show the tab after or before, round, past disabled tabs; the focus moves to the new tab's button, or from inside a page to the first widget in the new one. A tab book inside another's page turns first. Demos: `tab_book`, `theming`.
- **`Carousel`** shows one page at a time with arrows, dots and swipes to move between them, sliding each new page in. Keys and gamepads reach its arrows, and while one holds the focus, Left and Right turn the pages. It can loop and move on by itself, like a loading screen, waiting while the game's window is unfocused or an arrow holds the focus so no page goes by unseen. In steps mode, each page opens only once the game marks the steps before it as done, like a tutorial. Demo: `carousel`.

## Windows and popups

- **`Window`** shows content over the interface. It can block what is under it, have a title bar, its own or one `WindowOpts.Title` builds in the theme's `WindowTheme`, its title changed by `SetTitle`, with buttons to close the window and to minimize it, collapsing it to its title bar, be dragged, be resized by its right and bottom edges and by its corner, both ways at once, with a grip shown there if asked (`ResizeGrip`), close on a click outside, fade in and out, and keep itself at a place on the screen, such as its middle or a corner with a margin, or stretched across it, as the on-screen keyboard along the bottom, as its size or the screen's changes, never larger than the screen less the margin; a window kept so can't be moved (`Movable`). It can size itself to its contents as they change (`Dynamic`); one the player can resize keeps the size given it, never smaller than its contents. A press on an edge resizes the window and reaches nothing under it, though the wheel there still scrolls what is under it. As a drag by its title bar moves it, it tells of each move (`DragEvent`), and a handler may place it anew, as on a grid; once let go, it tells of a move (`MoveEvent`) or a resize (`ResizeEvent`) only if the window moved or changed size. The keys and a gamepad move it too: with the focus inside, the Menu key or button, when no context menu opens (or `ui.MoveWindowByKeys(w)`), has the directions and the left stick move it a step, Ctrl and the directions or the right stick resize it, Enter or Activate keep it there and Back put it back; meanwhile the keys reach no widget, and `ui.MovingWindow()` gives the window, for a game's hints. Back closes a window holding the focus that has a close button or closes on a click (`Closable`). A widget given in `WindowOpts.FocusOnOpen` takes the focus as the window opens, and the focus goes back to the widget focused before as it closes, unless it went out of the window; a window opened from it, as the next of a dialog's questions, gives the focus back there too. A window with nothing inside that takes the focus, which the player can move, resize or close, is a focus stop itself, at its title bar, framed while it holds the focus (`WindowParams.FocusFrame`): Enter or Activate there moves it. A click brings a window over the others of its `DrawLayer` (unless `DisableRelayering`), never over a higher layer's; a window with a `DrawLayer` below 0 draws under the interface's container and takes the input the container's widgets over it leave: where one acts on the pointer or draws a box, that one takes it. A hidden window takes no input. Demo: `window`.
- **`Dialog`** is a window asking the player to choose, such as an alert or a yes/no question. It stays in the middle of the screen unless placed with `CenterIn`. With `BackChoice`, Escape or a gamepad's B chooses one of its choices, as the cancel of a question; with `FocusChoice`, a choice takes the focus as the dialog opens, so Enter or a gamepad's A chooses it, and the focus goes back where it was as the dialog closes. `Choice` gives a choice's button, to disable a choice the game doesn't allow now, which neither its button nor Back chooses then, or to label it anew. Demo: `dialog`.
- **Context menus** open on a widget with a right click, a long press, the context-menu key or a gamepad's Menu button. Code opens one too, as a menu bar's buttons do (`ui.OpenContextMenu(w)`): below the widget, the focus on the menu's first entry, and back where it was as the menu closes; one opening closes the one open, and code closes the one open too (`ui.CloseContextMenu()`). Demo: `context_menu`.
- **`ToolTip`** shows content while the pointer rests on a widget, after its delay, on a long press with a finger, or while keys or a gamepad have moved the focus onto the widget or a widget inside it, always within the screen. For the focus, a tooltip that follows the pointer shows as if the pointer rested at the middle of the widget's bottom edge, and goes as the focus leaves or the mouse moves. A click hides it until the pointer leaves the widget. A disabled widget shows none, unless the tooltip tells why it is disabled (`ShowOnDisabled`). Demo: `tooltips`.
- **`Toast`** shows a short message, or any widget such as an icon beside a title, for a few seconds: a game saved, a gamepad plugged in. It can fade in and out, and a new message takes the place of the one showing. Its time waits while the game's window is unfocused, the toast is hidden or the focus is in its content, so the player doesn't miss it; the keys and gamepads reach what its content holds. A dismissible toast goes before its time when the player swipes it sideways, with a finger or the mouse, or presses Back with nothing else taking it: the newest dismissible toast showing goes, rather than the interface's `BackHandler` being called. Demo: `toast`.
- **`Notifications`** shows notices in toasts, one under another: achievements, saves, a friend online. As many show at once as you allow, one by default, and the rest wait their turn, so none is lost when several come at once. They line up on the side you anchor them to, so a wider notice moves none of the others. Each notice's time starts when it shows. Its toasts take the toast's options, so dismissible notices are swiped away or taken by Back, the newest first, and a waiting one shows in their place. Demo: `toast`.
- **`DragAndDrop`** lets the player drag something from one widget and drop it on another. The drop goes to the topmost widget under the pointer that takes it, and of widgets holding one another, to the innermost; over a modal window, only to it and the windows over it. A finger drags once held for the widget's long press, so a swipe over it still scrolls. The keys and gamepads drag too: Activate picks up the focused source, or, when it activates nothing, the source holding the focused widget (`StartDragByKeys`); the directions, together for a diagonal, take the drag to the nearest target that way that takes it, and Activate drops it there. A source with nothing inside that takes the focus is a focus stop itself, framed while it holds the focus (`DragAndDropOpts.FocusFrame`), where Enter picks it up too; Enter also drops. Back puts any drag back, and the interface doesn't act on it too. A drag closes the open context menu, unless it began inside it. Demo: `drag_and_drop`.

## Progress

- **`ProgressBar`** shows progress that is known, such as a download's percentage. It can show a label over it, its percentage, a count such as 3/5, or text of your own, centered or placed by text options, as at its end (`LabelOpts`); marks along it at its milestones, lit once reached; zones of its values each filled in its own color, as a gauge's red end, or all of it in the color of the zone its value is in, as a health bar red when low; and levels, as an XP bar, showing the progress through the current level. Its events tell when its value fills it, empties it, passes a mark either way or reaches another level. Its label is worked out only as its value changes. Demo: `progress_bar`.
- **`Loading`** shows that something is loading for an unknown time: a bar with a sweeping band, or a spinner, with optional tips under it, which wait while the game's window is unfocused. Demo: `loading`.
- **`Checklist`** shows things to do, each with a mark for its state: pending, done or failed. Use it for tasks, a mission's objectives or a tutorial's steps. The game sets each item's state as it happens, and the player ticks the items that are tickable. Done items fade and can be struck through, an item can show a count such as "3/5", and a title line can show the progress in your words. In sequential mode the current step is highlighted, and the steps after it fade, or stay hidden until it is reached. Demo: `checklist`.

## Your own drawing

- **`Canvas`** is a widget your game draws into, such as a minimap or a chart. It is laid out like any widget, what you draw stays inside it, and its events tell you where the pointer is. You draw at the size it is laid out at, or, given a size of its own (`CanvasOpts.Size`), on a picture that size, which it scales to its place: as big as fits keeping its shape, stretched to fill it, by whole numbers for crisp pixel art, or not at all (`CanvasScale`). That picture is an image it keeps from frame to frame, given back while the canvas is hidden; `ToPicture` finds where a point of the screen is on it. Demo: `canvas`.
- **`GlyphCache`** draws and measures text as `text.Draw` and `text.Measure` do, from glyphs laid out the first time each text is drawn: labels drawn every frame, on a canvas or the screen, are not shaped again and allocate nothing.

## What every widget has

- **Focus and navigation**: Tab and Shift+Tab move the focus on and back, and with `GamepadFocus` so do a gamepad's D-pad and left stick, toward the nearest widget that way. Tab goes round by `TabOrder`, then in the order widgets are drawn: the windows under the root container, the container, the windows over it, or, with a modal window shown, only it and those over it. A view scrolls to the widget the focus moves to, each view holding it as far as it needs, a scroll pane where its `FocusAt` says; a direction reaches a widget scrolled out of a view only from inside that view. The focused widget acts on the keys it understands, such as a slider on left and right; the arrow keys move no focus. A direction held repeats, and so does a press held on a slider's track, as the interface's `Repeat` setting says. Demo: `focus`.
- **Keys and buttons**: every key, gamepad button and stick the interface and its widgets act on comes from the interface's `Bindings` (`input.Bindings`): each command, such as Back, the next focus or a text field's Backspace, with the keys, combinations such as Shift+Tab, buttons and stick directions that give it. Unset, they are `input.DefaultBindings`, the keys this page names. The interface only reads them: a game that lets the player rebind keeps its own bindings, saves them and checks them for clashes, and fills the interface's from them. Each interface has its own. A combination needs its modifiers held, and more held do no harm, unless a longer combination on the same key is held. Typed text is apart from them. Demo: `focus`.
- **Events**: every widget can tell you when the pointer enters, moves over, presses, clicks, double clicks, long presses or scrolls on it, through `GetWidget()`; how long a long press is, its `LongPressDuration`. A press that scrolls a view, or swipes a carousel's page or a toast, long-presses nothing, and a finger's long press keeps the view it is in from scrolling. A value a widget holds, its state, selection, page, text, color or focus, tells of a change once, whether the player or the game made it, and of nothing when set to the value it has, nor of the value it is made with (`InitialTab`, `InitialEntry`, `InitialElement`). A release tells only of a press that began on the widget, released on it or off it (`Inside`); a press on a widget hidden, or taken out of the interface, as it goes ends as a release off it, clicking nothing. How close in time and place two clicks make a double click is the interface's `DoubleClick` setting, which a game may let the player change. The pointer over a widget is over the widgets holding it too, for their enter and exit, tooltips and drops, also where a part of it takes presses on an input layer of its own, as a scroll view's content or a slider's handle; a press goes only to the widgets on the topmost layer under it.
- **Showing, hiding and disabling** (`SetVisibility`, `Disabled`), and **cursor shapes** over a widget. Every layout reads visibility the same way: `VisibilityShow` draws a widget and gives it its room, `VisibilityHide` draws nothing but keeps its room, so what is around it stays put, and `VisibilityNone` draws nothing and gives it none, as if it weren't there. A hidden widget, or one in a hidden container, takes no pointer or keys and does no work: its timers wait, as a toast's or a carousel's, and what moved on by itself, as a list gliding after a drag, stops. A disabled widget, or one in a disabled container (`IsDisabled`), shows its disabled look and takes no press, click, long press, keys or focus, and shows no cursor shape; the pointer still hovers it, and the wheel still scrolls its views. Its tooltips show only with `ShowOnDisabled`, as one telling why it is disabled. The focus moves on from a widget disabled, hidden or taken out of the interface. Demos: `visibility`, `cursor`.
- **Testing**: the `uitest` package plays a player in tests, clicking, typing and pressing gamepad buttons where a player would; see the README.
