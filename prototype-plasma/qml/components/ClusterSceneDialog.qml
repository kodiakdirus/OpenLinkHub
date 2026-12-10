import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Dialog {
    id: dialog
    objectName: "clusterSceneDialog"
    required property var shell
    parent: Overlay.overlay
    anchors.centerIn: parent
    width: Math.min(700, parent.width - 48)
    height: Math.min(600, parent.height - 48)
    title: "RGB Cluster"
    padding: 18
    modal: true
    closePolicy: shell.backendClient.clusterScene.busy ? Popup.NoAutoClose : Popup.CloseOnEscape
    onOpened: shell.backendClient.clusterScene.refresh()
    contentItem: ScrollView {
        id: sceneScroll
        contentWidth: availableWidth
        ColumnLayout {
            width: sceneScroll.availableWidth
            ClusterSceneControls { shell: dialog.shell }
            Button {
                objectName: "clusterSceneMembers"
                text: "Edit members…"
                enabled: !dialog.shell.backendClient.commandBusy
                onClicked: members.openEditor()
            }
            Label {
                text: "Closing this panel keeps your draft until you apply, revert, or exit the app."
                color: dialog.shell.mutedText
                Layout.fillWidth: true
                wrapMode: Text.WordWrap
            }
        }
    }
    footer: DialogButtonBox {
        Button {
            text: "Close"
            enabled: !dialog.shell.backendClient.clusterScene.busy
            DialogButtonBox.buttonRole: DialogButtonBox.RejectRole
        }
        onRejected: dialog.close()
    }
    LightingClusterMembersDialog {
        id: members
        objectName: "globalClusterMembersDialog"
        shell: dialog.shell
        availableDevices: dialog.shell.devices
    }
}
