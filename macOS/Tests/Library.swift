import Foundation
@main struct TestLibrary {
    @MainActor static func main() async {
        let s = Service(helper: URL(fileURLWithPath: CommandLine.arguments[1]))
        await s.refresh()
        precondition(s.models.count == 2 && s.model?.id == "qwen")
        let item = s.models[1]
        s.select(item)
        precondition(s.selected == "qwen")
        s.begin("install", for: item)
        for _ in 0..<50 {
            if !s.stored.isEmpty { break }
            try? await Task.sleep(for: .milliseconds(100))
        }
        precondition(s.stored == "0.01 GB" && s.busy && !s.serving)
        s.start()
        precondition(!s.serving)
        s.cancelInstall()
        for _ in 0..<80 {
            if !s.busy { break }
            try? await Task.sleep(for: .milliseconds(100))
        }
        precondition(!s.busy && s.model?.id == "qwen" && s.issue.isEmpty && s.operation.isEmpty && !s.cancelling)
        print("selection, progress, conflict and cancellation OK")
    }
}
