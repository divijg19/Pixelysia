import QtQuick

// LoginController centralises SDDM login state and the workarounds that were
// previously copied into every theme: session selection, keyboard guards,
// password clearing and focus recovery after a failed login.
QtObject {
    id: controller

    property var sddm: null
    property var userModel: null
    property var sessionModel: null
    property var keyboard: null
    property var passwordInput: null

    property string username: ""
    property string password: ""
    property int userIndex: 0
    property int sessionIndex: 0
    property string errorMessage: ""
    property bool loggingIn: false

    readonly property string effectiveUser: username !== "" ? username : ((userModel && userModel.lastUser) ? userModel.lastUser : "")
    readonly property int sessionCount: (sessionModel && sessionModel.rowCount) ? sessionModel.rowCount() : 0

    Component.onCompleted: {
        if (userModel && userModel.lastIndex !== undefined && userModel.lastIndex >= 0)
            userIndex = userModel.lastIndex
        if (sessionModel && sessionModel.lastIndex !== undefined && sessionModel.lastIndex >= 0)
            sessionIndex = sessionModel.lastIndex
    }

    function login() {
        if (!sddm || typeof sddm.login !== "function") {
            errorMessage = "SDDM login API unavailable"
            return false
        }
        if (effectiveUser === "") {
            errorMessage = "No user selected"
            return false
        }
        errorMessage = ""
        loggingIn = true
        sddm.login(effectiveUser, password, sessionIndex)
        return true
    }

    function cycleSession() {
        if (sessionCount <= 0)
            return
        sessionIndex = (sessionIndex + 1) % sessionCount
    }

    function focusPassword() {
        if (passwordInput && typeof passwordInput.forceActiveFocus === "function")
            passwordInput.forceActiveFocus()
    }

    function enableNumLock() {
        if (keyboard && keyboard.numLock !== undefined)
            keyboard.numLock = true
    }

    function handleLoginFailed() {
        loggingIn = false
        password = ""
        errorMessage = "Login failed"
        focusPassword()
    }

    function handleLoginSucceeded() {
        loggingIn = false
        errorMessage = ""
    }

    function handleInformationMessage(message) {
        loggingIn = false
        errorMessage = message
    }

    property Connections sddmConnections: Connections {
        target: controller.sddm
        ignoreUnknownSignals: true
        function onLoginFailed() { controller.handleLoginFailed() }
        function onLoginSucceeded() { controller.handleLoginSucceeded() }
        function onInformationMessage(message) { controller.handleInformationMessage(message) }
    }
}
