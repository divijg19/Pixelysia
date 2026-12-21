import QtQuick

Loader {
    id: root
    anchors.fill: parent

    Selection { id: selection }

    function random(arr) {
        return arr[Math.floor(Math.random() * arr.length)]
    }

    // 🎨 Core pixel set (main vibe)
    function pixelCore() {
        return random([
            "themes/pixel-coffee/Main.qml",
            "themes/pixel-cyberpunk/Main.qml",
            "themes/pixel-dusk-city/Main.qml",
            "themes/pixel-emerald/Main.qml",
            "themes/pixel-night-city/Main.qml",
            "themes/pixel-rainyroom/Main.qml",
            "themes/pixel-sakura/Main.qml",
            "themes/pixel-skyscrapers/Main.qml",
            "themes/pixel-waterfall/Main.qml"
        ])
    }

    // 🌙 Alternate pixel set (rare flavor)
    function pixelAlt() {
        return random([
            "themes/pixel-hollowknight/Main.qml",
            "themes/pixel-munchlax/Main.qml"
        ])
    }

    function scenic() {
        return random([
            "themes/winter/Main.qml",
            "themes/dog-samurai/Main.qml",
            "themes/field/Main.qml",
            "themes/girl-coffee/Main.qml",
            "themes/girl-pillow/Main.qml",
            "themes/man-bicycle/Main.qml",
            "themes/women-umbrella/Main.qml"
        ])
    }

    // 🧠 TUI randomizer
    function tui() {
        return random([
            "themes/tui/Amber/Main.qml",
            "themes/tui/Indigo/Main.qml",
            "themes/tui/Emerald/Main.qml",
            "themes/tui/Crimson/Main.qml",
            "themes/tui/Amethyst/Main.qml"
        ])
    }

    property var pool: [
        // 🔴 NieR → 25% (5/20)
        "themes/nier-automata/Main.qml",
        "themes/nier-automata/Main.qml",
        "themes/nier-automata/Main.qml",
        "themes/nier-automata/Main.qml",
        "themes/nier-automata/Main.qml",

        // ⚔️ Sword + Enfield → 25% (5/20)
        "themes/sword/Main.qml",
        "themes/sword/Main.qml",
        "themes/enfield/Main.qml",
        "themes/enfield/Main.qml",
        "themes/enfield/Main.qml",

        // 🌿 Remaining → 40% (8/20)
        pixelCore(), pixelCore(), pixelCore(), pixelCore(),
        "themes/forest/Main.qml",
        "themes/star-rail/Main.qml",
        pixelCore(),
        pixelAlt(),   // 👈 rare pixel variant
        scenic(), scenic(), scenic()

        // 🧠 TUI → 10% (2/20)
        tui(), tui()
    ]

    source: selection.themeId !== "" ? "themes/" + selection.themeId + "/Main.qml" : random(pool)
}
