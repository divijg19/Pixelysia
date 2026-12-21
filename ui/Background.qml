import QtQuick

// Background resolves an image, video or colour background. Pass a resolved
// URL (for example Qt.resolvedUrl("bg.mp4")) when the source is relative to a
// theme directory. VideoBackground is loaded lazily so image and colour themes
// do not require QtMultimedia.
Item {
    id: root

    property string source: ""
    property string mediaType: ""
    property string onlineSource: ""
    property bool allowOnline: false
    property color fallbackColor: "#000000"
    property int imageFillMode: Image.PreserveAspectCrop

    readonly property string resolvedSource: source !== "" ? source : (allowOnline ? onlineSource : "")
    readonly property string effectiveType: {
        if (mediaType !== "")
            return mediaType
        var s = resolvedSource.toLowerCase()
        if (s.match(/\.(mp4|webm|mov)(\?|$)/))
            return "video"
        if (s.match(/\.(png|jpe?g|webp|gif)(\?|$)/))
            return "image"
        return "color"
    }

    Loader {
        id: loader
        anchors.fill: parent
        source: root.effectiveType === "video" ? "VideoBackground.qml"
              : root.effectiveType === "image" ? "ImageBackground.qml"
              : "ColorBackground.qml"

        onLoaded: {
            if (!item)
                return
            if (item.source !== undefined)
                item.source = Qt.binding(function() { return root.resolvedSource })
            if (root.effectiveType === "image")
                item.fillMode = Qt.binding(function() { return root.imageFillMode })
            if (root.effectiveType === "color")
                item.color = Qt.binding(function() { return root.fallbackColor })
        }
    }
}
