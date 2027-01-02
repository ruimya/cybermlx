import Foundation
import CoreGraphics
import ImageIO
let space = CGColorSpace(name: CGColorSpace.sRGB)!
for size in [16,32,128,256,512] {
    for scale in [1,2] {
        let side = size*scale
        let c = CGContext(data:nil,width:side,height:side,bitsPerComponent:8,bytesPerRow:side*4,
                          space:space,bitmapInfo:CGImageAlphaInfo.premultipliedLast.rawValue)!
        c.scaleBy(x:CGFloat(side)/1024,y:CGFloat(side)/1024)
        let tile = CGPath(roundedRect: CGRect(x: 96, y: 96, width: 832, height: 832),
                          cornerWidth: 194, cornerHeight: 194, transform: nil)
        func gradient(_ components: [CGFloat], _ a: CGPoint, _ b: CGPoint) {
            let grad = CGGradient(colorSpace: space, colorComponents: components, locations: nil, count: components.count/4)!
            c.drawLinearGradient(grad, start: a, end: b, options: [.drawsBeforeStartLocation, .drawsAfterEndLocation])
        }
        func ribbon(_ coords: [(Int, Int)], _ colors: [CGFloat]) {
            let points = coords.map { CGPoint(x: $0.0, y: $0.1) }
            c.saveGState()
            c.addLines(between: points)
            c.closePath()
            c.clip()
            gradient(colors, points[0], points[1])
            c.restoreGState()
        }
        c.saveGState()
        c.setShadow(offset: CGSize(width: 0, height: -12), blur: 20, color: CGColor(gray: 0, alpha: 0.34))
        c.addPath(tile)
        c.fillPath()
        c.restoreGState()
        c.addPath(tile)
        c.clip()
        gradient([0.16,0.21,0.33,1, 0.055,0.075,0.145,1, 0.022,0.024,0.065,1],
                 CGPoint(x:330,y:938), CGPoint(x:610,y:104))
        let halo = CGGradient(colorSpace: space, colorComponents: [0.05,0.48,1,0.36,0.03,0.15,1,0],
                              locations: nil, count: 2)!
        let mid = CGPoint(x:490,y:500)
        c.drawRadialGradient(halo, startCenter: mid, startRadius: 0, endCenter: mid, endRadius: 418, options: [])
        c.addPath(tile)
        c.setLineWidth(10)
        c.setStrokeColor(red:0.62,green:0.83,blue:1,alpha:0.20)
        c.strokePath()
        // Facets meet at the creases of one folded C.
        ribbon([(190,512),(466,246),(796,246),(678,364),(514,364),(360,512)],
               [0.18,0.09,0.64,1, 0.35,0.35,1,1])
        ribbon([(466,246),(796,246),(678,364),(514,364)],
               [0.35,0.35,1,1, 0.17,0.82,1,1])
        ribbon([(190,512),(466,778),(796,778),(678,660),(514,660),(360,512)],
               [0.04,0.46,1,1, 0.08,0.93,0.98,1])
        ribbon([(466,778),(796,778),(678,660),(514,660)],
               [0.08,0.93,0.98,1, 0.69,1,0.98,1])
        ribbon([(458,512),(822,574),(764,512),(822,450),(520,450)],
               [0.08,0.63,1,1, 0.62,1,1,1])
        ribbon([(458,512),(822,574),(520,574)],
               [0.27,0.89,1,1, 0.91,1,1,1])
        let name = "icon_\(size)x\(size)" + (scale == 1 ? "" : "@2x") + ".png"
        let url = URL(fileURLWithPath:CommandLine.arguments[1]).appendingPathComponent(name)
        let out = CGImageDestinationCreateWithURL(url as CFURL,"public.png" as CFString,1,nil)!
        CGImageDestinationAddImage(out,c.makeImage()!,nil)
        precondition(CGImageDestinationFinalize(out))
    }
}

func bigEndian(_ count: Int) -> Data {
    var value = UInt32(count).bigEndian
    return withUnsafeBytes(of: &value) { Data($0) }
}
var contents = Data()
for (key, filename) in [("icp4","16x16"),("ic11","16x16@2x"),("icp5","32x32"),("ic12","32x32@2x"),
                        ("ic07","128x128"),("ic13","128x128@2x"),("ic08","256x256"),("ic14","256x256@2x"),
                        ("ic09","512x512"),("ic10","512x512@2x")] {
    let png = try Data(contentsOf: URL(fileURLWithPath:CommandLine.arguments[1]+"/icon_"+filename+".png"))
    contents += Data(key.utf8) + bigEndian(png.count+8) + png
}
let icon = Data("icns".utf8) + bigEndian(contents.count+8) + contents
try icon.write(to: URL(fileURLWithPath: CommandLine.arguments[2]))
