import SwiftUI
import AppKit

enum Flyout: Equatable {
    case options
    case download(String)
    case remove(String)
}

@MainActor final class TrayState: ObservableObject {
    @Published var flyout: Flyout?
    func toggle(_ next: Flyout) { flyout = flyout == next ? nil : next }
    func copy(_ value: String) {
        NSPasteboard.general.clearContents()
        NSPasteboard.general.setString(value, forType: .string)
    }
}

struct Panel: View {
    @ObservedObject var service: Service
    @ObservedObject var tray: TrayState
    @State private var copied = false
    @State private var query = ""
    private var filtered: [Model] {
        service.models.filter { query.isEmpty || $0.name.localizedCaseInsensitiveContains(query) }
    }
    private var canToggle: Bool {
        service.model != nil && service.phase != .stopping && service.job == nil
    }
    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 0) {
                Text("CyberMLX").font(.system(size: 15, weight: .medium))
                Spacer()
                Button { tray.toggle(.options) } label: {
                    Image(systemName: "gearshape").font(.system(size: 15, weight: .medium))
                        .foregroundStyle(Ink.hint).frame(width: 28, height: 28)
                }.buttonStyle(TrayButton(active: tray.flyout == .options)).accessibilityLabel(localized("Settings"))
            }.padding(.horizontal, 16).padding(.top, 12).padding(.bottom, 8)
            if service.models.count > 6 || !query.isEmpty {
                HStack(spacing: 8) {
                    Image(systemName: "magnifyingglass").foregroundStyle(Ink.hint)
                    TextField(localized("Search models…"), text: $query).textFieldStyle(.plain)
                }.padding(.horizontal, 10).frame(height: 32)
                    .background(Ink.hover, in: RoundedRectangle(cornerRadius: 12))
                    .padding(.horizontal, 12).padding(.bottom, 8)
            }
            if filtered.isEmpty {
                Text(query.isEmpty ? localized("No models") : localized("No matches")).foregroundStyle(Ink.hint).frame(height: 44)
            } else if filtered.count > 6 {
                ScrollView { rows }.frame(height: 300)
            } else {
                rows
            }
            if !service.issue.isEmpty {
                Text(service.issue).font(.system(size: 12)).lineLimit(3).foregroundStyle(.orange)
                    .padding(.horizontal, 16).padding(.vertical, 6).help(service.issue)
            }
            Ink.rule.padding(.top, 6)
            VStack(spacing: 0) {
                Button {
                    tray.flyout = nil
                    if service.serving { service.stop() } else { service.start() }
                } label: {
                    HStack(spacing: 10) {
                        Image(systemName: "server.rack").font(.system(size: 14)).frame(width: 20).foregroundStyle(Ink.hint)
                        Text(localized("Local API"))
                        Spacer()
                        SwitchKnob(on: service.serving && service.phase != .stopping)
                    }.padding(.horizontal, 10).frame(height: 32)
                }.buttonStyle(TrayButton()).disabled(!canToggle).opacity(canToggle ? 1 : 0.55)
                    .accessibilityValue(service.serving ? localized("On") : localized("Off"))
                HStack(spacing: 0) {
                    ActionRow(symbol: copied ? "checkmark" : "doc.on.doc", title: copied ? localized("Copied") : localized("Copy base URL")) {
                        if let m = service.model {
                            tray.flyout = nil
                            tray.copy(m.address)
                            copied = true
                            Task { try? await Task.sleep(for: .seconds(1.2)); copied = false }
                        }
                    }.disabled(service.model == nil).opacity(service.model == nil ? 0.55 : 1)
                        .help(service.model?.address ?? "")
                    ActionRow(symbol: "power", title: localized("Quit"), expand: false) { NSApp.terminate(nil) }
                }
            }.padding(6)
        }.trayCard(width: 320)
    }

    private var rows: some View {
        VStack(spacing: 2) {
            ForEach(filtered) { item in
                ModelRow(service: service, tray: tray, item: item)
            }
        }.padding(.horizontal, 6)
    }
}

