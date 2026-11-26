.pragma library

// Turns the Professional read results into display rows. Amounts are exact minor
// units formatted with the currency's own exponent; nothing is summed, converted
// or estimated here, and unknown values are shown as "Not recorded".

var digits = {}
;[[0, "BIF CLP DJF GNF ISK JPY KMF KPW KRW PYG RWF UGX VND VUV XAF XOF XPF"],
  [2, "AED AFN ALL AMD ANG AOA ARS AUD AWG AZN BAM BBD BDT BGN BMD BND BOB BRL BSD BTN BWP BYN BZD CAD CDF CHF CNY COP CRC CUP CVE CZK DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GTQ GYD HKD HNL HTG HUF IDR ILS INR IRR JMD KES KGS KHR KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MYR MZN NAD NGN NIO NOK NPR NZD PAB PEN PGK PHP PKR PLN QAR RON RSD RUB SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STN SVC SYP THB TJS TMT TOP TRY TTD TWD TZS UAH USD UYU UZS VES WST XCD YER ZAR ZMW ZWL"],
  [3, "BHD IQD JOD KWD OMR TND"], [4, "CLF"]].forEach(function (group) {
    group[1].split(" ").forEach(function (code) { digits[code] = group[0] })
})

var columns = {
    "sales-pipelines": ["description", "currency", "template", "archived", "revision"],
    customers: ["kind", "lifecycle", "suggested_lifecycle", "open_opportunities", "won_opportunities", "last_won", "has_profile"],
    products: ["description", "sku", "category", "unit_price_minor", "billing_type", "unit", "active", "archived", "tags"],
    rescue: ["customer", "status", "stage", "days_in_stage", "expected_stage_days", "value_minor", "level", "signals", "last_recorded_interaction", "next_action", "next_action_due", "suggested_review"],
    watchtower: ["kind", "lifecycle", "level", "open_opportunities", "last_recorded_interaction"],
    scenarios: ["description", "horizon", "revision"],
    reports: ["dataset", "group_by", "period", "date_field", "display", "preset", "filter"],
    rules: ["description", "category", "enabled", "archived", "auto_authorized", "policy", "revision", "expires_on", "cooldown_days", "max_executions"],
    runs: ["created_at", "policy", "rule_revision", "record_revision", "sequence"],
    approvals: ["status", "code", "expires_at", "snoozed_until", "updated_at", "attempts"],
    playbooks: ["description", "category", "entities", "bundled", "revision"],
    schedules: ["paused", "missed_policy", "catch_up_limit", "next_at", "pending_at", "rule_revision", "revision"]
}

var uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

function isObject(v) { return v !== null && typeof v === "object" && !Array.isArray(v) }
function text(v) { return typeof v === "string" ? v : "" }
function present(v) {
    return v !== undefined && v !== null && v !== "" && (!Array.isArray(v) || v.length > 0)
        && (typeof v !== "object" || Array.isArray(v) || Object.keys(v).length > 0)
}
function primitive(v) { return v === null || ["string", "number", "boolean"].indexOf(typeof v) >= 0 }

function label(key) {
    var special = { booked_mrr_minor: "Booked monthly recurring rate", booked_arr_minor: "Booked annual recurring rate",
                    mrr_minor: "Monthly recurring rate", arr_minor: "Annual recurring rate",
                    weighted_minor: "Probability-weighted value", net_value_minor: "Net value" }
    if (special[key]) return special[key]
    var name = String(key).replace(/_(?:minor|bp|tenths)$/, "").replace(/([a-z])([A-Z])/g, "$1 $2").replace(/[_-]/g, " ")
    return name.charAt(0).toUpperCase() + name.slice(1)
}

