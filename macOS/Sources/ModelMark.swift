import CoreGraphics

// Shared 18-point drawing, with the origin at the top left.
enum ModelMark {
    static func layers(running: Bool = false) -> [CGPath] {
        func polygon(_ points: [(CGFloat, CGFloat)]) -> CGMutablePath {
            let path = CGMutablePath()
            path.addLines(between: points.map { CGPoint(x: $0.0, y: $0.1) })
            path.closeSubpath()
            return path
        }
        let top = polygon([(9, 1), (17, 5), (9, 9), (1, 5)])
        if !running {
            top.addPath(polygon([(9, 3.5), (12, 5), (9, 6.5), (6, 5)]))
        }
        func layer(_ y: CGFloat) -> CGPath {
            polygon([(1, y), (3.5, y - 1.25), (9, y + 1.5),
                     (14.5, y - 1.25), (17, y), (9, y + 4)])
        }
        return [top, layer(9), layer(13)]
    }
}
