import AppKit
import SwiftUI

@main struct TrayTest {
    @MainActor static func main() throws {
        let app = NSApplication.shared
        setbuf(stdout, nil)
        app.setActivationPolicy(.accessory)
        let args = CommandLine.arguments
        let ui = AppDelegate(helper: URL(fileURLWithPath: args[1]))
        app.delegate = ui
        Task { @MainActor in
            try await test(ui, args: args)
            exit(0)
        }
        withExtendedLifetime(ui) { app.run() }
    }
    @MainActor static func test(_ ui: AppDelegate, args: [String]) async throws {
        func settle() async { try? await Task.sleep(for: .milliseconds(300)) }
        await settle()
        ui.toggle()
        await settle()
        print("main", ui.panel.frame)
        precondition(ui.panel.isVisible && ui.panel.frame.width == 320 && ui.panel.frame.height > 170)
        let old = ui.panel.frame
        ui.tray.toggle(.options)
        await settle()
        print("options", ui.side.frame)
        precondition(ui.side.isVisible && !ui.side.frame.intersects(ui.panel.frame))
        if args.count > 2 && !args[2].hasPrefix("-") {
            let view = HStack(alignment: .top, spacing: 8) {
                Panel(service: ui.service, tray: ui.tray)
                Options(service: ui.service, tray: ui.tray, page: .options)
            }.environment(\.colorScheme, .dark)
            let renderer = ImageRenderer(content: view)
            renderer.scale = 2
            let bitmap = NSBitmapImageRep(cgImage: renderer.cgImage!)
            try bitmap.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: args[2]))
        }
        ui.tray.toggle(.options)
        await settle()
        precondition(!ui.side.isVisible)
        for page in [Flyout.download("inkling"), .remove("qwen")] {
            ui.tray.toggle(page)
            await settle()
            precondition(ui.side.isVisible && ui.side.frame.width == 270 && ui.side.frame.height > 80)
            ui.tray.toggle(page)
            await settle()
            precondition(!ui.side.isVisible && !ui.service.busy)
        }
        ui.service.issue = "Test"
        await settle()
        print("error", ui.panel.frame)
        precondition(ui.panel.frame.height > old.height && ui.panel.frame.maxY == old.maxY)
        ui.service.issue = ""
        await settle()
        precondition(ui.panel.frame == old)
        ui.toggle()
        precondition(!ui.panel.isVisible && !ui.side.isVisible)
        print("Tray OK")
    }
}