function money(value, currency) {
    var exact = typeof value === "string" && /^-?\d+$/.test(value) ? value : (typeof value === "number" && Math.abs(value) <= 9007199254740991 && Math.floor(value) === value ? String(value) : "")
    if (!exact) return value === null || value === undefined ? "Not recorded" : "Exact amount unavailable"
    var exp = digits[currency]
    if (exp === undefined) return exact + (currency ? " " + currency : "") + " minor units"
    var negative = exact.charAt(0) === "-"
    var body = negative ? exact.slice(1) : exact
    while (body.length < exp + 1) body = "0" + body
    var whole = (exp ? body.slice(0, -exp) : body).replace(/\B(?=(\d{3})+(?!\d))/g, ",")
    return currency + " " + (negative ? "\u2212" : "") + whole + (exp ? "." + body.slice(-exp) : "")
}
function decimal(value, currency) {
    return typeof value === "string" && /^-?\d+(?:\.\d+)?$/.test(value) ? (currency + " " + value).trim() : "Not recorded"
}
function pct(value, unit) { return typeof value === "number" ? (value / 100) + (unit || "%") : "Not available" }

function scalar(value, key, currency) {
    if (/_minor$/.test(key)) return money(value, currency)
    if (/_bp$/.test(key)) return pct(value)
    if (value === null || value === undefined) return "Not recorded"
    if (typeof value === "boolean") return value ? "Yes" : "No"
    if (typeof value === "number") {
        if (Math.floor(value) !== value || Math.abs(value) > 9007199254740991) return "Exact value unavailable"
        if (/_tenths$/.test(key)) return String(value / 10)
        if (key === "elapsed_ms") return value + " ms"
        return String(value)
    }
    return String(value).replace(/^0001-01-01T00:00:00Z$/, "Not recorded")
}

function delta(d) {
    if (!d.available) return text(d.reason) || "Comparison unavailable"
    if (d.kind === "points") return pct(d.delta, " percentage points")
    if (d.kind === "days" && typeof d.delta === "number") return (d.delta / 10) + " days"
    if (d.kind === "count") return scalar(d.delta, "", "")
    return pct(d.change_bp)
}
function isDelta(v) { return isObject(v) && Object.prototype.hasOwnProperty.call(v, "available") }

function identity(r, operation) {
    var target = isObject(r.target) ? r.target : {}
    var definition = isObject(r.definition) ? r.definition : {}
    return text(r.title) || text(r.Title) || text(r.name) || text(r.rule_name) || text(target.name) || text(r.CustomerName) || text(r.currency)
        || (operation === "approvals" && text(definition.kind) ? label(definition.kind) : "") || text(r.id) || text(r.ID) || "Untitled record"
}
function recordId(r) {
    var id = text(r.id) || text(r.ID)
    return id.charAt(0) === "-" || id === "." || id === ".." ? "" : id
}

function fact(out, depth, name, value) { out.push({ kind: "fact", depth: depth, label: name, value: value }) }

function scalarList(list) {
    // Lists of bare record identifiers are not readable; show how many records they name.
    if (list.length > 0 && list.every(function (v) { return typeof v === "string" && uuid.test(v) }))
        return list.length + (list.length === 1 ? " record" : " records")
    return list.filter(function (v) { return typeof v === "string" || typeof v === "number" }).join(", ")
}

// Every object becomes a heading with its facts below it; amounts use the nearest currency.
function flatten(value, key, currency, depth, out) {
    if (Array.isArray(value)) {
        if (value.every(primitive)) { fact(out, depth, label(key), scalarList(value)); return }
        value.forEach(function (item, index) {
            if (!isObject(item)) return
            out.push({ kind: "section", depth: depth, text: identity(item, "") === "Untitled record" ? label(key) + " " + (index + 1) : identity(item, "") })
            flatten(item, key, currency, depth + 1, out)
        })
        return
    }
    if (!isObject(value)) return
    var cur = text(value.currency) || currency
    Object.keys(value).forEach(function (k) {
        var v = value[k]
        if (!present(v)) return
        if (k === "id" || k === "ID" || (typeof v === "string" && uuid.test(v))) return
        if (isDelta(v)) { fact(out, depth, label(k), delta(v)); return }
        if (primitive(v)) {
            if (k === "currency" && depth > 0) return
            fact(out, depth, label(k), scalar(v, k, cur))
        } else if (Array.isArray(v) && v.every(primitive)) {
            fact(out, depth, label(k), scalarList(v))
        } else if (/_minor$/.test(k) && isObject(v)) {
            // Amounts keyed by currency code, never added together.
            out.push({ kind: "section", depth: depth, text: label(k) })
            Object.keys(v).forEach(function (code) { fact(out, depth + 1, code, money(v[code], code)) })
        } else {
            out.push({ kind: "section", depth: depth, text: label(k) })
            flatten(v, k, cur, depth + 1, out)
        }
    })
}

