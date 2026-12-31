# Widget

`widget` has what an interface is made of: the widgets, the layouts that place them, and what every widget has in common. The interface they go into is in [Ebitenui](ebitenui.md).

| Widget | What it is for | Demo |
|---|---|---|
| **[Containers and layouts](#containers-and-layouts)** | | |
| [`Container`, `Panel`](#container-and-panel) | Holding other widgets | `basic_container` |
| [`RowLayout`, `GridLayout`, `AnchorLayout`, `StackedLayout`](#layouts) | Placing a container's widgets | `layouts` |
| **[Text and images](#text-and-images)** | | |
| [`Text`](#text) | Text, with colors, links and wrapping | `text`, `cursor` |
| [`Label`](#label) | A text with a color for when it is disabled | `text` |
| [`Prompt`](#prompt) | A key or a button and what it does: "[F] Pay respects" | `prompt` |
| [`Graphic`](#graphic) | An image, a nine-slice or a GIF | `graphic_gif`, `button` |
| [`TextArea`](#textarea) | Text too long for its place, such as a log | `text_area` |
| **[Buttons and choices](#buttons-and-choices)** | | |
| [`Button`](#button) | An action, or an on and off toggle | `button` |
| [`Checkbox`](#checkbox) | Yes or no | `checkbox` |
| [`RadioGroup`](#radiogroup) | One of a few | `radio_group` |
| [`Slider`](#slider) | A number in a range | `slider` |
| [`Knob`](#knob) | A number, by turning | `knob` |
| [`ColorPicker`](#colorpicker) | A color | `color_picker` |
| **[Typing](#typing)** | | |
| [`TextInput`](#textinput) | A line of text, or several | `text_input` |
| [`SearchBar`](#searchbar) | A search | `table` |
| [`OnScreenKeyboard`](#onscreenkeyboard) | Typing with a gamepad | `focus` |
| **[Lists and choosers](#lists-and-choosers)** | | |
| [`List`](#list) | Entries to choose from, by scrolling or by pages | `list` |
| [`Table`](#table) | Rows of data in columns | `table` |
| [`ListComboButton`](#listcombobutton) | One of a list that opens from a button | `combo_box` |
| [`ComboButton`, `SelectComboButton`](#combobutton-and-selectcombobutton) | Any content that opens from a button | `combo_box` |
| **[Pages and scrolling](#pages-and-scrolling)** | | |
| [`ScrollPane`](#scrollpane) | Content larger than its place, with scrollbars | `scroll_container` |
| [`ScrollContainer`](#scrollcontainer) | The same without scrollbars | `scroll_container` |
| [`FlipBook`](#flipbook) | One page of several, turned by the game | `flip_book` |
| [`TabBook`](#tabbook) | Pages behind tabs | `tab_book`, `theming` |
| [`Carousel`](#carousel) | Pages turned by arrows and swipes, such as a tutorial | `carousel` |
| **[Windows and popups](#windows-and-popups)** | | |
| [`Window`](#window) | Content over the interface | `window` |
| [`Dialog`](#dialog) | A question to the player | `dialog` |
| [Context menus](#context-menus) | A menu for a widget | `context_menu` |
| [`ToolTip`](#tooltip) | A hint for a widget | `tooltips` |
| [`Toast`](#toast) | A short message for a few seconds | `toast` |
| [`Notifications`](#notifications) | Several, in turn | `toast` |
| [`DragAndDrop`](#draganddrop) | Dragging something from one widget to another | `drag_and_drop` |
| **[Progress](#progress)** | | |
| [`ProgressBar`](#progressbar) | Progress that is known | `progress_bar` |
| [`Loading`](#loading) | Loading for an unknown time | `loading` |
| [`Checklist`](#checklist) | Things to do, such as objectives | `checklist` |
| **[Drawing](#drawing)** | | |
| [`Canvas`](#canvas) | What the game draws itself, such as a minimap | `canvas` |
| [`GlyphCache`](#glyphcache) | Labels drawn every frame | |
| **[Widgets of your own](#widgets-of-your-own)** | What none of these does | `own_widgets` |

Each demo is a small program in `_examples/widget_demos`. From the `_examples` folder:

```
go run ./widget_demos/<folder>
```

`go run ./demo` shows many widgets together. The `text_input_web` demo is for the browser only: serve it with [wasmserve](https://github.com/hajimehoshi/wasmserve) and open the address it prints. The `touch` demo can be served the same way, to try it with a finger on a phone on the same network.

```
go run github.com/hajimehoshi/wasmserve@latest -http=:6262 ./widget_demos/text_input_web
```

## Making a widget

Each widget is made by a `New` function with options, and goes into a container, which lays it out:

```go
button := widget.NewButton(
	widget.ButtonOpts.Text("Play", face, &widget.ButtonTextColor{Idle: color.White}),
	widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { startGame() }),
)
root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
root.AddChild(button)
```

What a widget can't do without, and no theme can give, is an argument of its `New` function, such as a window's contents. The package documentation lists every option.

A widget works as soon as it is made. What the game sets before its first frame, such as a tab book's tab, a list scrolled to an entry or a table's column widths, shows from that frame. Until it joins an interface, it has the look its options give; then the theme fills in the rest.

## What every widget has

`GetWidget()` returns a widget's `Widget`, which has what all of them share: where it is, its events, whether it shows, its tooltips and its context menu. Its options, `widget.Opts`, go in each widget's `WidgetOpts`:

```go
widget.NewButton(widget.ButtonOpts.WidgetOpts(
	widget.Opts.MinSize(120, 0),
	widget.Opts.CursorEnterHandler(func(*widget.CursorEnterEventArgs) { preview() }),
))
```

### Events

`GetWidget()` tells when the pointer enters, moves over, presses, clicks, double clicks, long presses or scrolls on the widget. Each widget adds its own, such as a slider's change.

- **Once a change.** What a widget holds (its state, selection, page, text, color or focus) tells of a change once, whether the player or the game made it. Setting it to what it is tells nothing, and neither does the value it is made with (`InitialTab`, `InitialEntry`, `InitialElement`).
- **Releases.** A release tells only of a press that began on the widget, let go on it or off it (`Inside`). If the widget is hidden or taken out of the interface meanwhile, the press ends as a release off it, and clicks nothing.
- **Double clicks and long presses.** Two clicks close in time and place make a double click, by the interface's `DoubleClick` setting. A long press takes `LongPressDuration`.
- **Drags.** A press that moves past 8 pixels scrolls the view it is in, or swipes a carousel's page or a toast, and then long-presses nothing. A finger's long press keeps the view it is in from scrolling. The interface's `Drag` setting changes the distance.
- **Over another widget.** The pointer over a widget is also over those holding it, for their enter and exit, tooltips and drops. A press goes only to the widgets on the topmost [input layer](input.md#input-layers) under it.

How events reach their handlers is in [Event](event.md).

### Showing, hiding and disabling

| `SetVisibility` | Draws it | Keeps its room |
|---|---|---|
| `VisibilityShow` | Yes | Yes |
| `VisibilityHide` | No | Yes, so what is around it stays put |
| `VisibilityNone` | No | No, as if it weren't there |

A hidden widget, or one in a hidden container, takes no pointer or keys and does no work. Its timers wait, such as a toast's or a carousel's, and what moved by itself stops, such as a list gliding after a drag.

A disabled widget (`Disabled`), or one in a disabled container, shows its disabled look and takes no press, click, long press, keys or focus, and shows no cursor shape. The pointer still hovers it, and the wheel still scrolls its views. Its tooltips show only with `ShowOnDisabled`.

Demos: `visibility`, `cursor`.

### Focus

The widgets the player acts on take the focus, and act on the keys they understand while they hold it. How it moves is in [Ebitenui](ebitenui.md#focus-and-navigation). `TabOrder` places a widget in Tab's order, and `AddFocus` links it to the widget a direction should go to.

### Looks

A widget takes its look from three places, in this order:

1. **Its own options**, such as `ButtonOpts.Image`. They win over everything else, so one widget can look different from the rest.
2. **The theme** (`UI.PrimaryTheme`), for whatever the options leave out. One theme styles every widget the same way.
3. **Defaults**, which a few widgets have for what neither gives: the loading indicator, the carousel and the canvas draw plain white parts. The others need a theme or options, and say what is missing when they are first laid out.

They merge field by field. A widget given one of a button's images, or only its hover text color, takes the others from the theme, and the theme stays as it is. A list given entry colors shows them without the theme's entry images.

A `Theme` has a set of looks for each kind of widget (`ButtonTheme`, `ListTheme` and so on), a default face and a default text color. The built-in ones, and how to make your own, are in [Themes](themes.md).

Backgrounds, borders and button faces are [nine-slices](image.md#nine-slices). Icons are `GraphicImage`s, an image for each state a widget can be in (`Idle`, `Hover`, `Pressed`, `Disabled`). Where a widget draws a small icon itself, an option replaces it with yours: the carousel's arrows and dots, a list's arrows, a loading spinner's dots, the color picker's marker and swatch frames.

In the code, each look is a `Params` struct, such as `ButtonParams`. A widget keeps its own (`definedParams`) and the one it draws with (`computedParams`), which `Validate` computes as the widget joins an interface and as the theme changes. `Validate` panics when a look the widget can't draw without is missing.

## Containers and layouts

### Container and Panel

A `Container` holds widgets and lays them out, on an optional background. A `Panel` is a container on the theme's panel background. Demo: `basic_container`.

### Layouts

A container's layout decides where its widgets go. Each widget can say how it wants to be placed with `widget.Opts.LayoutData`. Demo: `layouts`.

- **`RowLayout`** puts widgets in a row or a column, with spacing between them, each at its preferred size along it. If they need more room than it has, they run past its end. A widget can stretch across the row, be held to a maximum size, or fill the room the others leave, shrinking or growing to it, which a scroll container needs to scroll its content.
- **`GridLayout`** puts widgets in columns and rows. Each column or row can keep its size, stretch, or take a share of the space by weight. One that stretches or has a weight gets no less than its widgets need, as long as there is room for all of them.
- **`AnchorLayout`** pins widgets to a corner, an edge or the middle, optionally stretched and held to a maximum size.
- **`StackedLayout`** stacks widgets on top of each other, all as big as the biggest.

A layout is a `Layouter`: it gives a container's preferred size from its widgets', and places them. `PreferredSize` walks the tree each time it is asked, so nothing is kept that could go stale.

A widget whose size changes calls `GetWidget().RelayoutTree()`, as the library's do by themselves. Its whole tree is laid out before it next draws, once however many asked, and a frame where nothing asks lays out nothing.

## Text and images

### Text

A `Text` shows text in a face and a color, with an optional shadow. Its padding goes around its lines, and its position places them in the room left.

- **Wrapping and cutting.** It wraps at a width, if given one. `TextOpts.Overflow` says what a line too long for its room does: end with "…" ("..." in a face without it), showing whole in a tooltip while hovered; scroll as a marquee to its end and back, waiting while hidden or while the game's window has no focus; or wrap onto more lines, the text growing as tall as they are. Labels and buttons take it too.
- **BBCode.** It can show colored words and links. A color in a tag is written as CSS writes it (`[color=#f80]`, `[color=#ff880088]`). A color or a link goes on over lines until its tag ends it, or the label does. Other tags are shown as written, unless stripped.
- **Links.** The keys and gamepads reach each link, framed while it holds the focus. Enter, Space or a gamepad's Activate follows it, as a click does.
- **Changing it.** `SetLabel` lays a new label out in the frame it is set, even from a handler or after the interface's update. A `Label` set in place after the text updates is laid out the next frame. A label rebuilt every frame, such as a clock, can be built in a byte buffer the game keeps and set with `SetLabelBytes`, which makes a new string only when the text changes.
- **Drawing.** With the interface's `TextCache`, texts are drawn from images of themselves, faster for text that rarely changes.

Demos: `text`, `cursor`.

### Label

A `Label` is a text with a second color, for when it is disabled. A check box's label is one. Its links take the focus as a text's do. Demo: `text`.

### Prompt

A `Prompt` shows an input and what it does, as games show over the world: "[F] Pay respects". A cap holds the key's or the gamepad button's name, before a text. It has no background, or one of its look's, for a menu or a hint bar.

- **The device in hand.** Given a key and a button, it shows the one of the device the player last used. `SetText`, `SetKey` and `SetButton` change them, such as when the player rebinds a control.
- **Pressing.** It tells when its input is pressed, or with a hold, once held long enough, a ring filling around the cap meanwhile. A click or a tap on it is its input pressed. With a hold, the mouse or a finger held on it fills the ring.
- **Lining up.** With `RingRoom` in its look, one without a hold keeps the ring's room too, so prompts in a column or a bar line up.

Disabled, it takes nothing and shows in its look's disabled colors. Demo: `prompt`.

### Graphic

A `Graphic` shows an image, a stretchable nine-slice, an animated GIF, or an image for each state (idle, hovered, pressed, disabled). Demos: `graphic_gif`, `button`.

### TextArea

A `TextArea` shows text too long for its place in a scroll pane, wrapped at its width. With `MaxLines` it keeps only its last lines, as a log does, and its scroll modes keep it at the start or the end as the text changes.

Its links take the focus, the view scrolling to show each, and its scrollbars after them. With no link, it takes the focus itself while its text overflows, and the keys scroll it. Demo: `text_area`.

## Buttons and choices

### Button

A `Button` is pressed with the mouse, a finger, Enter or Space, or a gamepad's A button. It shows text, an icon or both, the icon after the text or before it, and can stay pressed as a toggle.

It can call the player's eye, such as to a reward to claim (`ButtonAttention`): a pulsing border, its text turning a color and back, or a band of light sweeping across. It takes its theme's `AttentionColor`, moves at the game's tick rate, and waits while the button is hidden or disabled. Demo: `button`.

### Checkbox

A `Checkbox` is checked or unchecked, with an optional third, greyed state, and an optional label. Demo: `checkbox`.

### RadioGroup

A `RadioGroup` makes a set of buttons or check boxes where only one is chosen at a time. It is a helper, not a widget you place. Demo: `radio_group`.

### Slider

A `Slider` picks a number between a minimum and a maximum, by dragging its handle, with the keys, the wheel, or clicks on its track. A click held pages on until the handle reaches the pointer. It can be horizontal or vertical, and inverted.

It can show marks at chosen values, each with a label or not, under its track or at its side. It can keep to them: dragged, it takes the nearest mark, and its keys, clicks and the wheel move it to the next. Demo: `slider`.

### Knob

A `Knob` picks a number by turning, as a dial does. Dragged up or right it turns up, down or left it turns down, its whole range in 200 pixels. A click alone doesn't turn it. With `KnobDragCircular` it points where the pointer is as it is dragged around it. The wheel, and Left and Right while it holds the focus, turn it a step.

Its indicator points from -135 degrees to 135, with an arc around it filling up to its value. Its face, indicator and arcs come from its theme; without them, it draws its own. Demo: `knob`.

### ColorPicker

A `ColorPicker` picks a color on a wheel of hues with a brightness slider, or on a square with a hue slider, and can offer preset swatches. A press shows the color under it. A drag tells each new color (`Dragging`), and its end tells the color picked, once.

The keys and gamepads reach the wheel or the square, the slider and each swatch. The directions move the marker a step along its row or column, repeating while held, up to the edge, where a gamepad's move the focus on. Enter or A picks a swatch. The part holding the focus is framed in white over black, or by the game's `FocusFrame`. Demo: `color_picker`.

## Typing

### TextInput

A `TextInput` is a line of text the player types. It has selecting with the mouse, Shift and a double click, a placeholder, checking what is typed, hidden text for passwords, and the platform's input method for languages like Chinese or Japanese.

With `Multiline` it takes several lines, wrapped at its width, in a scroll pane: the wheel, a finger, a scrollbar while they overflow, and the caret as it moves scroll it. `CursorPosition` and `SetCursorPosition` read and place the caret, and `Select` selects part of the text. Demo: `text_input`.

### SearchBar

A `SearchBar` is a field to search with: a magnifier, the text, and a button to clear it. It tells the search once the player pauses typing, so a list or a table filters once a search. Back clears it.

It matches a text that holds the search, in any case. Toggles after the text, "Aa" and ".*", have it match the case or read it as a regular expression. `Matches` tells whether a text matches, so a filter is one call. Demo: `table`.

### OnScreenKeyboard

An `OnScreenKeyboard` is a keyboard of buttons, for typing with a gamepad on a platform without a keyboard of its own. The interface opens it for a focused text input (`UI.OnScreenKeyboard`). Demo: `focus`.

## Lists and choosers

### List

A `List` shows entries to choose from in a scroll pane. It keeps widgets only for the rows in view, so it handles thousands of entries. An entry can be text, a row of any widget, all the same height, or a widget of its own height.

- **Filtering.** `SetFilter` shows only the entries it keeps, as a search does.
- **Keys and gamepads.** They move through a list of text or rows as one stop, choosing its entries. With a widget for each entry (`EntryWidgetFunc`), they go through the widgets in the entries one by one, the list scrolling to each. `FocusedEntry` tells the game the entry the keys are on.
- **Arrows.** With `Arrows`, an arrow above the view and one under it take the vertical scrollbar's place while the entries overflow, which suits a few notices at a time. Each brings the next entry its way to the view's top, and is faded while there is none. The arrows take no focus; the wheel, a drag and the keys scroll as ever. They have the theme's arrow look unless `ArrowImage`, `ArrowColor` and `ArrowHeight` say otherwise, and `ArrowGraphics` puts your icons in their place.
- **Pages.** With `Pages`, the list shows whole entries a page at a time, as many as fit its view, which suits quests or missions. Back and Next go under it with the page's number, "2 / 3", while there is more than one page. The wheel turns a page a notch, and PageUp, PageDown and the tab shoulders turn one while the focus is in the list. The bar has the arrows' look and takes no focus. The page shown stays as entries come and go or the filter changes, or becomes the last one if there are fewer, and the pages split again as the view's size changes. An entry taller than the view has a page of its own.

Demo: `list`.

### Table

A `Table` shows rows of data in columns under a header, as a spreadsheet does, and handles thousands of rows. Each column formats its cells your way, such as numbers in scientific notation or dates.

- **Sorting.** A click on a column's header sorts by it, again the other way, and Shift and a click sorts by one more column. Only a sortable column's header lights up as hovered.
- **Column widths.** Dragging a header's edge resizes its column, and a finger takes the edge from further off than the mouse. The table keeps its width: once its columns are wider, its rows scroll sideways.
- **Choosing.** A click chooses a row, and a double click or a double tap activates it, for the game to open it. `SetSelectedRow` chooses one from code.
- **Cut text.** A header or a cell too long for its column ends with "…", and shows whole in a tooltip while hovered.
- **Filtering and ranks.** A filter, fed by a search bar, shows only the rows it keeps. With a rank column and a highlighted row it is a leaderboard, and `ScrollToRow` opens it on the player's row.

With the keys or a gamepad:

| On | Keys | What they do |
|---|---|---|
| A row | Up, Down | Move through the rows; Up from the first reaches the header |
| A row | Enter or A | Chooses it; again, activates it |
| The header | Left, Right | Choose a column; Down goes back to the rows |
| The header | Enter or A | Sorts by the column |
| The header | Shift+Enter or X | Adds it to the sort |
| The header | Ctrl+Left, Ctrl+Right or the shoulders | Resize it |

`HeaderFocus` and `FocusedRow` tell the game where the keys are, for its hints. Demo: `table`.

### ListComboButton

A `ListComboButton` shows the chosen entry on a button, which opens a list to choose another. The list opens at least as wide as the button, as wide as its entries with `ComboWidthContent`, or at a width you give (`ContentWidth`). While its entries fit, they fill it, with no room kept for the scrollbar.

`SetEntries` gives it new entries. The one selected stays selected if it is among them, else the first is. Down, Up, Enter or a gamepad's A open the list. The directions move through it, and Enter or A chooses and closes it. `FocusedEntry` tells the game the entry the open list's keys are on. Demo: `combo_box`.

### ComboButton and SelectComboButton

A `ComboButton` opens any content under it, at least as wide as the button unless `ContentWidth` says otherwise, in the interface's theme. A click outside closes it, and `SetContentVisible` opens or closes it from the game.

Keys and gamepads reach its button, which Enter or A presses and Down and Up open, and then what the content holds. Back closes it, and the focus goes back to the button.

A `SelectComboButton` shows on its button the entry the game chooses (`SetSelectedEntry`) and tells of the change, for content that offers choices. Demo: `combo_box`.

## Pages and scrolling

### ScrollPane

A `ScrollPane` shows content larger than its place with scrollbars, scrolled up and down and sideways. Use it for a settings page, or any column of controls that may not fit. Lists and text areas scroll in one.

- **What scrolls it.** The scrollbars, the wheel, a finger, a drag, the game, and the focus, which it scrolls into view. `FocusAt` says where in the view the focused widget goes. PageUp and PageDown scroll the pane holding the focused widget a page, and a gamepad's right stick scrolls it as far as it is pushed, with `GamepadFocus`. The interface's `Wheel` setting says how far the wheel and a touchpad scroll it.
- **Its own focus.** With nothing inside that takes the focus, the view takes it while the content overflows, shown by its `Focused` image. The directions scroll it a wheel notch, and at its end a gamepad's move the focus on.
- **As the content changes.** What shows stays in place. Content scrolled to its end stays at its end, as a log does.
- **Its height** can be capped (`MaxHeight`).

Each way's scrollbar has a policy:

| Policy | The scrollbar shows | Its room |
|---|---|---|
| `ScrollbarAuto`, the default | While the content overflows that way | Kept while hidden, so nothing moves |
| `ScrollbarAutoReflow` | While the content overflows that way | Given to the view while hidden: for content whose height doesn't depend on its width, such as a list's rows |
| `ScrollbarAlways` | Always | Kept |
| `ScrollbarNever` | Never; the content still scrolls that way | None |

Demo: `scroll_container`.

### ScrollContainer

A `ScrollContainer` is the view a scroll pane scrolls, without scrollbars: content larger than its place, clipped to it. It is scrolled by `ScrollTop` and `ScrollLeft`, `ScrollBy`, a finger, the mouse with `DragToScroll`, and the keys while it holds the focus.

Its `Mask` shapes what of the content shows. A mask of one opaque color lets everything through, so the content is drawn straight onto the screen, clipped. Any other, such as one with round corners, goes through two images the view's size (see [Image](image.md#clipping-and-masks)). Demo: `scroll_container`.

### FlipBook

A `FlipBook` shows one page of several at a time; the game switches between them. Demo: `flip_book`.

### TabBook

A `TabBook` shows pages, each a `TabBookTab`, behind a row of tabs or a column beside them (`TabPosition`). A row wider than the tab book scrolls between two arrows, by them, by the wheel, and to the tab shown or focused.

While it holds the focus, a gamepad's shoulder buttons, Ctrl+Tab and Ctrl+Shift+Tab, and Ctrl+PageDown and Ctrl+PageUp show the tab after or before, round, past disabled tabs. The focus moves to the new tab's button, or from inside a page to the first widget of the new one. A tab book inside another's page turns first. Demos: `tab_book`, `theming`.

### Carousel

A `Carousel` shows one page at a time, with arrows, dots and swipes to move between them, sliding each new page in. Keys and gamepads reach its arrows, and while one holds the focus, Left and Right turn the pages.

- **By itself.** It can loop, and move on by itself, as a loading screen does. It waits while the game's window is unfocused or an arrow holds the focus, so no page goes by unseen.
- **Steps.** In steps mode, each page opens only once the game marks the steps before it as done, as in a tutorial.

Demo: `carousel`.

## Windows and popups

### Window

A `Window` shows content over the interface. A modal one (`WindowOpts.Modal`) blocks what is under it. A hidden window takes no input. Demo: `window`.

**The title bar** is one of yours, or one `WindowOpts.Title` builds in the theme's `WindowTheme`, with buttons to close the window (`CloseButton`) and to minimize it, collapsing it to its title bar (`MinimizeButton`). `SetTitle` changes its title, cut with "…" where the bar is too narrow.

**Its place and size** come from one of these, always within `MinSize` and `MaxSize`:

| Option | The window |
|---|---|
| `Location` | Goes at a place, in a size |
| `Anchor`, `AnchorAt`, `Centered` | Keeps itself at a place on the screen, such as a corner with a margin, or stretched across it, like the on-screen keyboard. It follows as its size or the screen's changes, never larger than the screen less the margin, and the player can't move it (`Movable`) |
| `Size` | Has this size, wherever it is kept |
| `Dynamic` | Sizes itself to its contents as they change. One the player resizes keeps the size given it, never smaller than its contents |

`PreferredSize` is the size of its title bar and contents together, to place it so they show whole. It is measured once the window is in an interface, or after `ui.ThemeWindow(w)`.

**Moving and resizing.** The player drags it by its title bar (`Draggable`), and resizes it by its right and bottom edges and its corner (`Resizeable`), where `ResizeGrip` shows a grip. A press on an edge reaches nothing under it, though the wheel there still scrolls what is under it.

- While dragged, it tells of each move (`DragEvent`), and a handler may place it anew, such as on a grid.
- Once let go, it tells of a move (`MoveEvent`) or a resize (`ResizeEvent`), only if it moved or changed size.
- By the keys: with the focus inside, the Menu key or button, when no context menu opens, has the directions and the left stick move it, and Ctrl with the directions, or the right stick, resize it. Enter or Activate keep it there, and Back puts it back. Meanwhile the keys reach no widget.

**The focus.** `FocusOnOpen` gives a widget the focus as the window opens. As it closes, the focus goes back to the widget focused before, unless it had left the window. A window opened from it, such as the next of a dialog's questions, gives the focus back there too. A window with nothing inside that takes the focus, but which the player can move, resize or close, takes it itself at its title bar, framed (`WindowParams.FocusFrame`); Enter or Activate there moves it.

**Closing.** Its close button closes it, or by its `CloseMode`, a click anywhere or a click outside it. Back closes it if it holds the focus and the player can close it (`Closable`). `Transition` has it slide or fade in and out.

**The order** is by `DrawLayer`. A click brings a window over the others of its layer, unless `DisableRelayering`, and never over a higher one. Below 0, it draws under the interface's container, and takes only the input the container leaves: where one of the container's widgets acts on the pointer or draws a box, that one takes it.

### Dialog

A `Dialog` is a window asking the player to choose, such as an alert or a yes or no question. It stays in the middle of the screen unless placed with `CenterIn`.

- **`BackChoice`** is the choice Escape or a gamepad's B makes, such as a question's Cancel.
- **`FocusChoice`** is the choice that takes the focus as the dialog opens, so Enter or a gamepad's A makes it. The focus goes back where it was as the dialog closes.
- **`Choice`** returns a choice's button, to label it anew, or to disable it: then neither its button nor Back makes that choice.

Demo: `dialog`.

### Context menus

A context menu opens on a widget (`widget.Opts.ContextMenu`) with a right click, a long press, the context-menu key or a gamepad's Menu button. Opening one closes the one open.

Code opens one too, as a menu bar's buttons do (`ui.OpenContextMenu(w)`): below the widget, with the focus on the menu's first entry, and back where it was as the menu closes. `ui.CloseContextMenu()` closes the one open. Demo: `context_menu`.

### ToolTip

A `ToolTip` shows content for a widget (`widget.Opts.ToolTip`), always within the screen. `NewTextToolTip` makes one of a text, `NewToolTip` one of any content. It shows:

- while the pointer rests on it, after its delay;
- on a long press with a finger;
- while keys or a gamepad have moved the focus onto it or a widget inside it. One that follows the pointer then shows at the middle of the widget's bottom edge, until the focus leaves or the mouse moves.

A click hides it until the pointer leaves the widget. A disabled widget shows none, unless the tooltip tells why it is disabled (`ShowOnDisabled`). Demo: `tooltips`.

### Toast

A `Toast` shows a short message, or any widget such as an icon beside a title, for a few seconds: a game saved, a gamepad plugged in. It can fade in and out, and a new message takes the place of the one showing.

Its time waits while the game's window is unfocused, the toast is hidden, or the focus is in its content, so the player doesn't miss it. The keys and gamepads reach what its content holds.

A dismissible toast (`Dismissible`) goes before its time when the player swipes it sideways, with a finger or the mouse, or presses Back with nothing else taking it. The newest one showing goes first. Demo: `toast`.

### Notifications

`Notifications` shows notices in toasts, one under another: achievements, saves, a friend online. As many show at once as you allow, one unless set (`Limit`), and the rest wait their turn, so none is lost when several come at once. Each notice's time starts when it shows.

They line up on the side you anchor them to, so a wider notice moves none of the others. They take the toast's options: dismissible notices are swiped away or taken by Back, the newest first, and a waiting one shows in their place. Demo: `toast`.

### DragAndDrop

`DragAndDrop` lets the player drag something from one widget (`widget.Opts.EnableDragAndDrop`) and drop it on another (`Dropped`), which may refuse it (`CanDrop`).

- **Where it drops.** On the topmost widget under the pointer that takes it, and of widgets holding one another, on the innermost. Over a modal window, only on it and the windows over it.
- **By a finger**, once held for the widget's long press, so a swipe over it still scrolls.
- **By the keys and gamepads.** Activate picks up the focused source or, when it activates nothing, the source holding the focused widget (`StartDragByKeys`). The directions, together for a diagonal, take the drag to the nearest target that way that takes it, and Activate or Enter drops it there. A source with nothing inside that takes the focus is a focus stop itself, framed (`DragAndDropOpts.FocusFrame`), where Enter picks it up too.
- **Back** puts any drag back, and does nothing else.

A drag closes the open context menu, unless it began inside it. Demo: `drag_and_drop`.

## Progress

### ProgressBar

A `ProgressBar` shows progress that is known, such as a download's percentage. It can show:

- **a label** over it: its percentage, a count such as 3/5, or text of your own, centered or placed by text options, such as at its end (`LabelOpts`);
- **marks** along it at its milestones, lit once reached;
- **zones** of its values, each filled in its own color, like a gauge's red end, or the whole bar in the color of the zone its value is in (`FillByZone`), like a health bar red when low;
- **levels**, like an XP bar, showing the progress through the current one.

A label's text is asked for again only as the value changes. Its events tell when its value fills it, empties it, passes a mark either way or reaches another level. Demo: `progress_bar`.

### Loading

`Loading` shows that something is loading for an unknown time: a bar with a sweeping band, or a spinner. It can show tips under it, which wait while the game's window is unfocused. Demo: `loading`.

### Checklist

A `Checklist` shows things to do, each with a mark for its state: pending, done or failed. Use it for tasks, a mission's objectives or a tutorial's steps. The game sets each item's state as it happens, and the player ticks the items that are tickable.

Done items fade and can be struck through. An item can show a count such as "3/5", and a title line the progress in your words. In sequential mode, the current step is highlighted, and the steps after it fade, or stay hidden until it is reached. Demo: `checklist`.

## Drawing

### Canvas

A `Canvas` is a widget your game draws into, such as a minimap or a chart. It is laid out like any widget, what you draw stays inside it, and its events tell where the pointer is.

You draw at the size it is laid out at. Given a size of its own (`CanvasOpts.Size`), you draw on a picture that size instead, an image it keeps from frame to frame and gives back while hidden. `CanvasScale` says how the picture fits its place: as big as fits keeping its shape, stretched to fill it, by whole numbers for crisp pixel art, or not at all. `ToPicture` finds where a point of the screen is on it. Demo: `canvas`.

### GlyphCache

A `GlyphCache` draws and measures text as `text.Draw` and `text.Measure` do, from glyphs laid out the first time each text is drawn. So labels drawn every frame, on a canvas or the screen, are not shaped again and allocate nothing.

## Widgets of your own

A widget made outside the library is as good as one of its own. The `own_widgets` demo has one of each kind.

**Made of widgets**: embed a `*widget.Container`, or another widget, in a type of yours. It is a widget at once, laid out, drawn, themed and focused as its container is. It is the way to give a game's settings row or inventory slot one constructor instead of the same options again and again.

**Drawn by itself**: a type with a `Widget` of its own and these methods.

| Method | What it does |
|---|---|
| `GetWidget` | Returns its `Widget`, always the same |
| `PreferredSize` | Its size, no less than its `Widget`'s `MinWidth` and `MinHeight`; when it changes, call `RelayoutTree` |
| `SetLocation` | Sets `GetWidget().Rect`; if that changed, a widget with children lays them out again before it draws |
| `Validate` | Takes its look from its options and `GetWidget().GetTheme()`, which may be nil |
| `Render` | Calls `GetWidget().Render`, then draws in `Rect` |
| `Update` | Calls `GetWidget().Update`, which fires its events; without it, no clicks and no tooltips |

What else it may need:

- **The input**: `GetWidget().Input()`, the pointer, the keys and the fingers as its interface saw them this frame (see [Input](input.md)). It reads it in `Update`.
- **The focus**: it implements `Focuser`. A widget offers itself, or those it holds, in `GetFocusers`.
- **Widgets inside it**: they go in a container it embeds or holds, which puts them in its tree, so they read the same interface. To place them itself, it implements `ChildPlacer`.
- **The pointer above others**: it adds an input layer in `SetupInputLayer(layers *input.Layers)`, with `layers.Add`.
- **Events**: an `event.Event[T]` field, fired into `GetWidget().Queue()` (see [Event](event.md)).

It keeps what the library's widgets keep, which `contract_test.go` checks for each of them:

- its methods can be called before the first frame;
- disabled or hidden, it takes no input;
- it tells of a change once;
- it prefers no less than its `MinWidth` and `MinHeight`;
- once settled, it asks for no layout.

## Files

Each widget and each layout has a file of its name; the larger ones have more, such as `textinput_multiline.go` and `window_title.go`. The rest is shared:

| File | Contents |
|---|---|
| `widget.go` | `Widget`, its options and events; what widgets implement (`Renderer`, `Updater`, `Focuser`, …) |
| `layout.go`, `place.go` | `Layouter`, `Insets`; `ChildPlacer`, laying out without drawing |
| `theme.go`, `params.go` | `Theme`; how a widget's own look goes over it |
| `ui_state.go` | What the widgets of one UI share (see [Architecture](architecture.md#what-a-ui-owns)) |
| `actions.go` | The actions of an update: a direction, Activate, Back |
| `repeat.go`, `double_click.go`, `wheel_settings.go`, `drag_settings.go` | The settings of a UI its widgets follow |
| `buffers.go` | Giving back the images a widget draws through as it stops showing |
| `text_cache.go`, `text_pages.go` | Texts kept as images, on the pages they share |
| `focus_stop.go`, `hover.go`, `scroll_rest.go`, `updates.go` | A widget that takes the focus itself; the pointer's hover; what is left of a scroll; durations in updates |
| `arc.go`, `arrow.go`, `caret.go`, `colors.go`, `hex_color.go` | Small things drawn, and colors |
