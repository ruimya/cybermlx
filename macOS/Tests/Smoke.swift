import Foundation

@main struct Smoke {
    @MainActor static func main() async {
        let file = URL(fileURLWithPath: CommandLine.arguments[1])
        let service = Service(helper: file)
        await service.refresh()
        guard let model = service.model else { fatalError(service.issue) }
        print(model.name)
        service.start()
        for _ in 0..<1800 {
            if service.phase != .loading { break }
            try? await Task.sleep(for: .milliseconds(100))
        }
        print(service.phase.rawValue, service.issue)
        if service.phase == .ready {
            let wrong = Model(id: "different", name: "Different", port: model.port, installed: true)
            let incorrect = await LocalHTTP.ready(wrong)
            precondition(!incorrect)
            let other = Service(helper: file)
            await other.refresh()
            other.start()
            precondition(!other.busy && other.phase == .failed, "expected occupied port")
        } else {
            service.stop()
            exit(2)
        }
        var inferenceOK = true
        if file.lastPathComponent == "LocalStub.py" {
            let next = service.models.first { $0.id != model.id }!
            service.switchTo(next)
            for _ in 0..<100 {
                if service.phase == .ready && service.model?.id == next.id { break }
                try? await Task.sleep(for: .milliseconds(100))
            }
            precondition(service.phase == .ready && service.model?.id == next.id && LocalHTTP.available(model.port))
            print("live switch OK")
        } else if CommandLine.arguments.contains("--generate") {
            var request = URLRequest(url: URL(string: model.address + "/chat/completions")!, timeoutInterval: 120)
            request.httpMethod = "POST"
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
            request.httpBody = try! JSONSerialization.data(withJSONObject: [
                "messages": [["role": "user", "content": "Reply with only OK."]],
                "model": model.name, "max_tokens": 16, "stream": false, "temperature": 0
            ])
            inferenceOK = false
            do {
                let (data, response) = try await LocalHTTP.shared.data(for: request)
                let json = try JSONSerialization.jsonObject(with: data) as? [String: Any]
                let choices = json?["choices"] as? [[String: Any]]
                let msg = choices?.first?["message"] as? [String: Any]
                let content = msg?["content"] as? String
                let status = (response as? HTTPURLResponse)?.statusCode ?? 0
                print("generation", status, content?.count ?? 0, "characters")
                inferenceOK = status == 200 && content?.isEmpty == false
            } catch { print(error.localizedDescription) }
        }
        service.stop()
        for _ in 0..<60 {
            if !service.busy { break }
            try? await Task.sleep(for:.milliseconds(100))
        }
        precondition(!service.busy && LocalHTTP.available(model.port))
        precondition(service.phase == .idle)
        precondition(LocalHTTP.available(service.model!.port))
        print("process released")
        if !inferenceOK { exit(3) }
    }
}