function opportunityFacts(r, out) {
    var c = text(r.currency)
    var pipeline = isObject(r.pipeline) ? text(r.pipeline.name) : ""
    var stage = isObject(r.stage) ? text(r.stage.name) : ""
    fact(out, 1, "Status", label(text(r.status)) || "Not recorded")
    fact(out, 1, "Pipeline / stage", (pipeline || "Unknown pipeline") + " / " + (stage || "Unknown stage"))
    fact(out, 1, "Estimated deal value", present(r.amount) ? decimal(r.amount, c) : money(r.amount_minor, c))
    if (present(r.final_amount_minor)) fact(out, 1, "Value at closing", money(r.final_amount_minor, c))
    if (present(r.expected_close)) fact(out, 1, "Expected close", text(r.expected_close))
    if (present(r.actual_close)) fact(out, 1, "Actual close", text(r.actual_close))
    if (isObject(r.organization) && text(r.organization.name)) fact(out, 1, "Organization", r.organization.name)
    if (isObject(r.primary_contact) && text(r.primary_contact.name)) fact(out, 1, "Primary contact", r.primary_contact.name)
    if (present(r.next_action)) fact(out, 1, "Next action", (text(r.next_action) + " " + text(r.next_action_due)).trim())
}

// ---- Curated layouts -------------------------------------------------------
// Extra row kinds: edition (period header), currency (heading), metrics (tiles), table, note.

function counted(group) {
    var n = isObject(group) && typeof group.count === "number" ? group.count : 0
    var unknown = isObject(group) && typeof group.unknown_value_count === "number" ? group.unknown_value_count : 0
    return n + (n === 1 ? " deal" : " deals") + " \u00b7 " + unknown + " without a known value"
}

// A comparison is shown only when the service says one exists; otherwise its stated reason is shown.
function change(d) {
    if (!isObject(d)) return ""
    if (!d.available) return text(d.reason) || "Comparison unavailable"
    var sign = function (n) { return n > 0 ? "+" : "" }
    if (d.kind === "points" && typeof d.delta === "number") return sign(d.delta) + (d.delta / 100) + " percentage points vs previous period"
    if (d.kind === "days" && typeof d.delta === "number") return sign(d.delta) + (d.delta / 10) + " days vs previous period"
    if (typeof d.change_bp === "number") return sign(d.change_bp) + (d.change_bp / 100) + "% vs previous period"
    return "Comparison unavailable"
}

function tile(name, value, sub) { return { label: name, value: value, sub: sub || "" } }

