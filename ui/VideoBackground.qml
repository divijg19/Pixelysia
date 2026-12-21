import QtQuick
import QtMultimedia

Item {
    id: root
    anchors.fill: parent

    property url source: ""

    MediaPlayer {
        id: player
        source: root.source
        autoPlay: true
        loops: MediaPlayer.Infinite
        videoOutput: output
        audioOutput: audio
    }

    AudioOutput {
        id: audio
        muted: true
    }

    VideoOutput {
        id: output
        anchors.fill: parent
        fillMode: VideoOutput.PreserveAspectCrop
    }
}
