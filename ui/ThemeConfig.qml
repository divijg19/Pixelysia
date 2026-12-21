import QtQuick

// ThemeConfig wraps SDDM's theme.conf object with defaults. It is a plain
// component, not a singleton, so it can be instantiated in a theme file where
// the `config` context property is available.
QtObject {
    id: theme

    property var conf: null

    function value(key, fallback) {
        if (!conf)
            return fallback
        var v = conf[key]
        if (v === undefined || v === null || v === "")
            return fallback
        return v
    }

    readonly property string background: value("background", "")
    readonly property string mediaType: value("type", "")
    readonly property string fontFamily: value("font", "sans-serif")
    readonly property color color: value("color", "#000000")
    readonly property color accent: value("accent", color)
    readonly property int fontSize: parseInt(value("fontSize", "14"), 10)
}
