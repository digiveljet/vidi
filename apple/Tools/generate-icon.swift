// SUPERSEDED: the icons and Top Shelf images now come from apple/Tools/brand/render.mjs.
// Kept for reference only; running it would bring back the old fanned-cards icon.
//
// Generates the Vidi tvOS app icon layers (back, middle, front) and Top Shelf images.
//
// From the repository root:
//   sed '/<style>/,/<\/style>/d; s/<path /<path fill="#eeeef1" /' frontend/public/favicon.svg > /tmp/vidi-mark.svg
//   magick -background none -density 1400 /tmp/vidi-mark.svg -trim +repage /tmp/vidi-mark.png
//   swift apple/Tools/generate-icon.swift /tmp/vidi-mark.png frontend/public/fonts/archivo-variable.woff2 /tmp/vidi-icon
// then copy the PNGs over the same-named files in
// apple/tvOS/VidiTV/Assets.xcassets/App Icon & Top Shelf Image.brandassets,
// and ios-icon-1024.png over apple/iOS/Vidi/Assets.xcassets/AppIcon.appiconset/ios-icon-1024.png.
import CoreGraphics
import CoreText
import Foundation
import ImageIO
import UniformTypeIdentifiers

let args = CommandLine.arguments
let markURL = URL(fileURLWithPath: args[1])
let fontURL = URL(fileURLWithPath: args[2])
let outDir = URL(fileURLWithPath: args[3])
try? FileManager.default.createDirectory(at: outDir, withIntermediateDirectories: true)

// DESIGN.md: monochrome night ground, ink is the only "colour".
func rgb(_ hex: UInt32, _ a: CGFloat = 1) -> CGColor {
    CGColor(srgbRed: CGFloat((hex >> 16) & 0xff) / 255, green: CGFloat((hex >> 8) & 0xff) / 255,
            blue: CGFloat(hex & 0xff) / 255, alpha: a)
}
let ink = rgb(0xeeeef1)
let groundTop = rgb(0x1d1e24), groundBottom = rgb(0x08090c)

let mark: CGImage = {
    let src = CGImageSourceCreateWithURL(markURL as CFURL, nil)!
    return CGImageSourceCreateImageAtIndex(src, 0, nil)!
}()
let markAspect = CGFloat(mark.width) / CGFloat(mark.height)

let wordFont: CTFont = {
    if let data = try? Data(contentsOf: fontURL),
       let descs = CTFontManagerCreateFontDescriptorsFromData(data as CFData) as? [CTFontDescriptor],
       let d = descs.first {
        // Archivo variable: weight axis 'wght' = 0x77676874.
        let varied = CTFontDescriptorCreateCopyWithAttributes(d, [kCTFontVariationAttribute: [0x77676874: 600]] as CFDictionary)
        return CTFontCreateWithFontDescriptor(varied, 100, nil)
    }
    FileHandle.standardError.write("Archivo not loadable, using system font\n".data(using: .utf8)!)
    return CTFontCreateUIFontForLanguage(.system, 100, nil)!
}()

func context(_ w: Int, _ h: Int, opaque: Bool) -> CGContext {
    let ctx = CGContext(data: nil, width: w, height: h, bitsPerComponent: 8, bytesPerRow: 0,
                        space: CGColorSpace(name: CGColorSpace.sRGB)!,
                        bitmapInfo: opaque ? CGImageAlphaInfo.noneSkipLast.rawValue : CGImageAlphaInfo.premultipliedLast.rawValue)!
    ctx.interpolationQuality = .high
    ctx.setShouldAntialias(true)
    // Flip so y grows downwards like a design canvas.
    ctx.translateBy(x: 0, y: CGFloat(h)); ctx.scaleBy(x: 1, y: -1)
    return ctx
}

func save(_ ctx: CGContext, _ name: String) {
    let url = outDir.appendingPathComponent(name)
    let dest = CGImageDestinationCreateWithURL(url as CFURL, UTType.png.identifier as CFString, 1, nil)!
    CGImageDestinationAddImage(dest, ctx.makeImage()!, nil)
    CGImageDestinationFinalize(dest)
    print("wrote \(name) \(ctx.width)x\(ctx.height)")
}

