import SwiftUI

enum Ink {
    static func rgb(_ n: Int) -> Color {
        Color(.sRGB, red: Double(n >> 16)/255, green: Double(n >> 8 & 255)/255, blue: Double(n & 255)/255)
    }
    static let card = rgb(0x202021)
    static let main = rgb(0xe4e4e7)
    static let hint = rgb(0xababb3)
    static let blue = rgb(0x0a84ff)
    static let active = rgb(0x203046)
    static let hover = Color.white.opacity(0.08)
    static var rule: some View { Rectangle().fill(hover).frame(height: 1) }
}

extension View {
    func trayCard(width: CGFloat) -> some View {
        let shape = RoundedRectangle(cornerRadius: 14, style: .continuous)
        return self.frame(width: width).fixedSize(horizontal: false, vertical: true)
            .font(.system(size: 13)).foregroundStyle(Ink.main)
            .background(Ink.card.opacity(0.96)).background(.ultraThinMaterial)
            .clipShape(shape).overlay(shape.strokeBorder(.white.opacity(0.14), lineWidth: 0.5).allowsHitTesting(false))
            .tint(Ink.blue).environment(\.colorScheme, .dark)
    }
}

struct TrayButton: ButtonStyle {
    var active = false
    func makeBody(configuration: Configuration) -> some View {
        Surface(label: configuration.label, active: active, pressed: configuration.isPressed)
    }
    private struct Surface: View {
        let label: ButtonStyleConfiguration.Label
        let active, pressed: Bool
        @State private var hover = false
        @Environment(\.isEnabled) var enabled
        var body: some View {
            label.contentShape(Rectangle())
                .background(RoundedRectangle(cornerRadius: 10, style: .continuous)
                    .fill(pressed ? Color.white.opacity(0.14) : active ? Ink.active : hover && enabled ? Ink.hover : .clear))
                .onHover { hover = $0 }
        }
    }
}

struct SwitchKnob: View {
    let on: Bool
    @Environment(\.accessibilityReduceMotion) var reduced
    var body: some View {
        Capsule().fill(on ? Ink.blue : Ink.rgb(0x4d4d4d)).frame(width: 32, height: 18)
            .overlay(alignment: on ? .trailing : .leading) {
                Circle().fill(.white).frame(width: 14, height: 14)
                    .shadow(color: .black.opacity(0.16), radius: 1, y: 1).padding(2)
            }
            .animation(reduced ? nil : .easeInOut(duration: 0.15), value: on)
    }
}

struct ActionRow: View {
    let symbol, title: String
    var expand = true
    var tint = Ink.hint
    var action: () -> Void
    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) {
                Image(systemName: symbol).font(.system(size: 14, weight: .medium)).frame(width: 20).foregroundStyle(tint)
                Text(title)
                if expand { Spacer(minLength: 0) }
            }.padding(.horizontal, 10).frame(height: 32)
        }.buttonStyle(TrayButton())
    }
}
