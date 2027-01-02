// Original app icon drawn at each Finder resolution. No external assets.
import AppKit

let folder = URL(fileURLWithPath: CommandLine.arguments[1])
let ink = NSColor(red: 0.19, green: 0.13, blue: 0.09, alpha: 1)
let pale = NSColor(red: 1, green: 0.95, blue: 0.82, alpha: 1)
let orange = NSColor(red: 1, green: 0.37, blue: 0.10, alpha: 1)

for size in [16, 32, 128, 256, 512] {
    for scale in [1, 2] {
        let n = size * scale
        let image = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: n, pixelsHigh: n,
            bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
            colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
        NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: image)!
        let f = CGFloat(n) / 100
        func box(_ x: CGFloat, _ y: CGFloat, _ w: CGFloat, _ h: CGFloat,
                 _ r: CGFloat, _ color: NSColor, _ line: CGFloat = 0) {
            let rect = NSRect(x: x*f, y: y*f, width: w*f, height: h*f)
            let path = NSBezierPath(roundedRect: rect, xRadius: r*f, yRadius: r*f)
            color.setFill()
            path.fill()
            if line > 0 {
                ink.setStroke()
                path.lineWidth = line*f
                path.stroke()
            }
        }
        box(5, 5, 90, 90, 20, pale)
        box(38, 59, 24, 17, 7, pale, 5)
        box(18, 24, 64, 40, 8, .systemBrown, 4)
        box(18, 39, 64, 26, 8, orange, 4)
        for x: CGFloat in [31, 60] { box(x, 33, 9, 13, 2, pale, 3) }
        NSGraphicsContext.current = nil
        let name = "icon_\(size)x\(size)" + (scale == 1 ? "" : "@2x") + ".png"
        try image.representation(using: .png, properties: [:])!.write(to: folder.appendingPathComponent(name))
    }
}
