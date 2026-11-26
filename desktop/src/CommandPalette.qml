import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Tide 1.0

// The `:` palette. Main supplies the commands; only available ones are listed,
// so what appears here is exactly what would work with the keys right now.
Dialog {
    id: palette
    objectName: "commandPalette"
    anchors.centerIn: parent
    width: Math.min(parent.width - 30, 520)
    height: Math.min(parent.height - 30, 460)
    modal: true
    focus: true
    title: qsTr("Commands")

    property var commands: []
    readonly property var shown: commands.filter(entry => entry.enabled && matches(entry.label))

    function matches(label) {
        const words = filter.text.toLowerCase().split(/\s+/).filter(Boolean)
        const text = label.toLowerCase()
        return words.every(word => text.includes(word))
    }
    function begin(list) {
        commands = list
        filter.text = ""
        results.currentIndex = 0
        open()
    }
    function runCurrent() {
        const entry = shown[results.currentIndex]
        if (!entry)
            return
        close()
        Qt.callLater(entry.run)
    }
    function step(delta) {
        if (shown.length > 0)
            results.currentIndex = (results.currentIndex + delta + shown.length) % shown.length
    }

    onOpened: filter.forceActiveFocus(Qt.PopupFocusReason)

    contentItem: ColumnLayout {
        spacing: 8
        TextField {
            id: filter
            objectName: "paletteFilter"
            Layout.fillWidth: true
            placeholderText: qsTr("Type to filter commands")
            Accessible.name: qsTr("Filter commands")
            onTextChanged: results.currentIndex = 0
            onAccepted: palette.runCurrent()
            Keys.onDownPressed: palette.step(1)
            Keys.onUpPressed: palette.step(-1)
            Keys.onPressed: event => {
                if (event.modifiers & Qt.ControlModifier && event.key === Qt.Key_N) { palette.step(1); event.accepted = true }
                else if (event.modifiers & Qt.ControlModifier && event.key === Qt.Key_P) { palette.step(-1); event.accepted = true }
            }
        }
        Label {
            Layout.fillWidth: true
            visible: palette.shown.length === 0
            text: qsTr("No matching commands.")
            color: Ink.quiet
        }
        ListView {
            id: results
            objectName: "paletteResults"
            Layout.fillWidth: true
            Layout.fillHeight: true
            clip: true
            model: palette.shown
            currentIndex: 0
            keyNavigationEnabled: false
            Accessible.role: Accessible.List
            Accessible.name: qsTr("Commands")
            ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded; Accessible.name: qsTr("Commands scroll bar") }
            delegate: DeskButton {
                id: row
                required property int index
                required property var modelData
                width: ListView.view.width
                focusPolicy: Qt.NoFocus
                current: ListView.isCurrentItem
                text: modelData.label
                Accessible.name: modelData.hint ? qsTr("%1, key %2").arg(modelData.label).arg(modelData.hint) : modelData.label
                contentItem: RowLayout {
                    Label {
                        Layout.fillWidth: true
                        text: row.modelData.label
                        color: row.current ? Ink.accent : Ink.ink
                        font.pixelSize: 13
                        font.weight: row.current ? Font.DemiBold : Font.Medium
                        elide: Text.ElideRight
                        textFormat: Text.PlainText
                    }
                    Label {
                        visible: text.length > 0
                        text: row.modelData.hint || ""
                        color: Ink.quiet
                        font.family: Ink.fixed
                        font.pixelSize: 11
                        textFormat: Text.PlainText
                    }
                }
                onClicked: { results.currentIndex = index; palette.runCurrent() }
            }
        }
        Label { text: qsTr("↑ ↓ select    Enter run    Esc close"); color: Ink.quiet; font.pixelSize: 11 }
    }
}
