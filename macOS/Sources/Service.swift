import Foundation
import Combine
import Darwin

func localized(_ key: String) -> String {
    Bundle.main.localizedString(forKey: key, value: nil, table: nil)
}

struct Model: Identifiable, Codable {
    let id: String
    let name: String
    let port: Int
    let installed: Bool
    var precision: String?
    var limits: [String: Int]?
    var bytes: Int64?
    var partial: Bool?
    var foreign: Bool?
    var converted: Bool?
    var interrupted: Bool?
    var size: String { String(format: "%.2f GB", Double(bytes ?? 0) / 1e9) }
    var address: String { "http://127.0.0.1:\(port)/v1" }
}

enum Phase: String {
    case idle = "Off", loading = "Loading", ready = "Running"
    case stopping = "Stopping", failed = "Failed", lost = "Unresponsive"
    var title: String { localized(rawValue) }
}

final class LocalHTTP: NSObject, URLSessionTaskDelegate, @unchecked Sendable {
    static let shared: URLSession = {
        let config = URLSessionConfiguration.ephemeral
        config.connectionProxyDictionary = [:]
        config.urlCache = nil
        config.httpCookieStorage = nil
        config.urlCredentialStorage = nil
        return URLSession(configuration: config, delegate: LocalHTTP(), delegateQueue: nil)
    }()

    func urlSession(_ session: URLSession, task: URLSessionTask,
                    willPerformHTTPRedirection response: HTTPURLResponse,
                    newRequest request: URLRequest,
                    completionHandler: @escaping (URLRequest?) -> Void) {
        completionHandler(nil)
    }

    static func available(_ port: Int) -> Bool {
        let fd = socket(AF_INET, SOCK_STREAM, 0)
        guard fd >= 0 else { return false }
        defer { close(fd) }
        guard let value = UInt16(exactly: port) else { return false }
        var reuse: Int32 = 1
        setsockopt(fd, SOL_SOCKET, SO_REUSEADDR, &reuse, socklen_t(MemoryLayout.size(ofValue: reuse)))
        var addr = sockaddr_in()
        addr.sin_len = UInt8(MemoryLayout<sockaddr_in>.size)
        addr.sin_family = sa_family_t(AF_INET)
        addr.sin_addr.s_addr = inet_addr("127.0.0.1")
        addr.sin_port = value.bigEndian
        return withUnsafePointer(to: &addr) {
            $0.withMemoryRebound(to: sockaddr.self, capacity: 1) {
                Darwin.bind(fd, $0, socklen_t(MemoryLayout<sockaddr_in>.size)) == 0
            }
        }
    }

    static func ready(_ model: Model) async -> Bool {
        struct Catalog: Decodable {
            struct Card: Decodable { let id: String }
            let data: [Card]
        }
        let request = URLRequest(url: URL(string: model.address + "/models")!, timeoutInterval: 2)
        guard let (data, response) = try? await shared.data(for: request),
              (response as? HTTPURLResponse)?.statusCode == 200,
              let result = try? JSONDecoder().decode(Catalog.self, from: data) else { return false }
        return result.data.contains { $0.id == model.name }
    }


}

@MainActor final class Service: ObservableObject {
    @Published var models: [Model] = []
    @Published var selected = UserDefaults.standard.string(forKey: "selected") ?? "qwen" {
        didSet { UserDefaults.standard.set(selected, forKey: "selected") }
    }
    @Published var preset = UserDefaults.standard.string(forKey: "preset") ?? "balanced" {
        didSet { UserDefaults.standard.set(preset, forKey: "preset") }
    }
    @Published var phase = Phase.idle
    @Published var issue = ""
    var model: Model? { models.first { $0.id == selected && $0.installed } }
    @Published var job: Model?
    @Published var operation = ""
    @Published var detail = ""
    @Published var stored = ""
    @Published var cancelling = false
    var busy: Bool { process != nil || job != nil }
    var serving: Bool { process != nil }
    private var worker: Process?
    private var fragment = ""
    private let helper: URL
    private var process: Process?
    private var monitor: Task<Void, Never>?
    private var output = Data()
    private var onExit: (() -> Void)?

    private var refreshTask: Task<Void, Never>?

