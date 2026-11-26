pragma Singleton
import QtQuick

// Light and dark surfaces share one hue family; deskTheme picks the scheme and
// guarantees the accent reaches 4.5:1 on the selected-row surface.
QtObject {
    readonly property bool dark: deskTheme.dark
    readonly property color paper: dark ? "#141a17" : "#fcfaf4"
    readonly property color index: dark ? "#182019" : "#f7f4ea"
    readonly property color rail: dark ? "#101612" : "#efeee2"
    readonly property color ink: dark ? "#e3eadf" : "#29382f"
    readonly property color quiet: dark ? "#9ba99b" : "#556155"
    readonly property color line: dark ? "#2b362d" : "#d8d8c9"
    readonly property color rule: dark ? "#56655a" : "#8b9686"
    readonly property color accent: deskTheme.accent
    readonly property color selected: dark ? "#22302a" : "#e8ede1"
    readonly property color pending: dark ? "#1d261f" : "#f2efe2"
    readonly property color ochre: dark ? "#d9a066" : "#8a4a28"
    readonly property color error: dark ? "#f09a8c" : "#90392d"
    readonly property string serif: "serif"
    readonly property string fixed: fixedFace
}
