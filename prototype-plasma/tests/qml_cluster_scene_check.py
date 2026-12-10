"""Exercise the actual Cluster panel against a fake service, without hardware."""
import os
from pathlib import Path
import sys
import tempfile
os.environ.setdefault("QT_QPA_PLATFORM", "offscreen")
ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))
from PyQt6.QtCore import QCoreApplication, QEvent, QMetaObject, QObject, Qt, QUrl, Q_ARG
from PyQt6.QtGui import QGuiApplication
from PyQt6.QtQml import QQmlApplicationEngine
from PyQt6.QtTest import QTest
from backend.controller import BackendController


def invoke(obj, name):
    assert obj is not None, name
    QMetaObject.invokeMethod(obj, name, Qt.ConnectionType.DirectConnection)


app = QGuiApplication([])
app.setQuitOnLastWindowClosed(False)
def wait_for(predicate):
    for _ in range(200):
        app.processEvents()
        if predicate():
            return
        QTest.qWait(10)
    raise AssertionError("Cluster UI did not settle")
with tempfile.TemporaryDirectory() as directory:
    client = BackendController(preferences_path=str(Path(directory) / 'preferences.json'))
    client._mode = 'live'
    client._contract_version = '1.0'
    client._connection_state = 'connected'
    state = {'revision': 1, 'profile': 'nebula', 'brightness': 70,
             'effects': [{'id':'nebula','name':'Nebula'}, {'id':'static','name':'Static'}],
             'members':['hub'], 'operations':['apply-scene'], 'renderer':'running'}
    requests, writes, errors = [], [], []
    def read(path, callback, **kw):
        requests.append(path)
        if path == '/api/v1/lighting/cluster':
            callback({'apiVersion':'1.0','kind':'cluster-scene','revision':state['revision'],'data':dict(state)}, None)
        else:
            callback(None, 'Not part of this fixture')
    client._get_document = read
    client._put_document = lambda path, body, callback, **kw: writes.append((path, body, callback))
    client.refresh = lambda: None
    client.refreshLightingRuntime = lambda: None
    engine = QQmlApplicationEngine()
    engine.warnings.connect(lambda warnings: errors.extend(w.toString() for w in warnings))
    engine.rootContext().setContextProperty('backend', client)
    engine.load(QUrl.fromLocalFile(str(ROOT / 'qml/Main.qml')))
    assert engine.rootObjects(), errors
    root = engine.rootObjects()[0]
    root.setProperty('activeSection', 'lighting')
    QTest.qWait(120)
    button = root.findChild(QObject, 'openClusterSceneAction')
    assert button is not None and button.property('visible'), 'Cluster requires selecting a member'
    invoke(button, 'clicked')
    QTest.qWait(120)
    dialog = root.findChild(QObject, 'clusterSceneDialog')
    wait_for(lambda: dialog.property('opened'))
    assert not writes
    selector = dialog.findChild(QObject, 'clusterEffectSelector')
    slider = dialog.findChild(QObject, 'clusterBrightnessSlider')
    apply = dialog.findChild(QObject, 'clusterSceneApply')
    assert selector.property('currentText') == 'Nebula'
    selector.setProperty('currentIndex', 1)
    QMetaObject.invokeMethod(selector, 'activated', Qt.ConnectionType.DirectConnection, Q_ARG(int, 1))
    slider.setProperty('value', 45)
    invoke(slider, 'moved')
    assert client.clusterScene.dirty and apply.property('enabled')
    client.clusterScene.refresh()
    assert client.clusterScene.profile == 'static' and client.clusterScene.brightness == 45
    invoke(dialog, 'close')
    wait_for(lambda: not dialog.property('visible'))
    root.setProperty('activeSection', 'devices'); QTest.qWait(80)
    root.setProperty('activeSection', 'lighting'); QTest.qWait(80)
    invoke(root.findChild(QObject, 'openClusterSceneAction'), 'clicked'); QTest.qWait(100)
    assert selector.property('currentText') == 'Static'
    state['revision'] = 2
    state['brightness'] = 60
    client.clusterScene.refresh()
    assert client.clusterScene.stale and not apply.property('enabled')
    invoke(dialog.findChild(QObject, 'clusterSceneRevert'), 'clicked')
    assert selector.property('currentText') == 'Nebula' and not client.clusterScene.dirty
    slider.setProperty('value', 40); invoke(slider,'moved')
    invoke(apply, 'clicked')
    assert len(writes) == 1 and writes[0][1]['expectedRevision'] == 2
    assert not apply.property('enabled')
    state.update(revision=3, brightness=40)
    writes[0][2]({'apiVersion':'1.0','kind':'cluster-scene-result','revision':3,
                 'data':{'status':'applied','persistence':'verified','state':dict(state)}},None)
    assert not client.clusterScene.dirty and not client.commandBusy
    if len(sys.argv) > 1:
        QTest.qWait(200)
        assert app.primaryScreen().grabWindow(int(root.winId())).save(sys.argv[1])
    slider.setProperty('value', 35); invoke(slider,'moved')
    invoke(root,'close'); QTest.qWait(100)
    wait_for(lambda: root.findChild(QObject,'clusterExitDialog').property('opened'))
    assert root.property('visible')
    invoke(root.findChild(QObject,'clusterExitDialog'),'reject')
    client.clusterScene.discard()
    assert not errors, errors
    engine.deleteLater()
    QCoreApplication.sendPostedEvents(None,QEvent.Type.DeferredDelete)
    print('Cluster entry, draft persistence, stale rejection, Apply/Revert and close protection passed.')
