import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

ColumnLayout {
    id: controls
    required property var shell
    readonly property var scene: shell.backendClient.clusterScene
    property var effectModel: []
    property string effectSignature: ""
    Layout.fillWidth: true
    spacing: 12

    function reconcile() {
        const effects = scene.state.effects || []
        const signature = JSON.stringify(effects)
        if (signature !== effectSignature) {
            effectSignature = signature
            effectModel = effects
        }
    }
    Component.onCompleted: { reconcile(); if (visible) scene.refresh() }
    onVisibleChanged: if (visible) scene.refresh()
    Connections { target: controls.scene; function onChanged() { controls.reconcile() } }
    Timer { interval: 3000; running: controls.visible && controls.shell.liveMode; repeat: true; onTriggered: controls.scene.refresh() }

    Label {
        text: "Cluster effect"
        color: shell.primaryText
        font.pixelSize: 20
        font.weight: Font.DemiBold
    }
    Label {
        text: (scene.state.members || []).length + " connected members · Renderer " + (scene.state.renderer || "unavailable")
        color: shell.secondaryText
        Layout.fillWidth: true
        wrapMode: Text.WordWrap
    }
    Label {
        visible: scene.available
        text: "Currently reported: " + (scene.state.profile || "Not reported") + " · " + (scene.state.brightness || 0) + "%"
        color: shell.mutedText
        Layout.fillWidth: true
        wrapMode: Text.WordWrap
    }
    Label {
        visible: scene.available && !(scene.state.members || []).length
        text: "Add a supported device using Edit members before applying a scene."
        color: shell.mutedText
        Layout.fillWidth: true
        wrapMode: Text.WordWrap
    }
    Label { text: "Effect"; color: shell.primaryText }
    ComboBox {
        objectName: "clusterEffectSelector"
        Layout.fillWidth: true
        model: controls.effectModel
        textRole: "name"
        valueRole: "id"
        currentIndex: controls.effectModel.findIndex(effect => effect.id === controls.scene.profile)
        enabled: controls.scene.available && !controls.scene.busy
        onActivated: controls.scene.setProfile(currentValue)
        Accessible.name: "Cluster effect"
    }
    Label { text: "Brightness · " + scene.brightness + "%"; color: shell.primaryText }
    Slider {
        objectName: "clusterBrightnessSlider"
        Layout.fillWidth: true
        from: 0; to: 100; stepSize: 1
        value: controls.scene.brightness
        enabled: controls.scene.available && !controls.scene.busy
        onMoved: controls.scene.setBrightness(Math.round(value))
        Accessible.name: "Cluster brightness"
    }
    Label {
        objectName: "clusterSceneFeedback"
        Layout.fillWidth: true
        text: scene.stale ? "Cluster settings changed while you were editing. Your draft is retained. Revert to load the current settings before applying." : scene.message
        color: scene.stale || !scene.available ? shell.warningColor : shell.secondaryText
        wrapMode: Text.WordWrap
    }
    RowLayout {
        Layout.fillWidth: true
        Button {
            text: "Refresh"
            enabled: !controls.scene.busy
            onClicked: controls.scene.refresh()
        }
        Item { Layout.fillWidth: true }
        Button {
            objectName: "clusterSceneRevert"
            text: controls.scene.available ? "Revert" : "Discard draft"
            enabled: controls.scene.dirty && !controls.scene.busy
            onClicked: controls.scene.available ? controls.scene.revert() : controls.scene.discard()
        }
        Button {
            objectName: "clusterSceneApply"
            text: controls.scene.busy ? "Verifying…" : "Apply to cluster"
            icon.name: "dialog-ok-apply"
            enabled: controls.scene.canApply && !controls.shell.backendClient.commandBusy && !controls.shell.backendClient.coolingBusy
            onClicked: controls.scene.apply()
        }
    }
    Label {
        Layout.fillWidth: true
        text: "Effect parameters such as speed, colors and gradients are not editable here yet. Changes above affect the whole Cluster; membership and cooling settings stay separate."
        color: shell.mutedText
        wrapMode: Text.WordWrap
    }
}
