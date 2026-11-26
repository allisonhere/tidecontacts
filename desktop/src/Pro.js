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
    flatten(data, operation, "", 0, out)
    return out
}