function pulseRows(data) {
    var out = []
    var period = isObject(data.period) ? data.period : {}
    var compared = isObject(data.compared_with) ? data.compared_with : {}
    out.push({ kind: "edition", eyebrow: "PERIOD EDITION", text: text(period.label) || "Performance overview",
               range: text(period.from) + " to " + text(period.to) + (text(compared.from) ? " \u00b7 Previous: " + text(compared.from) + " to " + text(compared.to) : ""),
               extra: present(data.earliest_record) ? "Earliest record " + text(data.earliest_record) : "" })
    data.currencies.forEach(function (g) {
        if (!isObject(g)) return
        var c = text(g.currency)
        var ch = isObject(g.changes) ? g.changes : {}
        out.push({ kind: "currency", text: c || "Currency unavailable" })
        var cycle = g.average_cycle_days_tenths
        out.push({ kind: "metrics", items: [
            tile("Active pipeline", money(isObject(g.active) ? g.active.total_minor : null, c), counted(g.active) + (ch.active ? "\n" + change(ch.active) : "")),
            tile("Weighted open pipeline", scalar(g.weighted_minor, "weighted_minor", c), ch.weighted ? change(ch.weighted) : ""),
            tile("Booked sales in period", money(isObject(g.booked) ? g.booked.total_minor : null, c), counted(g.booked) + (ch.booked ? "\n" + change(ch.booked) : "")),
            tile("Lost deal value in period", money(isObject(g.lost) ? g.lost.total_minor : null, c), counted(g.lost) + (ch.lost ? "\n" + change(ch.lost) : "")),
            tile("Win rate", scalar(g.win_rate_bp, "win_rate_bp", c), ch.win_rate ? change(ch.win_rate) : ""),
            tile("Average booked deal", scalar(g.average_deal_minor, "average_deal_minor", c), ch.average_deal ? change(ch.average_deal) : ""),
            tile("Average sales cycle", typeof cycle === "number" ? (cycle / 10) + " days" : "Not available", ch.cycle ? change(ch.cycle) : ""),
            tile("Next 30 days (expected)", money(isObject(g.expected_next_30_days) ? g.expected_next_30_days.total_minor : null, c), counted(g.expected_next_30_days)),
            tile("Overdue close (expected)", money(isObject(g.expected_overdue) ? g.expected_overdue.total_minor : null, c), counted(g.expected_overdue)),
            tile("Booked monthly recurring rate", scalar(g.booked_mrr_minor, "booked_mrr_minor", c), ""),
            tile("Booked annual recurring rate", scalar(g.booked_arr_minor, "booked_arr_minor", c), ""),
            tile("Recurring contracts", present(g.recurring_contracts) ? String(g.recurring_contracts) : "0", "Unknown probability: " + (typeof g.unknown_probability_count === "number" ? g.unknown_probability_count : 0))
        ] })
    })
    return out
}

function bucketTable(buckets, c, firstColumn, byStage) {
    var max = 0
    buckets.forEach(function (b) { if (typeof b.total_minor === "number" && b.total_minor > max) max = b.total_minor })
    return {
        kind: "table", columns: [firstColumn, "Deals", "Open value", "Weighted", "Unknown value"],
        rows: buckets.map(function (b) {
            return { cells: [byStage ? (text(b.pipeline) + " / " + text(b.stage)) : (text(b.period) || "Undated"), scalar(b.count, "", ""), money(b.total_minor, c), money(b.weighted_minor, c), scalar(b.unknown_value, "", "")],
                     bar: max > 0 && typeof b.total_minor === "number" ? Math.max(0, b.total_minor) / max : 0 }
        })
    }
}

