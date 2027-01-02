import SwiftUI

if CommandLine.arguments.dropFirst().elementsEqual(["--self-test"]) {
    guard selfTest() else { exit(1) }
    print("Desktop self-test passed")
    exit(0)
}

final class Delegate: NSObject, NSApplicationDelegate, NSWindowDelegate {
    let model = Workspace()
    var window: NSWindow!
    private var lastInput = ProcessInfo.processInfo.systemUptime

    func applicationDidFinishLaunching(_ notification: Notification) {
        let menu = NSMenu()
        let appMenu = NSMenu()
        appMenu.addItem(withTitle: "Lock vault", action: #selector(lock), keyEquivalent: "l").target = self
        appMenu.addItem(withTitle: "Quit MemoSatchel", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        menu.addItem(withTitle: "", action: nil, keyEquivalent: "").submenu = appMenu
        let edit = NSMenu(title: "Edit")
        for (name, action, key) in [("Cut","cut:","x"),("Copy","copy:","c"),("Paste","paste:","v"),("Select All","selectAll:","a")] {
            edit.addItem(withTitle: name, action: Selector(action), keyEquivalent: key)
        }
        menu.addItem(withTitle: "", action: nil, keyEquivalent: "").submenu = edit
        NSApp.mainMenu = menu
        window = NSWindow(contentRect: NSRect(x: 0, y: 0, width: 1040, height: 714),
                          styleMask: [.titled, .closable, .miniaturizable, .resizable], backing: .buffered, defer: false)
        window.title = "MemoSatchel"
        window.isRestorable = false
        window.delegate = self
        window.isReleasedWhenClosed = false
        window.contentView = NSHostingView(rootView: Root(model: model))
        window.center()
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
        for event in [NSWorkspace.willSleepNotification, NSWorkspace.sessionDidResignActiveNotification,
                      NSWorkspace.screensDidSleepNotification] {
            NSWorkspace.shared.notificationCenter.addObserver(self, selector: #selector(handleLock(_:)), name: event, object: nil)
        }
        _ = NSEvent.addLocalMonitorForEvents(matching: [.leftMouseDown, .keyDown, .scrollWheel]) { [weak self] event in
            self?.lastInput = ProcessInfo.processInfo.systemUptime
            return event
        }
        Timer.scheduledTimer(withTimeInterval: 5, repeats: true) { [weak self] _ in
            guard let self else { return }
            if ProcessInfo.processInfo.systemUptime - self.lastInput >= 300 { self.lock() }
        }
    }

    @objc func handleLock(_ notification: Notification) { lock() }

    @objc func lock() {
        guard model.page != nil || model.remote else { return }
        window.endEditing(for: nil)
        window.undoManager?.removeAllActions()
        model.lock()
    }

    func windowWillMiniaturize(_ notification: Notification) { lock() }
    func applicationWillHide(_ notification: Notification) { lock() }
    func applicationWillTerminate(_ notification: Notification) { lock() }
    func windowWillClose(_ notification: Notification) { lock(); NSApp.terminate(nil) }
}

let application = NSApplication.shared
let delegate = Delegate()
application.delegate = delegate
application.setActivationPolicy(.regular)
application.run()