private struct ModelRow: View {
    @ObservedObject var service: Service
    @ObservedObject var tray: TrayState
    let item: Model
    @State private var hovering = false
    private var current: Bool { service.model?.id == item.id }
    private var working: Bool { service.job?.id == item.id }
    private var focused: Bool { tray.flyout == .download(item.id) || tray.flyout == .remove(item.id) }
    private var canRemove: Bool { item.partial == true && item.foreign != true && !service.busy }
    private var hint: String {
        if working {
            if service.cancelling { return localized("Cancelling…") }
            return [service.detail, service.stored].filter { !$0.isEmpty }.joined(separator: " · ")
        }
        if item.foreign == true { return localized("Protected folder") }
        if item.interrupted == true { return localized("Build interrupted") }
        let context = item.limits?[service.preset].map { $0 % 1024 == 0 ? "\($0 / 1024)K" : String($0) }
        return [item.precision, item.installed ? context : item.size].compactMap { $0 }.joined(separator: " · ")
    }
    private func choose() {
        if item.installed {
            tray.flyout = nil
            service.switchTo(item)
        } else if item.interrupted == true {
            tray.toggle(.remove(item.id))
        } else {
            tray.toggle(.download(item.id))
        }
    }
    var body: some View {
        HStack(spacing: 0) {
            Button(action: choose) {
                HStack(spacing: 10) {
                    Group {
                        if current {
                            Path { path in
                                path.move(to: CGPoint(x: 2, y: 8))
                                path.addLine(to: CGPoint(x: 6, y: 12))
                                path.addLine(to: CGPoint(x: 14, y: 4))
                            }.stroke(Ink.blue, style: StrokeStyle(lineWidth: 1.8, lineCap: .round, lineJoin: .round))
                             .frame(width: 16, height: 16)
                        } else {
                            Text(String(item.name.prefix(1))).font(.system(size: 12, weight: .semibold))
                                .foregroundStyle(Ink.hint).frame(width: 18, height: 18)
                                .background(Ink.rgb(0x28282c), in: Circle())
                        }
                    }.frame(width: 24, height: 24)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(item.name).font(.system(size: 13, weight: .regular)).lineLimit(1).truncationMode(.middle)
                            .foregroundStyle(focused ? Ink.blue : Ink.main)
                        Text(hint).font(.system(size: 11)).lineLimit(1).foregroundStyle(Ink.hint)
                    }
                    Spacer(minLength: 0)
                    if current && !working && !(hovering && canRemove) {
                        Text(service.phase == .idle ? localized("Selected") : service.phase == .ready ? localized("In use") : service.phase.title)
                            .font(.system(size: 11, weight: .medium)).foregroundStyle(Ink.blue).fixedSize()
                    } else if !item.installed && !working && item.foreign != true {
                        Image(systemName: item.interrupted == true ? "trash" : "arrow.down.circle")
                            .font(.system(size: 15)).foregroundStyle(Ink.hint).frame(width: 20)
                    }
                }.frame(height: 48).contentShape(Rectangle())
            }.buttonStyle(.plain)
                .disabled(service.job != nil || item.foreign == true || service.phase == .stopping)
                .accessibilityValue(current ? service.phase.title : hint)
            if working && service.operation == "install" {
                Button { service.cancelInstall() } label: {
                    Image(systemName: "stop.circle").font(.system(size: 15)).frame(width: 26, height: 32)
                }.buttonStyle(TrayButton()).disabled(service.cancelling).accessibilityLabel(localized("Cancel download"))
            } else if hovering && canRemove && item.interrupted != true {
                Button { tray.toggle(.remove(item.id)) } label: {
                    Image(systemName: "ellipsis").frame(width: 24, height: 30).foregroundStyle(Ink.hint)
                }.buttonStyle(TrayButton()).accessibilityLabel(localized("Remove or clean up"))
            }
        }.padding(.horizontal, 10)
            .background(RoundedRectangle(cornerRadius: 10, style: .continuous)
                .fill(focused ? Ink.active : hovering ? Ink.hover : .clear))
            .contentShape(Rectangle()).onHover { hovering = $0 }
            .contextMenu {
                Button(localized("Copy model ID")) { tray.copy(item.name) }
                if canRemove { Button(item.installed ? localized("Remove…") : localized("Clean up…")) { tray.toggle(.remove(item.id)) } }
            }
    }
}