    init(helper: URL) {
        self.helper = helper
    }

    private nonisolated static func readModels(_ helper: URL) throws -> [Model] {
        let task = Process()
        task.executableURL = helper
        task.arguments = ["list"]
        let pipe = Pipe()
        task.standardOutput = pipe
        try task.run()
        let data = pipe.fileHandleForReading.readDataToEndOfFile()
        task.waitUntilExit()
        guard task.terminationStatus == 0 else { throw CocoaError(.fileReadUnknown) }
        return try JSONDecoder().decode([Model].self, from: data)
    }

    // Keep showing the last catalog while the helper checks files on disk.
    func refresh() async {
        guard !busy else { return }
        if let refreshTask { return await refreshTask.value }
        let update = Task {
            defer { refreshTask = nil }
            await reloadCatalog()
        }
        refreshTask = update
        await update.value
    }

    private func reloadCatalog() async {
        let result = await Task.detached(priority: .userInitiated) { [helper] in
            Result { try Service.readModels(helper) }
        }.value
        guard !Task.isCancelled else { return }
        switch result {
        case .success(let items):
            models = items
            if model == nil { selected = models.first(where: { $0.installed })?.id ?? "qwen" }
            issue = ""
            phase = .idle
        case .failure:
            models = []
            issue = localized("Could not read the model list. Check the app bundle.")
            phase = .failed
        }
    }

    func start() {
        guard !busy, let picked = model else { return }
        refreshTask?.cancel()
        guard LocalHTTP.available(picked.port) else {
            issue = String(format: localized("Port %d is unavailable."), picked.port)
            phase = .failed
            return
        }
        let child = Process()
        child.executableURL = helper
        child.arguments = ["serve", picked.id, preset]
        child.standardInput = FileHandle.nullDevice
        let pipe = Pipe()
        child.standardOutput = pipe
        child.standardError = pipe
        output = Data()
        issue = ""
        process = child
        phase = .loading
        do {
            try child.run()
        } catch {
            process = nil
            issue = error.localizedDescription
            phase = .failed
            return
        }
        // Drain continuously. Only the last 4 KiB survive in memory.
        DispatchQueue.global(qos: .utility).async {
            let reader = pipe.fileHandleForReading
            while let bytes = try? reader.read(upToCount: 4096), !bytes.isEmpty {
                DispatchQueue.main.async {
                    guard self.process === child else { return }
                    self.output.append(bytes)
                    self.output = self.output.suffix(4096)
                }
            }
            child.waitUntilExit()
            DispatchQueue.main.async { self.finished(child) }
        }
        monitor = Task {
            let deadline = Date().addingTimeInterval(240)
            var failures = 0
            while !Task.isCancelled, process === child, child.isRunning {
                try? await Task.sleep(for: .seconds(phase == .ready ? 5 : 1))
                guard !Task.isCancelled else { return }
                let ok = await LocalHTTP.ready(picked)
                guard !Task.isCancelled, process === child, child.isRunning else { return }
                if ok {
                    failures = 0
                    if phase != .ready { phase = .ready }
                } else if phase == .loading && Date() > deadline {
                    issue = localized("Loading timed out. Try another preset.")
                    stop()
                    return
                } else if phase == .ready {
                    failures += 1
                    if failures >= 3 { phase = .lost }
                }
            }
        }
    }

    private func finished(_ child: Process) {
        guard process === child else { return }
        monitor?.cancel()
        let expected = phase == .stopping
        process = nil
        if !expected {
            let text = String(decoding: output, as: UTF8.self)
            issue = text.localizedCaseInsensitiveContains("metal")
                ? localized("Metal is unavailable. Check GPU access in this desktop session.")
                : localized("The inference engine stopped unexpectedly.")
        }
        phase = expected && issue.isEmpty ? .idle : .failed
        output.removeAll()
        let done = onExit
        onExit = nil
        done?()
    }

    func stop(then: (() -> Void)? = nil) {
        if job != nil {
            if let then { onExit = then }
            cancelInstall()
            return
        }
        guard let child = process else { then?(); return }
        if let then { onExit = then }
        guard phase != .stopping else { return }
        monitor?.cancel()
        phase = .stopping
        if child.isRunning { child.terminate() }
        Task {
            try? await Task.sleep(for: .seconds(4))
            if process === child && child.isRunning { kill(child.processIdentifier, SIGKILL) }
        }
    }
}

