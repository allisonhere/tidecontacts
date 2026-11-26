import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Tide 1.0
import "Pro.js" as Pro

// Read-only Professional views. Only operations the service lists for this
// session appear, and nothing here changes a record, an automation or a report.
FocusScope {
    id: view

    property string space: "sales"
    readonly property var catalog: ({
        sales: [
            { id: "opportunities", label: qsTr("Opportunities"), intro: qsTr("Deal values, next actions and recorded stage changes."), detail: qsTr("View deal") },
            { id: "sales-pipelines", label: qsTr("Sales pipelines"), intro: qsTr("Configured stages, requirements and default probabilities."), detail: qsTr("Inspect pipeline") },
            { id: "customers", label: qsTr("Customers"), intro: qsTr("Recorded customer lifecycles and sales relationships.") },
            { id: "products", label: qsTr("Products"), intro: qsTr("Catalog prices and billing terms, not inventory or invoices.") }
        ],
        business: [
            { id: "pulse", label: qsTr("Pulse"), intro: qsTr("Booked sales for the period and the open pipeline now, separately by currency.") },
            { id: "briefing", label: qsTr("Briefing"), intro: qsTr("Today’s recorded commitments and items that warrant attention.") },
            { id: "forecast", label: qsTr("Forecast"), intro: qsTr("Open and probability-weighted deal value, not booked sales or cash.") },
            { id: "rescue", label: qsTr("Rescue"), intro: qsTr("Recorded reasons to review deals. These are not predictions of loss.") },
            { id: "watchtower", label: qsTr("Watchtower"), intro: qsTr("Recorded customer facts, not inferred satisfaction or risk.") },
            { id: "concentration", label: qsTr("Concentration"), intro: qsTr("Shares of booked sales by customer within each currency.") },
            { id: "renewals", label: qsTr("Renewals"), intro: qsTr("Recorded renewal and notice dates, with open values by currency.") },
            { id: "targets", label: qsTr("Targets"), intro: qsTr("Measured progress against recorded goals.") },
            { id: "scenarios", label: qsTr("Scenarios"), intro: qsTr("Saved assumptions. These are not actual sales or changes to deals."), detail: qsTr("View scenario comparison") },
            { id: "replay", label: qsTr("Replay"), intro: qsTr("Compare today with the facts known at the end of a selected day.") },
            { id: "reports", label: qsTr("Reports"), intro: qsTr("Run a saved report against recorded data without changing its definition."), detail: qsTr("Run saved report") }
        ],
        automation: [
            { id: "rules", label: qsTr("Rules"), intro: qsTr("Inspect triggers, conditions and configured actions."), detail: qsTr("Show rule") },
            { id: "runs", label: qsTr("Runs"), intro: qsTr("Recent executions: review the reason, action evidence and recorded outcome."), detail: qsTr("Open trace") },
            { id: "approvals", label: qsTr("Approvals"), intro: qsTr("Recent pending action requests. Decisions are made in the terminal or the browser, not here.") },
            { id: "playbooks", label: qsTr("Playbooks"), intro: qsTr("Inspect saved steps and inputs without starting a playbook."), detail: qsTr("Inspect playbook") },
            { id: "schedules", label: qsTr("Schedules"), intro: qsTr("Inspect timing and next occurrences, without running or changing a schedule."), detail: qsTr("Inspect schedule") }
        ]
    })
    readonly property var periods: ["", "today", "week", "month", "quarter", "year", "last30", "last90", "last_month", "last_quarter", "last_year"]
    readonly property var available: (catalog[space] || []).filter(entry => backend.professional.indexOf(entry.id) >= 0)

    property string op: ""
    property string detailId: ""
    property string detailTitle: ""
    property int offset: 0
    readonly property var tab: available.find(entry => entry.id === op) || null
    readonly property bool paged: detailId === "" && (op === "opportunities" || op === "rules")
    readonly property bool canSearch: detailId === "" && (op === "opportunities" || op === "products")
    readonly property bool canPeriod: ["pulse", "forecast", "concentration"].indexOf(op) >= 0 || (op === "reports" && detailId !== "")
    readonly property bool canCurrency: (["opportunities", "pulse", "briefing", "forecast", "rescue", "watchtower", "concentration", "renewals", "replay"].indexOf(op) >= 0 && detailId === "")
                                        || ((op === "reports" || op === "scenarios") && detailId !== "")
    readonly property bool needsDate: op === "replay"
    // Rows come only from the answer to the operation and record shown, never from an earlier one.
    readonly property var rows: backend.proOperation === op && backend.proId === detailId && !backend.proLoading && backend.proError === ""
        ? Pro.rows(op, backend.proData, Boolean(tab && tab.detail) && detailId === "", detailId !== "") : []

    // Which filters an operation accepts; evaluated from the arguments so it is never stale mid-update.
    function flags(name, detail) {
        return {
            search: !detail && (name === "opportunities" || name === "products"),
            period: ["pulse", "forecast", "concentration"].indexOf(name) >= 0 || (name === "reports" && detail),
            currency: (["opportunities", "pulse", "briefing", "forecast", "rescue", "watchtower", "concentration", "renewals", "replay"].indexOf(name) >= 0 && !detail)
                      || ((name === "reports" || name === "scenarios") && detail),
            date: name === "replay",
            paged: !detail && (name === "opportunities" || name === "rules")
        }
    }
    function reload() {
        const known = available.find(entry => entry.id === op)
        const use = flags(op, detailId !== "")
        if (!known || (use.date && !/^\d{4}-\d{2}-\d{2}$/.test(date.text.trim())))
            return
        backend.proLoad(op, detailId, {
            q: use.search ? query.text : "", period: use.period ? periods[period.currentIndex] : "", currency: use.currency ? currency.text.trim().toUpperCase() : "",
            date: use.date ? date.text.trim() : "", offset: use.paged ? String(offset) : ""
        })
    }
    function choose(id) {
        if (id === op && detailId === "")
            return
        op = id
        detailId = ""
        detailTitle = ""
        offset = 0
        reload()
    }
    function cycleTab(step) {
        if (available.length === 0)
            return
        const at = Math.max(0, available.findIndex(entry => entry.id === op))
        choose(available[(at + step + available.length) % available.length].id)
    }
    function back() { detailId = ""; detailTitle = ""; reload() }
    function open(id, title) { detailId = id; detailTitle = title; reload(); scrollEdge(false) }
    function scrollBy(delta) {
        list.contentY = Math.max(0, Math.min(Math.max(0, list.contentHeight - list.height), list.contentY + delta))
    }
    function scrollEdge(last) { list.contentY = last ? Math.max(0, list.contentHeight - list.height) : 0 }
    function focusSearch() {
        const field = canSearch ? query : canCurrency ? currency : needsDate ? date : null
        if (field)
            field.forceActiveFocus(Qt.ShortcutFocusReason)
    }
    function enter() {
        if (available.length > 0 && !available.some(entry => entry.id === op))
            choose(available[0].id)
        else if (op !== "" && backend.proOperation !== op)
            reload()
    }
    onSpaceChanged: { op = ""; detailId = ""; offset = 0; enter() }
    onAvailableChanged: enter()
    Component.onCompleted: enter()

    Keys.onEscapePressed: event => { if (detailId !== "") { back(); event.accepted = true } }
    Timer { id: debounce; interval: 280; onTriggered: { view.offset = 0; view.reload() } }

    Rectangle { anchors.fill: parent; color: Ink.paper }

    ColumnLayout {
        anchors.fill: parent
        anchors.margins: 22
        spacing: 8

        Label {
            text: qsTr("PROFESSIONAL / %1").arg({ sales: "SALES", business: "BUSINESS", automation: "AUTOMATION" }[view.space] || "")
            color: Ink.accent
            font.family: Ink.fixed
            font.pixelSize: 10
            font.weight: Font.DemiBold
            font.letterSpacing: 0.65
        }
        Flow {
            Layout.fillWidth: true
            spacing: 3
            Repeater {
                model: view.available
                delegate: DeskButton {
                    required property var modelData
                    text: modelData.label
                    current: view.op === modelData.id
                    onClicked: view.choose(modelData.id)
                }
            }
        }
        Label {
            Layout.fillWidth: true
            visible: view.available.length === 0
            wrapMode: Text.Wrap
            color: Ink.quiet
            text: qsTr("No operations in this workspace are available to this session.")
        }
        Label {
            Layout.fillWidth: true
            visible: view.tab !== null
            text: view.detailId !== "" ? view.detailTitle : (view.tab ? view.tab.label : "")
            color: Ink.ink
            font.family: Ink.serif
            font.pixelSize: 30
            elide: Text.ElideRight
            textFormat: Text.PlainText
            Accessible.role: Accessible.Heading
        }
        Label {
            Layout.fillWidth: true
            visible: view.tab !== null
            wrapMode: Text.Wrap
            color: Ink.quiet
            font.pixelSize: 13
            text: view.tab ? view.tab.intro : ""
        }
        RowLayout {
            Layout.fillWidth: true
            visible: view.detailId !== ""
            DeskButton { text: qsTr("‹ Back to %1").arg(view.tab ? view.tab.label : ""); bordered: true; onClicked: view.back() }
        }
        Flow {
            Layout.fillWidth: true
            spacing: 10
            visible: view.canSearch || view.canPeriod || view.canCurrency || view.needsDate
            TextField {
                id: query
                visible: view.canSearch
                width: 220
                placeholderText: qsTr("Search")
                Accessible.name: qsTr("Search")
                onTextEdited: debounce.restart()
            }
            ComboBox {
                id: period
                visible: view.canPeriod
                width: 200
                model: view.periods.map(entry => entry === "" ? qsTr("Default period") : entry === "last30" ? qsTr("Last 30 days") : entry === "last90" ? qsTr("Last 90 days") : Pro.label(entry))
                Accessible.name: qsTr("Period")
                onActivated: debounce.restart()
            }
            TextField {
                id: currency
                visible: view.canCurrency
                width: 180
                maximumLength: 3
                placeholderText: qsTr("All currencies")
                Accessible.name: qsTr("Currency code")
                onTextEdited: debounce.restart()
            }
            TextField {
                id: date
                visible: view.needsDate
                width: 190
                placeholderText: qsTr("Recorded as of YYYY-MM-DD")
                Accessible.name: qsTr("Recorded as of date")
                onTextEdited: debounce.restart()
            }
        }

        Label {
            Layout.fillWidth: true
            visible: backend.proLoading && view.rows.length === 0 && backend.proError === ""
            color: Ink.quiet
            text: qsTr("Loading…")
        }
        Label {
            Layout.fillWidth: true
            visible: view.needsDate && !/^\d{4}-\d{2}-\d{2}$/.test(date.text.trim())
            color: Ink.quiet
            text: qsTr("Choose the date you want to replay.")
        }
        RowLayout {
            Layout.fillWidth: true
            visible: backend.proError !== ""
            Label { Layout.fillWidth: true; wrapMode: Text.Wrap; color: Ink.error; text: backend.proError; textFormat: Text.PlainText }
            DeskButton { text: qsTr("Try again"); bordered: true; onClicked: view.reload() }
        }
        Label {
            Layout.fillWidth: true
            visible: !backend.proLoading && backend.proError === "" && view.rows.length === 0 && view.tab !== null && !(view.needsDate && date.text.trim() === "")
            color: Ink.quiet
            text: qsTr("No records in this view.")
        }

        ListView {
            id: list
            objectName: "proList"
            Layout.fillWidth: true
            Layout.fillHeight: true
            clip: true
            model: backend.proError === "" ? view.rows : []
            boundsBehavior: Flickable.StopAtBounds
            focus: true
            activeFocusOnTab: true
            keyNavigationEnabled: false
            Accessible.role: Accessible.List
            Accessible.name: qsTr("Professional results")
            ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded; Accessible.name: qsTr("Professional results scroll bar") }
            Keys.onDownPressed: view.scrollBy(56)
            Keys.onUpPressed: view.scrollBy(-56)
            delegate: Item {
                id: entry
                required property var modelData
                width: ListView.view.width - 12
                implicitHeight: body.implicitHeight
                height: implicitHeight
                Loader {
                    id: body
                    x: 10
                    width: parent.width - 20
                    sourceComponent: ({ title: titleRow, section: sectionRow, fact: factRow, edition: editionRow, currency: currencyRow,
                                        metrics: metricsRow, table: tableRow, note: noteRow })[entry.modelData.kind] || factRow
                }
                Component {
                    id: titleRow
                    RowLayout {
                        spacing: 10
                        Label {
                            Layout.fillWidth: true
                            Layout.topMargin: 16
                            text: entry.modelData.text
                            color: Ink.ink
                            font.pixelSize: 16
                            font.weight: Font.DemiBold
                            wrapMode: Text.Wrap
                            textFormat: Text.PlainText
                            Accessible.role: Accessible.Heading
                        }
                        DeskButton {
                            Layout.topMargin: 16
                            visible: entry.modelData.openId !== ""
                            text: view.tab && view.tab.detail ? view.tab.detail : qsTr("Open")
                            bordered: true
                            Accessible.name: view.tab && view.tab.detail ? qsTr("%1: %2").arg(view.tab.detail).arg(entry.modelData.text) : qsTr("Open %1").arg(entry.modelData.text)
                            onClicked: view.open(entry.modelData.openId, entry.modelData.text)
                        }
                    }
                }
                Component {
                    id: sectionRow
                    Label {
                        leftPadding: entry.modelData.depth * 14
                        topPadding: 12
                        text: entry.modelData.text
                        color: Ink.accent
                        font.family: Ink.fixed
                        font.pixelSize: 11
                        font.weight: Font.DemiBold
                        font.letterSpacing: 0.5
                        textFormat: Text.PlainText
                        Accessible.role: Accessible.Heading
                    }
                }
                Component {
                    id: factRow
                    RowLayout {
                        spacing: 14
                        Label {
                            Layout.preferredWidth: 230
                            Layout.leftMargin: entry.modelData.depth * 14
                            Layout.alignment: Qt.AlignTop
                            text: entry.modelData.label
                            color: Ink.quiet
                            font.pixelSize: 13
                            wrapMode: Text.Wrap
                            textFormat: Text.PlainText
                        }
                        Label {
                            Layout.fillWidth: true
                            text: entry.modelData.value
                            color: Ink.ink
                            font.pixelSize: 13
                            font.weight: Font.Medium
                            wrapMode: Text.Wrap
                            textFormat: Text.PlainText
                        }
                    }
                }
                Component {
                    id: editionRow
                    ColumnLayout {
                        spacing: 2
                        Label {
                            visible: entry.modelData.eyebrow !== ""
                            Layout.topMargin: 10
                            text: entry.modelData.eyebrow
                            color: Ink.accent
                            font.family: Ink.fixed
                            font.pixelSize: 10
                            font.weight: Font.DemiBold
                            font.letterSpacing: 0.65
                            textFormat: Text.PlainText
                        }
                        Label {
                            visible: entry.modelData.text !== ""
                            Layout.fillWidth: true
                            text: entry.modelData.text
                            color: Ink.ink
                            font.family: Ink.serif
                            font.pixelSize: 26
                            wrapMode: Text.Wrap
                            textFormat: Text.PlainText
                        }
                        Label { Layout.fillWidth: true; text: entry.modelData.range; color: Ink.ink; font.pixelSize: 13; wrapMode: Text.Wrap; textFormat: Text.PlainText }
                        Label { visible: entry.modelData.extra !== ""; Layout.fillWidth: true; text: entry.modelData.extra; color: Ink.quiet; font.pixelSize: 12; textFormat: Text.PlainText }
                    }
                }
                Component {
                    id: currencyRow
                    ColumnLayout {
                        spacing: 4
                        Label {
                            Layout.topMargin: 22
                            text: entry.modelData.text
                            color: Ink.ink
                            font.family: Ink.fixed
                            font.pixelSize: 20
                            font.weight: Font.DemiBold
                            textFormat: Text.PlainText
                            Accessible.role: Accessible.Heading
                        }
                        Rectangle { Layout.fillWidth: true; Layout.preferredHeight: 2; color: Ink.accent }
                    }
                }
                Component {
                    id: metricsRow
                    Flow {
                        id: tiles
                        readonly property int cols: Math.max(1, Math.floor(width / 230))
                        readonly property real cell: Math.floor(width / cols)
                        spacing: 0
                        Repeater {
                            model: entry.modelData.items
                            delegate: Item {
                                id: tileItem
                                required property var modelData
                                width: tiles.cell
                                implicitHeight: tileColumn.implicitHeight + 14
                                height: implicitHeight
                                Rectangle { anchors.top: parent.top; width: parent.width - 14; height: 1; color: Ink.line }
                                ColumnLayout {
                                    id: tileColumn
                                    x: 0
                                    y: 7
                                    width: parent.width - 14
                                    spacing: 1
                                    Label { Layout.fillWidth: true; text: tileItem.modelData.label; color: Ink.quiet; font.family: Ink.fixed; font.pixelSize: 10; wrapMode: Text.Wrap; textFormat: Text.PlainText }
                                    Label { Layout.fillWidth: true; text: tileItem.modelData.value; color: Ink.ink; font.pixelSize: 19; font.weight: Font.DemiBold; wrapMode: Text.Wrap; textFormat: Text.PlainText }
                                    Label { visible: tileItem.modelData.sub !== ""; Layout.fillWidth: true; text: tileItem.modelData.sub; color: Ink.quiet; font.pixelSize: 11; wrapMode: Text.Wrap; textFormat: Text.PlainText }
                                }
                            }
                        }
                    }
                }
                Component {
                    id: tableRow
                    GridLayout {
                        id: grid
                        columns: entry.modelData.columns.length
                        columnSpacing: 12
                        rowSpacing: 4
                        Repeater {
                            model: entry.modelData.columns
                            delegate: Label {
                                required property int index
                                required property string modelData
                                Layout.fillWidth: index === 0
                                Layout.preferredWidth: index === 0 ? 200 : 110
                                horizontalAlignment: index === 0 ? Text.AlignLeft : Text.AlignRight
                                text: modelData
                                color: Ink.quiet
                                font.family: Ink.fixed
                                font.pixelSize: 10
                                textFormat: Text.PlainText
                            }
                        }
                        Repeater {
                            model: entry.modelData.rows.length * entry.modelData.columns.length
                            delegate: ColumnLayout {
                                id: cell
                                required property int index
                                readonly property int row: Math.floor(index / entry.modelData.columns.length)
                                readonly property int col: index % entry.modelData.columns.length
                                Layout.fillWidth: col === 0
                                Layout.alignment: Qt.AlignTop
                                Layout.preferredWidth: col === 0 ? 200 : 110
                                spacing: 1
                                Label {
                                    Layout.fillWidth: true
                                    horizontalAlignment: cell.col === 0 ? Text.AlignLeft : Text.AlignRight
                                    text: entry.modelData.rows[cell.row].cells[cell.col]
                                    color: Ink.ink
                                    font.pixelSize: 13
                                    wrapMode: Text.Wrap
                                    textFormat: Text.PlainText
                                }
                                Rectangle {
                                    visible: cell.col === 2 && entry.modelData.rows[cell.row].bar > 0
                                    Layout.alignment: Qt.AlignRight
                                    Layout.preferredWidth: Math.max(2, entry.modelData.rows[cell.row].bar * 100)
                                    Layout.preferredHeight: 3
                                    color: Ink.accent
                                }
                            }
                        }
                    }
                }
                Component {
                    id: noteRow
                    Label {
                        width: parent ? parent.width : 0
                        text: "\u2022 " + entry.modelData.text
                        color: Ink.quiet
                        font.pixelSize: 12
                        wrapMode: Text.Wrap
                        textFormat: Text.PlainText
                    }
                }
            }
            footer: RowLayout {
                width: list.width - 12
                visible: view.paged && (view.offset > 0 || backend.proMore)
                DeskButton { text: qsTr("Previous page"); enabled: view.offset > 0 && !backend.proLoading; onClicked: { view.offset = Math.max(0, view.offset - 50); view.reload() } }
                Item { Layout.fillWidth: true }
                Label { text: qsTr("Showing from %1").arg(view.offset + 1); color: Ink.quiet; font.pixelSize: 12 }
                Item { Layout.fillWidth: true }
                DeskButton { text: qsTr("Next page"); enabled: backend.proMore && !backend.proLoading; onClicked: { view.offset += 50; view.reload() } }
            }
        }
        Rectangle {
            parent: list
            anchors.fill: parent
            visible: list.activeFocus
            color: "transparent"
            border.width: 2
            border.color: Ink.accent
            z: 5
        }
    }
}