struct Options: View {
    @ObservedObject var service: Service
    @ObservedObject var tray: TrayState
    let page: Flyout
    @State private var purge = false
    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            switch page {
            case .options:
                HStack(spacing: 2) {
                    ForEach(["balanced", "fast", "quality"], id: \.self) { key in
                        Button { service.preset = key } label: {
                            Text(["balanced": localized("Balanced"), "fast": localized("Fast"), "quality": localized("Quality")][key]!)
                                .font(.system(size: 12, weight: .medium))
                                .foregroundStyle(service.preset == key ? Ink.main : Ink.hint)
                                .frame(maxWidth: .infinity).frame(height: 24)
                                .background(service.preset == key ? Ink.rgb(0x545454) : .clear, in: RoundedRectangle(cornerRadius: 8))
                        }.buttonStyle(.plain).disabled(service.busy)
                    }
                }.padding(2).background(Ink.hover, in: RoundedRectangle(cornerRadius: 10))
                    .padding(.horizontal, 6).padding(.top, 6).padding(.bottom, 8)
                    .help(service.busy ? localized("Stop the server or finish the current task to change presets") : localized("Inference preset"))
                if let item = service.model {
                    ActionRow(symbol: "doc.on.doc", title: localized("Copy model ID")) { tray.copy(item.name); tray.flyout = nil }
                }
                ActionRow(symbol: "folder", title: localized("Show models in Finder")) {
                    NSWorkspace.shared.open(FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Models/MLX"))
                }
                ActionRow(symbol: "arrow.clockwise", title: localized("Refresh")) { Task { await service.refresh() }; tray.flyout = nil }
                    .disabled(service.busy).opacity(service.busy ? 0.5 : 1)
            case .download(let id), .remove(let id):
                if let model = service.models.first(where: { $0.id == id }) {
                    let install = page == .download(id)
                    VStack(alignment: .leading, spacing: 10) {
                        Text(model.name).font(.system(size: 14, weight: .semibold)).lineLimit(1)
                        if service.busy {
                            Text(service.serving ? localized("Turn off the local API first") : localized("Wait for the current task to finish")).foregroundStyle(Ink.hint)
                        } else if install {
                            Text(String(format: localized("Estimated download of %@"), model.size)).foregroundStyle(Ink.hint)
                        } else {
                            Toggle(localized("Also delete base and DFlash2 files"), isOn: $purge).toggleStyle(.checkbox).font(.system(size: 12))
                        }
                        HStack(spacing: 4) {
                            Spacer()
                            Button(localized("Cancel")) { tray.flyout = nil }.padding(.horizontal, 8)
                            if !service.busy {
                                Button {
                                    tray.flyout = nil
                                    service.begin(install ? "install" : purge ? "purge" : "remove", for: model)
                                } label: {
                                    Text(install ? localized("Download") : model.installed ? localized("Remove") : localized("Clean up"))
                                        .foregroundStyle(install ? Ink.blue : Color.red)
                                        .padding(.horizontal, 10).frame(height: 28)
                                }
                            }
                        }.buttonStyle(TrayButton())
                    }.padding(.horizontal, 10).padding(.vertical, 6)
                }
            }
        }.padding(6).trayCard(width: 270)
    }
}
