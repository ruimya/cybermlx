import AppKit
import SwiftUI
import Combine

final class TrayWindow: NSPanel {
    override var canBecomeKey: Bool { true }
    init() {
        super.init(contentRect: .zero, styleMask: [.borderless, .nonactivatingPanel], backing: .buffered, defer: false)
        isOpaque = false
        backgroundColor = .clear
        hasShadow = true
        hidesOnDeactivate = false
        isReleasedWhenClosed = false
        level = .popUpMenu
        collectionBehavior = [.transient, .moveToActiveSpace, .fullScreenAuxiliary]
        appearance = NSAppearance(named: .darkAqua)
        animationBehavior = .none
    }

    func host<V: View>(_ view: V, resized: @escaping () -> Void) {
        let host = NSHostingView(rootView: view.onGeometryChange(for: CGSize.self, of: { $0.size }) { [weak self] size in
            guard let self, size.width > 0, size.height > 0 else { return }
            DispatchQueue.main.async {
                if self.frame.size != size && self.isVisible {
                    self.setContentSize(size)
                    resized()
                }
            }
        })
        let size = host.fittingSize
        host.sizingOptions = []
        contentView = host
        setContentSize(size)
    }
}

@MainActor final class AppDelegate: NSObject, NSApplicationDelegate {
    let service: Service
    init(helper: URL = Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/ModelHost")) {
        service = Service(helper: helper)
        super.init()
    }
    let tray = TrayState()
    let panel = TrayWindow()
    let side = TrayWindow()
    let status = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
    private var subscriptions = Set<AnyCancellable>()
    private var outside: Any?
    private var keyboard: Any?
    private var sideOffset: CGFloat = 0

    func applicationDidFinishLaunching(_ notification: Notification) {
        if CommandLine.arguments.contains("--start-api") { service.start() }
        let button = status.button!
        button.target = self
        button.action = #selector(toggle)
        button.imagePosition = .imageOnly
        service.$phase.sink { phase in
            button.image = Self.symbol(phase == .ready)
            button.toolTip = "CyberMLX · " + phase.title
        }.store(in: &subscriptions)
        tray.$flyout.removeDuplicates().receive(on: RunLoop.main).sink { [weak self] page in
            self?.showSide(page)
        }.store(in: &subscriptions)
        keyboard = NSEvent.addLocalMonitorForEvents(matching: [.keyDown]) { [weak self] event in
            guard let self, self.panel.isVisible, event.keyCode == 53 else { return event }
            if self.tray.flyout != nil { self.tray.flyout = nil } else { self.hide() }
            return nil
        }
        NotificationCenter.default.addObserver(self, selector: #selector(hide),
            name: NSApplication.didChangeScreenParametersNotification, object: nil)
    }

    static func symbol(_ running: Bool) -> NSImage {
        let icon = NSImage(size: NSSize(width: 18, height: 18), flipped: true) { _ in
            NSColor.black.setFill()
            for points in [[(17,2),(7,2),(0,9),(7,16),(17,16),(14,13),(8,13),(4,9),(8,5),(14,5)],
                           [(17,7),(10,7),(8,9),(10,11),(17,11),(15,9)]] {
                let path = NSBezierPath()
                for (i,p) in points.enumerated() {
                    let point = NSPoint(x: p.0, y: p.1)
                    if i == 0 { path.move(to: point) } else { path.line(to: point) }
                }
                path.close()
                path.fill()
            }
            if running { NSBezierPath(ovalIn: NSRect(x: 14, y: 6, width: 4, height: 6)).fill() }
            return true
        }
        icon.isTemplate = true
        return icon
    }

    @objc func toggle() {
        if panel.isVisible { hide(); return }
        if !service.busy && service.issue.isEmpty { service.refresh() }
        panel.host(Panel(service: service, tray: tray)) { [weak self] in self?.position() }
        position()
        panel.makeKeyAndOrderFront(nil)
        status.button?.highlight(true)
        outside = NSEvent.addGlobalMonitorForEvents(matching: [.leftMouseDown, .rightMouseDown, .otherMouseDown]) {
            [weak self] _ in self?.hide()
        }
    }

    private func position() {
        guard let bar = status.button?.window, let screen = bar.screen else { return }
        let bounds = screen.visibleFrame.insetBy(dx: 6, dy: 4)
        let x = min(max(bar.frame.midX - panel.frame.width / 2, bounds.minX), bounds.maxX - panel.frame.width)
        let top = min(bar.frame.minY - 4, bounds.maxY)
        panel.setFrameTopLeftPoint(NSPoint(x: round(x), y: top))
        if side.isVisible { positionSide() }
    }

    private func positionSide() {
        guard let screen = panel.screen ?? status.button?.window?.screen else { return }
        let bounds = screen.visibleFrame.insetBy(dx: 6, dy: 4)
        let right = panel.frame.maxX + 8
        let left = panel.frame.minX - side.frame.width - 8
        var x = right + side.frame.width <= bounds.maxX ? right : left
        var top = panel.frame.maxY - sideOffset
        if x < bounds.minX {
            x = panel.frame.minX
            top = panel.frame.minY - 8
        }
        side.setFrameTopLeftPoint(NSPoint(x: x, y: max(top, bounds.minY + side.frame.height)))
    }

    private func showSide(_ page: Flyout?) {
        guard panel.isVisible, let page else { side.orderOut(nil); return }
        sideOffset = page == .options ? 0 : max(0, min(panel.frame.height - 48, panel.frame.maxY - NSEvent.mouseLocation.y - 24))
        side.host(Options(service: service, tray: tray, page: page)) { [weak self] in self?.positionSide() }
        positionSide()
        let fade = !NSWorkspace.shared.accessibilityDisplayShouldReduceMotion
        side.alphaValue = fade ? (side.isVisible ? 0.5 : 0) : 1
        side.orderFrontRegardless()
        if fade {
            NSAnimationContext.runAnimationGroup { context in
                context.duration = 0.14
                side.animator().alphaValue = 1
            }
        }
    }

    @objc func hide() {
        if let outside { NSEvent.removeMonitor(outside); self.outside = nil }
        tray.flyout = nil
        side.orderOut(nil)
        panel.orderOut(nil)
        status.button?.highlight(false)
    }

    func applicationShouldTerminate(_ sender: NSApplication) -> NSApplication.TerminateReply {
        hide()
        guard service.busy else { return .terminateNow }
        service.stop { sender.reply(toApplicationShouldTerminate: true) }
        return .terminateLater
    }
}

#if !TRAY_TEST
@main struct CyberMLXApp {
    @MainActor static func main() {
        let app = NSApplication.shared
        app.setActivationPolicy(.accessory)
        let delegate = AppDelegate()
        app.delegate = delegate
        withExtendedLifetime(delegate) { app.run() }
    }
}
#endif