func drawGround(_ ctx: CGContext, _ w: CGFloat, _ h: CGFloat, glowAt: CGPoint, glowRadius: CGFloat) {
    let lin = CGGradient(colorsSpace: nil, colors: [groundTop, groundBottom] as CFArray, locations: [0, 1])!
    ctx.drawLinearGradient(lin, start: .zero, end: CGPoint(x: 0, y: h), options: [])
    let glow = CGGradient(colorsSpace: nil, colors: [rgb(0xffffff, 0.10), rgb(0xffffff, 0)] as CFArray, locations: [0, 1])!
    ctx.drawRadialGradient(glow, startCenter: glowAt, startRadius: 0, endCenter: glowAt, endRadius: glowRadius, options: [])
}

/// A poster-shaped card (2:3), rotated about its centre.
func drawCard(_ ctx: CGContext, center: CGPoint, height: CGFloat, angle: CGFloat, fill: CGColor, line: CGColor, lineWidth: CGFloat) {
    let w = height * 2 / 3
    ctx.saveGState()
    ctx.translateBy(x: center.x, y: center.y)
    ctx.rotate(by: angle * .pi / 180)
    let rect = CGRect(x: -w / 2, y: -height / 2, width: w, height: height)
    let path = CGPath(roundedRect: rect, cornerWidth: height * 0.045, cornerHeight: height * 0.045, transform: nil)
    ctx.addPath(path); ctx.setFillColor(fill); ctx.fillPath()
    ctx.addPath(path); ctx.setStrokeColor(line); ctx.setLineWidth(lineWidth); ctx.strokePath()
    ctx.restoreGState()
}

func drawMark(_ ctx: CGContext, center: CGPoint, height: CGFloat) {
    let w = height * markAspect
    let rect = CGRect(x: center.x - w / 2, y: center.y - height / 2, width: w, height: height)
    ctx.saveGState()
    ctx.setShadow(offset: CGSize(width: 0, height: height * 0.035), blur: height * 0.12, color: rgb(0x000000, 0.65))
    // Image drawing in a flipped context needs a local unflip.
    ctx.translateBy(x: 0, y: rect.midY * 2); ctx.scaleBy(x: 1, y: -1)
    ctx.draw(mark, in: rect)
    ctx.restoreGState()
}

func drawWordmark(_ ctx: CGContext, _ text: String, origin: CGPoint, capHeight: CGFloat) {
    let size = capHeight / (CTFontGetCapHeight(wordFont) / CTFontGetSize(wordFont))
    let font = CTFontCreateCopyWithAttributes(wordFont, size, nil, nil)
    let attr = NSAttributedString(string: text, attributes: [
        NSAttributedString.Key(kCTFontAttributeName as String): font,
        NSAttributedString.Key(kCTForegroundColorAttributeName as String): ink,
        NSAttributedString.Key(kCTKernAttributeName as String): -size * 0.02,
    ])
    let line = CTLineCreateWithAttributedString(attr)
    ctx.saveGState()
    ctx.setShadow(offset: CGSize(width: 0, height: capHeight * 0.05), blur: capHeight * 0.25, color: rgb(0x000000, 0.6))
    ctx.translateBy(x: origin.x, y: origin.y); ctx.scaleBy(x: 1, y: -1)  // baseline at origin
    ctx.textPosition = .zero
    CTLineDraw(line, ctx)
    ctx.restoreGState()
}

// MARK: - App icon layers (400x240 base; 1x, 2x and 1280x768 App Store)

func iconLayers(scale: CGFloat, base: CGSize, suffix: String) {
    let w = base.width * scale, h = base.height * scale
    let W = Int(w.rounded()), H = Int(h.rounded())

    let back = context(W, H, opaque: true)
    drawGround(back, w, h, glowAt: CGPoint(x: w * 0.5, y: h * 0.42), glowRadius: w * 0.55)
    save(back, "back\(suffix).png")

    let middle = context(W, H, opaque: false)
    let cardH = h * 0.80
    let line = rgb(0xffffff, 0.16), lw = max(1, h * 0.006)
    drawCard(middle, center: CGPoint(x: w * 0.28, y: h * 0.52), height: cardH * 0.88, angle: -9,
             fill: rgb(0xffffff, 0.035), line: rgb(0xffffff, 0.10), lineWidth: lw)
    drawCard(middle, center: CGPoint(x: w * 0.72, y: h * 0.52), height: cardH * 0.88, angle: 9,
             fill: rgb(0xffffff, 0.035), line: rgb(0xffffff, 0.10), lineWidth: lw)
    drawCard(middle, center: CGPoint(x: w * 0.5, y: h * 0.5), height: cardH, angle: 0,
             fill: rgb(0x212329, 0.92), line: line, lineWidth: lw)
    save(middle, "middle\(suffix).png")

    let front = context(W, H, opaque: false)
    drawMark(front, center: CGPoint(x: w * 0.5, y: h * 0.5), height: h * 0.48)
    save(front, "front\(suffix).png")
}