extension Service {
    func switchTo(_ item: Model) {
        guard job == nil, phase != .stopping, item.installed,
              models.contains(where: { $0.id == item.id && $0.installed }),
              item.id != model?.id else { return }
        let restart = serving
        if restart && item.port != model?.port && !LocalHTTP.available(item.port) {
            issue = localized("The new model’s port is in use.")
            return
        }
        stop { [weak self] in
            guard let self else { return }
            self.select(item)
            if restart { self.start() }
        }
    }

    func select(_ item: Model) {
        guard !busy, item.installed else { return }
        selected = item.id
        phase = .idle
        issue = ""
    }

    func begin(_ action: String, for item: Model) {
        guard !busy, item.foreign != true,
              models.contains(where: { $0.id == item.id }),
              ["install", "remove", "purge"].contains(action) else { return }
        refreshTask?.cancel()
        let task = Process()
        task.executableURL = helper
        task.arguments = [action, item.id]
        task.standardInput = FileHandle.nullDevice
        let pipe = Pipe()
        task.standardOutput = pipe
        task.standardError = pipe
        issue = ""
        phase = .idle
        job = item
        operation = action
        detail = action == "install" ? localized("Checking storage") : localized("Removing files")
        stored = ""
        fragment = ""
        cancelling = false
        worker = task
        do { try task.run() } catch {
            issue = error.localizedDescription
            worker = nil
            job = nil
            operation = ""
            return
        }
        DispatchQueue.global(qos: .utility).async {
            let reader = pipe.fileHandleForReading
            while true {
                let data = reader.availableData
                if data.isEmpty { break }
                let text = String(decoding: data, as: UTF8.self)
                DispatchQueue.main.async {
                    guard self.worker === task else { return }
                    self.consume(text)
                }
            }
            task.waitUntilExit()
            Task { @MainActor in await self.complete(task, item: item, action: action) }
        }
    }

    private func consume(_ text: String) {
        fragment += text
        let lines = fragment.components(separatedBy: "\n")
        fragment = String((lines.last ?? "").suffix(2048))
        for line in lines.dropLast() {
            let fields = line.split(separator: " ")
            guard let token = fields.first else { continue }
            switch token {
            case "stored": stored = String(line.dropFirst(7))
            case "Downloading": detail = line.contains("DFlash2") ? localized("Downloading DFlash2") : localized("Downloading base")
            case "Cyber": detail = localized("Downloading delta")
            case "ranges": detail = localized("Downloading · ") + String(fields.last!)
            case "patched", "overlay": detail = localized("Building · ") + String(fields.last!)
            case "verified":
                if let part = fields.last, part.first?.isNumber == true { detail = localized("Verifying · ") + part }
            default: break
            }
            if line.contains("disk space") { issue = localized("Insufficient disk space.") }
            if line.contains("port in use") { issue = localized("Stop the running server first.") }
            if line.contains("unsafe") || line.contains("unrecognized") || line.contains("shared by") {
                issue = localized("Stopped to protect unrecognized files, links or shared dependencies.")
            }
        }
    }

    private func complete(_ task: Process, item: Model, action: String) async {
        guard task === worker else { return }
        let reason = issue
        let cancelled = cancelling
        await refreshTask?.value
        await reloadCatalog()
        worker = nil
        job = nil
        cancelling = false
        operation = ""
        let installed = models.contains { $0.id == item.id && $0.installed }
        if !cancelled && (task.terminationStatus != 0 || (action == "install" && !installed)) {
            issue = reason.isEmpty ? (action == "install" ? localized("Installation failed. Check network access, disk space and model files.") : localized("Cleanup failed. Check permissions and files in use.")) : reason
        }
        let done = onExit
        onExit = nil
        done?()
    }

    func cancelInstall() {
        guard let child = worker, operation == "install", !cancelling else { return }
        cancelling = true
        if child.isRunning { child.terminate() }
        Task {
            try? await Task.sleep(for: .seconds(6))
            if worker === child && child.isRunning { kill(child.processIdentifier, SIGKILL) }
        }
    }
}
