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
        c.saveGState()
        c.setShadow(offset: CGSize(width: 0, height: -12), blur: 20, color: CGColor(gray: 0, alpha: 0.34))
        c.addPath(tile)
        c.fillPath()
        c.restoreGState()
        c.addPath(tile)
        c.clip()
        let surface = CGGradient(colorSpace: space, colorComponents: [
            0.18, 0.205, 0.25, 1, 0.026, 0.035, 0.055, 1
        ], locations: nil, count: 2)!
        c.drawLinearGradient(surface, start: CGPoint(x: 290, y: 960),
                             end: CGPoint(x: 622, y: 88), options: [])
        c.addPath(tile)
        c.setLineWidth(6)
        c.setStrokeColor(gray: 1, alpha: 0.12)
        c.strokePath()
        let unit: CGFloat = side <= 32 ? 37 : 34
        c.translateBy(x: 512 - unit * 9, y: 512 + unit * 9)
        c.scaleBy(x: unit, y: -unit)
        let silver: [[CGFloat]] = [
            [1, 1, 1, 1, 0.82, 0.87, 0.95, 1],
            [0.92, 0.96, 1, 1, 0.64, 0.72, 0.85, 1],
            [0.81, 0.87, 0.95, 1, 0.48, 0.57, 0.71, 1]
        ]
        let pixels = CGFloat(side) / 1024
        for (index, layer) in ModelMark.layers().enumerated().reversed() {
            c.saveGState()
            if side >= 64 {
                c.setShadow(offset: CGSize(width: 0, height: -18 * pixels),
                            blur: 28 * pixels, color: CGColor(gray: 0, alpha: 0.58))
                c.setFillColor(gray: 0, alpha: 1)
                c.addPath(layer)
                c.fillPath(using: .evenOdd)
                c.setShadow(offset: .zero, blur: 0, color: nil)
            }
            c.addPath(layer)
            c.clip(using: .evenOdd)
            let gradient = CGGradient(colorSpace: space, colorComponents: silver[index],
                                      locations: nil, count: 2)!
            let bounds = layer.boundingBox
            c.drawLinearGradient(gradient, start: bounds.origin,
                end: CGPoint(x: bounds.maxX, y: bounds.maxY), options: [])
            c.restoreGState()
        }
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
