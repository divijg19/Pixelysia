import QtQuick
import QtQuick.Window
import "../../ui"

// Minimal Pixelysia theme template. Copy this directory to themes/<id>/,
// adjust theme.conf, and register any binary asset in assets/manifest.json.
Rectangle {
    id: root
    width: Screen.width
    height: Screen.height
    color: theme.color

    ThemeConfig {
        id: theme
        conf: typeof config !== "undefined" ? config : null
    }

    Background {
        anchors.fill: parent
        source: theme.background !== "" ? Qt.resolvedUrl(theme.background) : ""
        mediaType: theme.mediaType
        fallbackColor: theme.color
    }

    LoginController {
        id: login
        sddm: typeof sddm !== "undefined" ? sddm : null
        userModel: typeof userModel !== "undefined" ? userModel : null
        sessionModel: typeof sessionModel !== "undefined" ? sessionModel : null
        keyboard: typeof keyboard !== "undefined" ? keyboard : null
        passwordInput: password
    }

    Column {
        anchors.centerIn: parent
        spacing: 12

        TextInput {
            id: password
            echoMode: TextInput.Password
            font.family: theme.fontFamily
            font.pixelSize: theme.fontSize
            color: theme.accent
            Keys.onReturnPressed: login.login()
            Keys.onEnterPressed: login.login()
        }

        Text {
            text: login.errorMessage
            color: "#ff5555"
            visible: text !== ""
            font.family: theme.fontFamily
        }
    }

    Component.onCompleted: {
        login.enableNumLock()
        password.forceActiveFocus()
    }
}