iconLayers(scale: 1, base: CGSize(width: 400, height: 240), suffix: "")
iconLayers(scale: 2, base: CGSize(width: 400, height: 240), suffix: "@2x")
iconLayers(scale: 1, base: CGSize(width: 1280, height: 768), suffix: "-store")

// MARK: - Top Shelf (single image; 1920x720 and wide 2320x720, at 1x and 2x)

func topShelf(width: CGFloat, height: CGFloat, scale: CGFloat, name: String) {
    let w = width * scale, h = height * scale
    let ctx = context(Int(w), Int(h), opaque: true)
    drawGround(ctx, w, h, glowAt: CGPoint(x: w * 0.22, y: h * 0.45), glowRadius: h * 1.1)

    // A shelf of poster cards drifting off the right edge, fading towards the brand.
    let cardH = h * 0.62
    let gap = cardH * 2 / 3 * 0.16
    var x = w - cardH * 2 / 3 * 0.25
    var i = 0
    while x > w * 0.42 {
        let fade = min(1, (x - w * 0.42) / (w * 0.4))
        drawCard(ctx, center: CGPoint(x: x, y: h * 0.5 + (i % 2 == 0 ? 0 : h * 0.03)), height: cardH, angle: 0,
                 fill: rgb(0x212329, 0.85 * fade), line: rgb(0xffffff, 0.14 * fade), lineWidth: max(1, scale * 1.5))
        x -= cardH * 2 / 3 + gap
        i += 1
    }
    // Fade the shelf into the ground on the left.
    let veil = CGGradient(colorsSpace: nil, colors: [rgb(0x0e0f13, 1), rgb(0x0e0f13, 0)] as CFArray, locations: [0, 1])!
    ctx.drawLinearGradient(veil, start: CGPoint(x: w * 0.36, y: 0), end: CGPoint(x: w * 0.62, y: 0), options: [.drawsBeforeStartLocation])

    let markH = h * 0.30
    let markCenter = CGPoint(x: w * 0.075 + markH * markAspect / 2, y: h * 0.5)
    drawMark(ctx, center: markCenter, height: markH)
    drawWordmark(ctx, "Vidi", origin: CGPoint(x: markCenter.x + markH * markAspect / 2 + markH * 0.32, y: h * 0.5 + markH * 0.36),
                 capHeight: markH * 0.72)
    save(ctx, name)
}

topShelf(width: 1920, height: 720, scale: 1, name: "topshelf.png")
topShelf(width: 1920, height: 720, scale: 2, name: "topshelf@2x.png")
topShelf(width: 2320, height: 720, scale: 1, name: "topshelf-wide.png")
topShelf(width: 2320, height: 720, scale: 2, name: "topshelf-wide@2x.png")

// MARK: - iOS app icon (one 1024x1024 universal image; the system rounds the corners)

func iosIcon(size: CGFloat, name: String) {
    let ctx = context(Int(size), Int(size), opaque: true)
    drawGround(ctx, size, size, glowAt: CGPoint(x: size * 0.5, y: size * 0.42), glowRadius: size * 0.72)
    let cardH = size * 0.62, lw = max(1, size * 0.006)
    drawCard(ctx, center: CGPoint(x: size * 0.31, y: size * 0.53), height: cardH * 0.88, angle: -10,
             fill: rgb(0xffffff, 0.035), line: rgb(0xffffff, 0.10), lineWidth: lw)
    drawCard(ctx, center: CGPoint(x: size * 0.69, y: size * 0.53), height: cardH * 0.88, angle: 10,
             fill: rgb(0xffffff, 0.035), line: rgb(0xffffff, 0.10), lineWidth: lw)
    drawCard(ctx, center: CGPoint(x: size * 0.5, y: size * 0.5), height: cardH, angle: 0,
             fill: rgb(0x212329, 0.92), line: rgb(0xffffff, 0.16), lineWidth: lw)
    drawMark(ctx, center: CGPoint(x: size * 0.5, y: size * 0.5), height: size * 0.34)
    save(ctx, name)
}

iosIcon(size: 1024, name: "ios-icon-1024.png")