function forecastRows(data) {
    var out = []
    var head = [["As of", data.as_of], ["Closed from", data.closed_from], ["Closed to", data.closed_to]].filter(function (p) { return present(p[1]) })
    out.push({ kind: "edition", eyebrow: "OPEN PIPELINE NOW, CLOSED DEALS BY PERIOD", text: "", range: head.map(function (p) { return p[0] + " " + text(p[1]) }).join(" \u00b7 "), extra: "" })
    data.currencies.forEach(function (g) {
        if (!isObject(g)) return
        var c = text(g.currency)
        out.push({ kind: "currency", text: c || "Currency unavailable" })
        var pipeline = function (name, grp) {
            if (!isObject(grp)) return
            out.push({ kind: "section", depth: 0, text: name })
            out.push({ kind: "metrics", items: [
                tile("Open value", money(grp.total_minor, c), ""),
                tile("Probability-weighted", money(grp.weighted_minor, c), ""),
                tile("Deals", scalar(grp.count, "", ""), "Unknown value: " + scalar(grp.unknown_value_count, "", "") + " \u00b7 unknown probability: " + scalar(grp.unknown_probability_count, "", ""))
            ] })
        }
        pipeline("Active pipeline", g.active)
        pipeline("On-hold pipeline", g.on_hold)
        if (isObject(g.closed_won)) {
            out.push({ kind: "section", depth: 0, text: "Closed won in period" })
            out.push({ kind: "metrics", items: [
                tile("Value at closing", money(g.closed_won.value_minor, c), ""), tile("Deals", scalar(g.closed_won.count, "", ""), "Unknown value: " + scalar(g.closed_won.unknown_value_count, "", "")),
                tile("Average deal", money(g.closed_won.average_value_minor, c), ""),
                tile("Average days to close", typeof g.closed_won.average_days_to_close_tenths === "number" ? String(g.closed_won.average_days_to_close_tenths / 10) : "Not available", "")] })
        }
        if (isObject(g.closed_lost)) {
            out.push({ kind: "section", depth: 0, text: "Closed lost in period" })
            out.push({ kind: "metrics", items: [tile("Value at closing", money(g.closed_lost.value_minor, c), ""), tile("Deals", scalar(g.closed_lost.count, "", ""), "Unknown value: " + scalar(g.closed_lost.unknown_value_count, "", ""))] })
        }
        ;[["Pipeline recurring rates", g.pipeline_recurring], ["Booked recurring rates (won)", g.booked_recurring_won]].forEach(function (p) {
            if (!isObject(p[1])) return
            out.push({ kind: "section", depth: 0, text: p[0] })
            out.push({ kind: "metrics", items: [tile("Monthly recurring", money(p[1].mrr_minor, c), ""), tile("Annual recurring", money(p[1].arr_minor, c), ""),
                                                 tile("One-time", money(p[1].one_time_minor, c), ""), tile("Deals", scalar(p[1].count, "", ""), "")] })
        })
        ;[["Expected close by month", g.expected_by_month, "Month", false], ["Expected close by quarter", g.expected_by_quarter, "Quarter", false], ["Active pipeline by stage", g.by_stage, "Pipeline / stage", true]].forEach(function (p) {
            if (!Array.isArray(p[1]) || p[1].length === 0) return
            out.push({ kind: "section", depth: 0, text: p[0] })
            out.push(bucketTable(p[1], c, p[2], p[3]))
        })
        ;[["Expected close overdue", g.expected_overdue], ["Expected close undated", g.expected_undated]].forEach(function (p) {
            if (!isObject(p[1])) return
            out.push({ kind: "section", depth: 0, text: p[0] })
            out.push({ kind: "metrics", items: [tile("Open value", money(p[1].total_minor, c), ""), tile("Probability-weighted", money(p[1].weighted_minor, c), ""),
                                                 tile("Deals", scalar(p[1].count, "", ""), "Unknown value: " + scalar(p[1].unknown_value, "", ""))] })
        })
    })
    if (Array.isArray(data.notes) && data.notes.length > 0) {
        out.push({ kind: "section", depth: 0, text: "How these figures are calculated" })
        data.notes.forEach(function (n) { out.push({ kind: "note", text: text(n) }) })
    }
    return out
}

// rows(operation, data, canOpen) -> [{kind: title|section|fact, ...}]
function rows(operation, data, canOpen, detail) {
    var out = []
    // The model arrives as a QVariant wrapper; a JSON round trip gives plain arrays and objects.
    if (data !== undefined && data !== null) data = JSON.parse(JSON.stringify(data))
    if (!present(data)) return out
    if (Array.isArray(data) && !detail) {
        data.forEach(function (item) {
            if (!isObject(item)) return
            out.push({ kind: "title", depth: 0, text: identity(item, operation), openId: canOpen ? recordId(item) : "" })
            if (operation === "opportunities") {
                opportunityFacts(item, out)
                return
            }
            var keys = columns[operation]
            if (keys) {
                var c = text(item.currency)
                keys.forEach(function (k) {
                    var v = item[k]
                    if (!present(v)) return
                    fact(out, 1, label(k), Array.isArray(v) ? scalarList(v) : scalar(v, k, c))
                })
                if (operation === "sales-pipelines" && Array.isArray(item.stages)) fact(out, 1, "Stages", String(item.stages.length))
            } else {
                var sub = []
                flatten(item, "", "", 1, sub)
                out = out.concat(sub)
            }
        })
        return out
    }
    if (!detail && isObject(data) && Array.isArray(data.currencies) && data.currencies.length > 0) {
        if (operation === "pulse") return pulseRows(data)
        if (operation === "forecast") return forecastRows(data)
    }
    flatten(data, operation, "", 0, out)
    return out
}
